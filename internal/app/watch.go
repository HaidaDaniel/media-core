package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

// WatchBook identifies one supported original. A title match by itself
// never chooses an edition. The assigned edition is always checked again.
type WatchBook struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	EditionID string `json:"edition_id"`
	WatchID   string `json:"watch_id"`
}

type WatchConfirmation struct {
	WatchBook
	RequestID string `json:"request_id"`
	Monitor   bool   `json:"monitor"`
	// Only an explicit decision to create a distinct work may bypass a
	// matching title. Other matches are selected by edition ID.
	ExpectNew     bool   `json:"expect_new"`
	DistinctToken string `json:"distinct_token"`
}

type WatchView struct {
	LostScan     bool                `json:"lost_scan,omitempty"`
	Scan         *watcher.ScanResult `json:"scan,omitempty"`
	CanonicalURL string              `json:"canonical_url"`
	SourceID     string              `json:"source_id"`
	Title        string              `json:"title"`
	EditionID    string              `json:"edition_id,omitempty"`
	WorkID       string              `json:"work_id,omitempty"`
	Bound        bool                `json:"bound"`
	Match        *ResolveResult      `json:"match,omitempty"`
	Link         *library.WatchLink  `json:"link,omitempty"`
	Remote       *watcher.Watch      `json:"remote,omitempty"`
	Issue        watcher.Failure     `json:"issue,omitempty"`
	Reconciled   bool                `json:"reconciled,omitempty"`
}

func watchFailure(err error) watcher.Failure {
	var f watcher.Failure
	if errors.As(err, &f) {
		return f
	}
	return watcher.Unavailable
}

func watchConflict() *AppError {
	return NewAppError(ErrConflict, "source or watch identity differs from the selected edition")
}

func (v WatchView) addition() AdditionRequest {
	kind, lang, provider := domain.KindWebNovel, "ja", "narou"
	return AdditionRequest{
		Kind: &kind, Language: &lang,
		Titles:     []store.TitleInput{{Text: v.Title, Kind: domain.TitleOriginal, Preferred: true, Provenance: "manual"}},
		References: []store.ReferenceInput{{URL: &v.CanonicalURL}, {Provider: &provider, ExternalID: &v.SourceID}},
	}
}

// Check all aliases together. The generic catalog preserves URL case and
// trailing slash. Only Narou book roots have the stronger equivalence here.
func (s *Service) watchBook(ctx context.Context, req WatchBook) (WatchView, *library.Store, error) {
	return s.lookupWatchBook(ctx, req, s.libraryStore)
}

