package artwork

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/store"
)

var ErrRequestConflict = errors.New("artwork: request id already used for another command")

func artworkRequest(id, operation string, payload any) (store.JournalInput, error) {
	if strings.TrimSpace(id) == "" || len(id) > 128 {
		return store.JournalInput{}, ErrInvalidInput
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return store.JournalInput{}, err
	}
	return store.JournalInput{RequestID: id, Operation: operation, Actor: "local", RequestHash: fmt.Sprintf("%x", sha256.Sum256(raw))}, nil
}

func replay[T any](ctx context.Context, s *Service, j store.JournalInput) (out T, found bool, err error) {
	prior, err := s.db.LookupJournal(ctx, j.RequestID)
	if err != nil || prior == nil {
		return out, false, err
	}
	if prior.Operation != j.Operation || prior.RequestHash != j.RequestHash {
		return out, false, ErrRequestConflict
	}
	if err = json.Unmarshal([]byte(prior.ResultJSON), &out); err != nil {
		return out, false, err
	}
	return out, true, nil
}

type Selection struct {
	ID       string `json:"artwork_id"`
	Replayed bool   `json:"replayed"`
}

func (s *Service) SelectOnce(ctx context.Context, id, work, edition, token string, replace bool) (Selection, error) {
	j, err := artworkRequest(id, "select_artwork", []any{work, edition, token, replace})
	if err != nil {
		return Selection{}, err
	}
	if prior, found, err := replay[string](ctx, s, j); found || err != nil {
		return Selection{prior, found}, err
	}
	record, err := s.selectArtwork(ctx, work, edition, token, replace, &j)
	if err != nil {
		// Another caller may have committed while this one waited for the cache.
		if prior, found, e := replay[string](ctx, s, j); found || e != nil {
			return Selection{prior, found}, e
		}
		return Selection{}, err
	}
	return Selection{ID: record.ID}, nil
}

func (s *Service) DiscoverBookOnce(ctx context.Context, id, work string, skip bool) (CatalogResult, error) {
	return s.lookupOnce(ctx, id, work, skip, false)
}

// A saved book can outlive the current configuration. Replaying that add
// after discovery is enabled must not initiate a previously disabled lookup.
func DisabledDiscovery(ctx context.Context, db *store.Database, id, work string, skip bool) (CatalogResult, error) {
	s := &Service{db: db, now: time.Now}
	return s.lookupOnce(ctx, id, work, skip, true)
}

func discoveryReplay(ctx context.Context, s *Service, j store.JournalInput) (CatalogResult, bool, error) {
	out, found, err := replay[CatalogResult](ctx, s, j)
	if err == nil && found {
		switch out.Status {
		case "disabled":
			return CatalogResult{}, true, ErrDisabled
		case "upstream":
			return CatalogResult{}, true, ErrUpstream
		case "conflict":
			return CatalogResult{}, true, store.ErrRevisionMismatch
		}
	}
	return out, found, err
}

func (s *Service) lookupOnce(ctx context.Context, id, work string, skip, disabled bool) (CatalogResult, error) {
	j, err := artworkRequest(id, "discover_book", []any{work, skip})
	if err != nil {
		return CatalogResult{}, err
	}
	if prior, found, err := discoveryReplay(ctx, s, j); found || err != nil {
		return prior, err
	}
	var out CatalogResult
	if disabled {
		err = ErrDisabled
	} else {
		out, err = s.discoverBook(ctx, work, skip, &j)
	}
	if err == nil && out.Status == "matched" {
		return out, nil
	}

	// A provider failure is a final decision for this key, even if the
	// network deadline expired. Only local bookkeeping may outlive it.
	receipt := out
	switch {
	case errors.Is(err, ErrDisabled):
		receipt = CatalogResult{Status: "disabled"}
	case errors.Is(err, ErrUpstream), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		receipt = CatalogResult{Status: "upstream"}
		err = ErrUpstream
	case errors.Is(err, store.ErrRevisionMismatch):
		receipt = CatalogResult{Status: "conflict"}
	case err != nil:
		if prior, found, e := discoveryReplay(ctx, s, j); found || e != nil {
			return prior, e
		}
		return CatalogResult{}, err
	}
	data, e := json.Marshal(receipt)
	if e != nil {
		return CatalogResult{}, e
	}
	j.ResultJSON = string(data)
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if e = s.db.ReserveJournal(record, s.now(), j); e != nil {
		if prior, found, readErr := discoveryReplay(record, s, j); found || readErr != nil {
			return prior, readErr
		}
		return CatalogResult{}, e
	}
	return out, err
}

type CacheReceipt struct {
	Removed      int   `json:"removed"`
	Bytes        int64 `json:"bytes"`
	Irreversible bool  `json:"irreversible"`
	Uncertain    bool  `json:"uncertain,omitempty"`
}

func (s *Service) ClearCacheOnce(ctx context.Context, id string) (CacheReceipt, error) {
	j, err := artworkRequest(id, "clear_artwork_cache", true)
	if err != nil {
		return CacheReceipt{}, err
	}
	j.ResultJSON = `{"irreversible":true,"uncertain":true}`
	if prior, found, err := replay[CacheReceipt](ctx, s, j); found || err != nil {
		return prior, err
	}
	reserved := false
	n, size, err := s.clearCache(func() error {
		if err := s.db.ReserveArtworkClear(ctx, s.now(), j); err != nil {
			return err
		}
		reserved = true
		return nil
	})
	if !reserved {
		if prior, found, e := replay[CacheReceipt](ctx, s, j); found || e != nil {
			return prior, e
		}
		return CacheReceipt{}, err
	}

	out := CacheReceipt{Removed: n, Bytes: size, Irreversible: true, Uncertain: err != nil}
	data, _ := json.Marshal(out)
	if s.db.FinishArtworkClear(ctx, j, string(data)) != nil {
		out.Uncertain = true
	}
	return out, err
}
