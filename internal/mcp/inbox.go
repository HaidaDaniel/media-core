package mcp

import (
	"context"
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type bindBook struct {
	app.BindSourceRequest
	WorkID  string `json:"work_id"`
	Confirm bool   `json:"confirm"`
}
type inspectInbox struct {
	Translation string `json:"translation_language,omitempty"`
	Revision    string `json:"source_revision,omitempty"`
	Name        string `json:"name,omitempty"`
	Handle      string `json:"entry_handle,omitempty"`
	Provider    string `json:"provider,omitempty"`
	SourceID    string `json:"source_id,omitempty"`
	EditionID   string `json:"edition_id,omitempty"`
	WorkID      string `json:"work_id,omitempty"`
}
type stagedReview struct {
	Translation string `json:"translation_language,omitempty"`
	library.InboxPreview
	Choice       string `json:"choice,omitempty"`
	Expires      int64  `json:"expires,omitempty"`
	WorkID       string `json:"work_id,omitempty"`
	EditionID    string `json:"edition_id,omitempty"`
	Provider     string `json:"provider,omitempty"`
	SourceID     string `json:"source_id,omitempty"`
	BaseRevision string `json:"base_revision,omitempty"`
}
type publishInbox struct {
	Choice   string `json:"choice"`
	Confirm  bool   `json:"confirm"`
	DryRun   bool   `json:"dry_run,omitempty"`
	Override bool   `json:"override_duplicates,omitempty"`
}
type importStatus struct {
	library.InboxImportResult
	EditionID string `json:"edition_id"`
	BookPath  string `json:"book_path"`
}
type stagedChoice struct {
	actor, handle, translation string
	expires                    int64
	request                    library.InboxImportRequest
}
type inboxChoices struct {
	mu      sync.Mutex
	entries map[string]stagedChoice
}

func (c *inboxChoices) add(v stagedChoice) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]stagedChoice{}
	}
	// Retain only the exact selection and digests, never file contents.
	var oldest string
	for k, x := range c.entries {
		if time.Now().Unix() >= x.expires {
			delete(c.entries, k)
			continue
		}
		if oldest == "" || x.expires < c.entries[oldest].expires {
			oldest = k
		}
	}
	if len(c.entries) >= 128 {
		delete(c.entries, oldest)
	}
	k := rand.Text()
	c.entries[k] = v
	return k
}
func (c *inboxChoices) get(actor, key string) (stagedChoice, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[key]
	return v, ok && actor == v.actor && time.Now().Unix() < v.expires
}

func init() { trackTools("list_inbox", "preview_inbox", "bind_library_source", "import_inbox") }

func registerInbox(s *Server) {
	addServiceTool(s, &sdk.Tool{Name: "list_inbox", Description: "List eligible staged books by exact label or handle. Never pass paths.", Annotations: readOnlyAnnotations()}, func(ctx context.Context, _ struct{}) (library.InboxListing, error) {
		list, err := s.Service().BrowserInbox(ctx)
		if list.Entries == nil {
			list.Entries = []library.InboxChoice{}
		}
		return list, err
	})
	addServiceTool(s, &sdk.Tool{Name: "bind_library_source", Description: "After approval bind provider and external source_id to an active book work_id and edition_id. Language and title update an existing binding. Use create_entry first for a new book. Does not import text.", Annotations: writeAnnotations()}, func(ctx context.Context, in bindBook) (library.Source, error) {
		if !in.Confirm || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Language) == "" || len(in.Title) > 4096 || len(in.Language) > 128 {
			return library.Source{}, app.NewAppError(app.ErrInvalidArgument, "confirm the source, title and language")
		}
		return s.Service().BindBookSource(ctx, in.WorkID, in.BindSourceRequest)
	})
	addServiceTool(s, &sdk.Tool{Name: "preview_inbox", Description: "Inspect exact name or entry_handle from list_inbox. Add work_id, edition_id, provider and external source_id together for a five-minute import choice. Review language, title, chapters and duplicates. For a translation-only choice also supply translation_language and the current source_revision.", Annotations: readOnlyAnnotations()}, s.inspectInbox)
	addServiceTool(s, &sdk.Tool{Name: "import_inbox", Description: "After review send choice and confirm=true. Use override_duplicates only for approved duplicates. dry_run validates without publishing. Retry the same choice after a lost response.", Annotations: writeAnnotations()}, s.publishInbox)
}