func (s *Service) lookupWatchBook(ctx context.Context, req WatchBook, open func() (*library.Store, error)) (WatchView, *library.Store, error) {
	out := WatchView{EditionID: req.EditionID, Title: strings.TrimSpace(req.Title)}
	code, url, err := watcher.CanonicalBook(req.URL)
	if err != nil || len(out.Title) > 4096 || len(req.EditionID) > 128 || len(req.WatchID) > 64 {
		return WatchView{}, nil, NewAppError(ErrInvalidArgument, "expected a supported Narou book root and bounded metadata")
	}
	out.SourceID, out.CanonicalURL = code, url
	st, err := open()
	if err != nil {
		return WatchView{}, nil, err
	}
	rows, err := s.db.DB().QueryContext(ctx, `SELECT DISTINCT edition_id FROM external_identities
  WHERE retired_at IS NULL AND ((lower(provider)='narou' AND lower(external_id)=?)
  OR lower(normalized_url) IN (?,?))`, code, url, strings.TrimSuffix(url, "/"))
	if err != nil {
		return WatchView{}, nil, mapLibraryError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return WatchView{}, nil, mapLibraryError(err)
		}
		if out.EditionID != "" && out.EditionID != id {
			return WatchView{}, nil, watchConflict()
		}
		out.EditionID = id
	}
	if err := rows.Err(); err != nil {
		return WatchView{}, nil, mapLibraryError(err)
	}
	var noncanonical bool
	err = s.db.DB().QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM content_sources WHERE lower(provider)='narou' AND lower(external_id)=? AND (provider<>'narou' OR external_id<>?))`, code, code).Scan(&noncanonical)
	if err != nil {
		return WatchView{}, nil, mapLibraryError(err)
	}
	if noncanonical {
		return WatchView{}, nil, watchConflict()
	}
	src, err := st.Source(ctx, "narou", code)
	switch {
	case err == nil:
		if out.EditionID != "" && out.EditionID != src.EditionID {
			return WatchView{}, nil, watchConflict()
		}
		if src.SourceURL != "" {
			_, stored, e := watcher.CanonicalBook(src.SourceURL)
			if e != nil || stored != url {
				return WatchView{}, nil, watchConflict()
			}
		}
		out.EditionID, out.Title, out.Bound = src.EditionID, src.Title, true
		link, e := st.WatchForSource(ctx, "narou", code)
		if e == nil {
			if link.Producer != importer.DefaultNamespace || link.EditionID != src.EditionID || req.WatchID != "" && req.WatchID != link.WatchID {
				return WatchView{}, nil, watchConflict()
			}
			out.Link = &link
		} else if !errors.Is(e, library.ErrWatchNotFound) {
			return WatchView{}, nil, mapLibraryError(e)
		}
	case !errors.Is(err, library.ErrSourceNotFound):
		return WatchView{}, nil, mapLibraryError(err)
	}
	if out.EditionID != "" {
		e, err := s.db.GetEdition(ctx, out.EditionID)
		if err != nil {
			return WatchView{}, nil, mapStoreError(err, MutationBase{})
		}
		if e.ArchivedAt != nil || (e.Kind != domain.KindWebNovel && e.Kind != domain.KindLightNovel && e.Kind != domain.KindBook) {
			return WatchView{}, nil, watchConflict()
		}
		work, err := s.db.GetWork(ctx, e.WorkID)
		if err != nil {
			return WatchView{}, nil, mapStoreError(err, MutationBase{})
		}
		if work.ArchivedAt != nil {
			return WatchView{}, nil, watchConflict()
		}
		out.WorkID = e.WorkID
	}
	return out, st, nil
}

// An existing publication mapping is independent evidence. Resolve it
// before committing a local source or requesting any remote write.
func (s *Service) checkWatchTarget(ctx context.Context, v *WatchView, d watcher.Detail) error {
	b := d.Binding
	if v.Link != nil && b != watchBinding(*v.Link) {
		return watchConflict()
	}
	target, err := s.db.GetReleaseBinding(ctx, importer.DefaultNamespace, b.PublicationID)
	if err != nil {
		return mapLibraryError(err)
	}
	if target != nil {
		if v.EditionID != "" && v.EditionID != target.EditionID {
			return watchConflict()
		}
		if v.EditionID == "" {
			resolved, _, err := s.watchBook(ctx, WatchBook{URL: v.CanonicalURL, Title: v.Title, EditionID: target.EditionID, WatchID: b.WatchID})
			if err != nil {
				return err
			}
			*v = resolved
		}
	}
	var collision bool
	err = s.db.DB().QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM watch_links
 WHERE producer=? AND (watch_id=? OR publication_id=? OR remote_source_id=?))`, importer.DefaultNamespace, b.WatchID, b.PublicationID, b.SourceID).Scan(&collision)
	if err != nil {
		return mapLibraryError(err)
	}
	if collision && v.Link == nil {
		return watchConflict()
	}
	return nil
}

// PreviewWatch consults existing observations only. It never adds a watch,
// starts a scan, creates an edition or overwrites saved metadata.
func (s *Service) PreviewWatch(ctx context.Context, c *watcher.Client, req WatchBook) (WatchView, error) {
	v, _, err := s.watchBook(ctx, req)
	if err != nil {
		return WatchView{}, err
	}
	if v.Link != nil {
		req.WatchID = v.Link.WatchID
	}
	if c == nil {
		v.Issue = watcher.Disabled
	} else {
		d, e := c.Lookup(ctx, v.CanonicalURL, req.WatchID)
		switch {
		case e == watcher.NotFound: // Empty exhaustive list: creation will need confirmation.
		case e != nil:
			v.Issue = watchFailure(e)
		default:
			if err := s.checkWatchTarget(ctx, &v, d); err != nil {
				return WatchView{}, err
			}
			v.Remote = &d.Watch
			if v.Title == "" && len(d.Watch.Title) <= 4096 {
				v.Title = strings.TrimSpace(d.Watch.Title)
			}
		}
	}
	if v.Title != "" && v.EditionID == "" {
		result, err := s.ResolveAddition(ctx, v.addition())
		if err != nil {
			return WatchView{}, err
		}
		v.Match = &result
	}
	return v, nil
}

