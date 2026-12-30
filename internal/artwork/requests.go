package artwork

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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
	j, err := artworkRequest(id, "discover_book", []any{work, skip})
	if err != nil {
		return CatalogResult{}, err
	}
	if prior, found, err := replay[CatalogResult](ctx, s, j); found || err != nil {
		return prior, err
	}
	out, err := s.discoverBook(ctx, work, skip, &j)
	if err == nil && out.Status != "matched" {
		// No mutation on ambiguity or no match. Preserve the decision even if
		// provider results change before a retry.
		data, e := json.Marshal(out)
		if e != nil {
			return CatalogResult{}, e
		}
		j.ResultJSON = string(data)
		err = s.db.ReserveJournal(ctx, s.now(), j)
	}
	if err != nil {
		if prior, found, e := replay[CatalogResult](ctx, s, j); found || e != nil {
			return prior, e
		}
		return CatalogResult{}, err
	}
	return out, nil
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