// A supplied label must resolve through the same selectable set as the picker.
func (s *Server) inspectInbox(ctx context.Context, in inspectInbox) (stagedReview, error) {
	var out stagedReview
	bad := app.NewAppError(app.ErrInvalidArgument, "choose one listed entry and either all destination fields or none")
	if (in.Name == "") == (in.Handle == "") {
		return out, bad
	}
	if in.Name != "" {
		list, err := s.Service().BrowserInbox(ctx)
		if err != nil {
			return out, err
		}
		for _, item := range list.Entries {
			if item.Label == in.Name {
				if in.Handle != "" {
					return out, bad
				}
				in.Handle = item.Handle
			}
		}
		if in.Handle == "" {
			return out, bad
		}
	}
	name, err := s.Service().BrowserInboxName(ctx, "", &in.Handle)
	if err != nil {
		return out, err
	}
	if (in.Translation == "") != (in.Revision == "") || in.Translation != "" && (strings.TrimSpace(in.Translation) == "" || len(in.Translation) > 128 || in.WorkID == "") {
		return out, bad
	}
	if in.WorkID == "" && in.EditionID == "" && in.Provider == "" && in.SourceID == "" {
		out.InboxPreview, err = s.Service().BrowserPreviewInboxImport(ctx, name)
		out.HideExcludedInboxLabels()
		return out, err
	}
	if in.WorkID == "" || in.EditionID == "" || in.Provider == "" || in.SourceID == "" {
		return out, bad
	}
	d, err := s.Service().BookDestination(ctx, in.WorkID, in.EditionID)
	if err != nil {
		return out, err
	}
	v, err := s.Service().BrowserPreviewBoundInbox(ctx, name, in.Provider, in.SourceID)
	if err != nil {
		return out, err
	}
	if v.EditionID != in.EditionID {
		return out, app.NewAppError(app.ErrRevisionConflict, "source belongs to another edition")
	}
	v.HideExcludedInboxLabels()
	out = stagedReview{InboxPreview: v.InboxPreview, WorkID: in.WorkID, EditionID: v.EditionID, Provider: v.Provider, SourceID: v.SourceID, BaseRevision: v.BaseRevision, Expires: time.Now().Add(5 * time.Minute).Unix()}
	if in.Translation != "" && v.BaseRevision != in.Revision {
		return stagedReview{}, app.NewAppError(app.ErrRevisionConflict, "preview the current original")
	}
	out.Translation = in.Translation
	out.Choice = s.inbox.add(stagedChoice{translation: in.Translation, actor: domain.ChangeFrom(ctx).Actor, handle: in.Handle, expires: out.Expires, request: library.InboxImportRequest{
		Destination: &d, Name: name, EditionID: v.EditionID, Provider: v.Provider, SourceID: v.SourceID, Title: v.Title, Language: v.Language, BaseRevision: v.BaseRevision, PreviewID: v.PreviewID,
	}})
	return out, nil
}

func (s *Server) publishInbox(ctx context.Context, in publishInbox) (importStatus, error) {
	if !in.Confirm {
		return importStatus{}, app.NewAppError(app.ErrInvalidArgument, "explicit confirmation required")
	}
	selected, ok := s.inbox.get(domain.ChangeFrom(ctx).Actor, in.Choice)
	if !ok || selected.translation != "" {
		return importStatus{}, app.NewAppError(app.ErrRevisionConflict, "preview the staged item again")
	}
	name, err := s.Service().BrowserInboxName(ctx, "", &selected.handle)
	if err != nil {
		return importStatus{}, err
	}
	req := selected.request
	if name != req.Name {
		return importStatus{}, app.NewAppError(app.ErrRevisionConflict, "staged selection changed")
	}
	req.OverrideDuplicates, req.DryRun = in.Override, in.DryRun
	result, err := s.Service().BrowserImportInbox(domain.AsImport(ctx), req)
	if err != nil {
		return importStatus{}, err
	}
	return importStatus{InboxImportResult: result, EditionID: req.EditionID, BookPath: "/editions/" + req.EditionID}, nil
}