func watchBinding(w library.WatchLink) watcher.Binding {
	return watcher.Binding{WatchID: w.WatchID, PublicationID: w.PublicationID, SourceID: w.RemoteSourceID, Reference: "ncode:" + strings.ToUpper(w.SourceID)}
}

func watchState(remote watcher.Watch) string {
	if remote.Removed != nil {
		return "removed"
	}
	if *remote.Enabled {
		return "active"
	}
	return "paused"
}

// ConfirmWatch commits local intent first. A failed remote operation can be
// retried on the same edition. It never acquires ownership from a lost reply.
func (s *Service) ConfirmWatch(ctx context.Context, c *watcher.Client, req WatchConfirmation, actor Actor) (WatchView, error) {
	ctx = store.ChangeGroup(ctx)
	if strings.TrimSpace(req.RequestID) == "" || len(req.RequestID) > 128 || (!req.Monitor && req.WatchID != "") {
		return WatchView{}, NewAppError(ErrInvalidArgument, "request_id required and watch_id only applies to monitoring")
	}
	v, st, err := s.watchBook(ctx, req.WatchBook)
	if err != nil {
		return WatchView{}, err
	}
	if v.Title == "" {
		return WatchView{}, NewAppError(ErrInvalidArgument, "confirm a title or supply it manually")
	}
	add := v.addition()
	add.MutationBase = MutationBase{Actor: actor, RequestID: req.RequestID}
	if req.DistinctToken != "" {
		choice := ChoiceCreateDistinct
		add.Choice, add.CandidateToken = &choice, &req.DistinctToken
	}
	creating := req.ExpectNew || req.DistinctToken != ""
	if creating && v.EditionID != "" {
		// Another session may have confirmed an existing edition between
		// preview and submit. Only the exact journaled creation is a replay.
		add.Titles[0].Text = strings.TrimSpace(req.Title)
		found, prior, err := s.lookupStoredResult(ctx, add, journalRequestHash(add))
		if err != nil {
			return WatchView{}, err
		}
		if !found || !prior.Created || prior.EditionID == nil || *prior.EditionID != v.EditionID {
			return WatchView{}, watchConflict()
		}
	}
	if v.Link != nil {
		// Resume the observation half of an interrupted bind by the saved
		// ID only. Never issue an add or override a later user decision.
		if !req.Monitor || v.Link.Desired == "detached" || v.Link.Observed != "unknown" {
			return v, nil
		}
		if c == nil {
			v.Issue = watcher.Disabled
			return v, nil
		}
		detail, err := c.Lookup(ctx, v.CanonicalURL, v.Link.WatchID)
		if err != nil {
			v.Issue = watchFailure(err)
			return v, nil
		}
		if err := s.checkWatchTarget(ctx, &v, detail); err != nil {
			return WatchView{}, err
		}
		v.Reconciled = true
		return observeConfirmation(ctx, st, v, *v.Link, detail.Watch)
	}
	var observed watcher.Binding
	if req.Monitor {
		if c == nil {
			v.Issue = watcher.Disabled
			return v, nil
		}
		// Require a complete lookup before creating even the local source.
		detail, err := c.Lookup(ctx, v.CanonicalURL, req.WatchID)
		if err == nil {
			priorEdition := v.EditionID
			if e := s.checkWatchTarget(ctx, &v, detail); e != nil {
				return WatchView{}, e
			}
			if creating && priorEdition != v.EditionID {
				return WatchView{}, watchConflict()
			}
			observed = detail.Binding
			req.WatchID = detail.Binding.WatchID
		} else if err != watcher.NotFound {
			v.Issue = watchFailure(err)
			return v, nil
		}
	}
	if v.EditionID == "" {
		r, err := s.CreateLibraryEntry(ctx, add)
		if err != nil {
			return WatchView{}, err
		}
		if r.EditionID == nil || creating && !r.Created {
			return WatchView{}, watchConflict()
		}
		v.EditionID, v.WorkID = *r.EditionID, r.WorkID
	}
	if !v.Bound {
		if _, err = st.BindSource(ctx, "narou", v.SourceID, v.EditionID, "ja", v.Title); err != nil {
			return WatchView{}, mapLibraryError(err)
		}
		v.Bound = true
	}
	if !req.Monitor {
		return v, nil
	}
	identity := library.WatchIdentity{Producer: importer.DefaultNamespace, Provider: "narou", SourceID: v.SourceID, EditionID: v.EditionID, WatchID: req.WatchID, PublicationID: observed.PublicationID, RemoteSourceID: observed.SourceID}
	intent, err := st.BeginWatchConfirmation(ctx, identity)
	if err != nil {
		return WatchView{}, mapLibraryError(err)
	}
	// An earlier add may already have committed. Only an explicit lookup
	// (never a second add) can resolve it.
	if intent.Existing && req.WatchID == "" {
		v.Issue = watcher.Uncertain
		return v, nil
	}
	result, err := c.Ensure(ctx, v.CanonicalURL, req.WatchID)
	if err != nil {
		if !intent.Existing {
			if _, e := st.CompleteWatchAction(ctx, intent, watchResultStage(err), "", "", false); e != nil {
				return WatchView{}, mapLibraryError(e)
			}
		}
		v.Issue = watchFailure(err)
		return v, nil
	}
	if observed.WatchID != "" && observed != result.Binding {
		return WatchView{}, watchConflict()
	}
	if err := s.checkWatchTarget(ctx, &v, result.Detail); err != nil {
		return WatchView{}, err
	}
	b := result.Binding
	// The browser confirmed both the publication and the source. Reuse the
	// audited mapping for release history without repointing another work.
	if _, err := s.BindRelease(store.WatchConfirmation(ctx, intent.Seq), BindReleaseRequest{MutationBase: MutationBase{RequestID: req.RequestID, Actor: actor}, Namespace: importer.DefaultNamespace, PublicationID: b.PublicationID, EditionID: v.EditionID}); err != nil {
		return WatchView{}, err
	}
	id := library.WatchIdentity{Producer: importer.DefaultNamespace, Provider: "narou", SourceID: v.SourceID, EditionID: v.EditionID,
		WatchID: b.WatchID, PublicationID: b.PublicationID, RemoteSourceID: b.SourceID}
	link, err := st.CommitWatchConfirmation(ctx, id, result.Created, intent.Seq, intent.Existing || result.Reconciled, watchState(result.Watch))
	if err != nil {
		return WatchView{}, mapLibraryError(err)
	}
	v.Reconciled = result.Reconciled || intent.Existing
	return observeConfirmation(ctx, st, v, link, result.Watch)
}

func observeConfirmation(ctx context.Context, st *library.Store, v WatchView, link library.WatchLink, remote watcher.Watch) (WatchView, error) {
	var err error
	if link.Revision == 1 && !link.Owned && watchState(remote) == "paused" {
		link, err = st.SetWatchDesired(ctx, link, "paused")
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
	}
	v.Link, v.Remote = &link, &remote
	if link.Desired != "detached" && link.Observed != watchState(remote) {
		link, err = st.ObserveWatch(ctx, link, library.WatchObservation{State: watchState(remote)})
		if err != nil {
			return WatchView{}, mapLibraryError(err)
		}
	}
	return v, nil
}

// ValidWatchBody validates the flat request before decoding a typed
// operation. Both adapters reject repeated keys and ambiguous decisions.
func ValidWatchBody(body []byte) bool {
	if len(body) > 64<<10 {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(body))
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return false
	}
	seen := map[string]bool{}
	for d.More() {
		name, err := d.Token()
		k, ok := name.(string)
		if err != nil || !ok || strings.ToLower(k) != k || seen[k] {
			return false
		}
		seen[k] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || string(raw) == "null" {
			return false
		}
	}

	end, err := d.Token()
	return err == nil && end == json.Delim('}') && d.Decode(new(any)) == io.EOF
}
