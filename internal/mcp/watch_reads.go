package mcp

import (
	"context"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/watcher"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Watcher read tool names.
const (
	ToolListWatches     = "list_watches"
	ToolGetWatchStatus  = "get_watch_status"
	ToolGetWatchHistory = "get_watch_history"
)

var listWatchesSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"properties":           map[string]any{},
}

var watchTargetSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"edition_id", "source_id"},
	"properties": map[string]any{
		"edition_id": map[string]any{"type": "string", "minLength": 1},
		"source_id": map[string]any{
			"type":        "string",
			"minLength":   1,
			"description": "The external Narou source ID (lowercase ncode) bound to the edition.",
		},
	},
}

type watchTargetInput struct {
	EditionID string `json:"edition_id"`
	SourceID  string `json:"source_id"`
}

type watchListItem struct {
	WatchID   string     `json:"watch_id"`
	Title     string     `json:"title"`
	Source    string     `json:"source"`
	WorkID    string     `json:"work_id,omitempty"`
	State     string     `json:"state"`
	Enabled   bool       `json:"enabled"`
	Failed    bool       `json:"failed"`
	CheckedAt *time.Time `json:"checked_at"`
	NextAt    *time.Time `json:"next_at"`
	RemovedAt *time.Time `json:"removed_at,omitempty"`
}

type watchListView struct {
	Items     []watchListItem `json:"items"`
	Total     int             `json:"total"`
	Truncated bool            `json:"truncated"`
	Issue     watcher.Failure `json:"issue,omitempty"`
}

type watchLinkView struct {
	WatchID   string `json:"watch_id"`
	EditionID string `json:"edition_id"`
	SourceID  string `json:"source_id"`
	Owned     bool   `json:"owned"`
	Desired   string `json:"desired"`
	Observed  string `json:"observed"`
	Revision  int64  `json:"revision"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type watchRemoteView struct {
	WatchID         string     `json:"watch_id"`
	OriginalURL     string     `json:"original_url"`
	SourceType      string     `json:"source_type"`
	OriginalTitle   string     `json:"original_title"`
	Enabled         bool       `json:"enabled"`
	IntervalSeconds int64      `json:"interval_seconds"`
	CanScan         bool       `json:"can_scan"`
	LastChecked     *time.Time `json:"last_checked_at"`
	CheckFailed     bool       `json:"check_failed,omitempty"`
	CatalogComplete *bool      `json:"catalog_complete,omitempty"`
	LastSuccess     *time.Time `json:"last_success_at"`
	NextCheck       *time.Time `json:"next_check_at"`
	RemovedAt       *time.Time `json:"removed_at,omitempty"`
}

type watchStatusView struct {
	LostScan          bool                  `json:"lost_scan,omitempty"`
	Match             *app.ResolveResult    `json:"match,omitempty"`
	CanonicalURL      string                `json:"canonical_url"`
	SourceID          string                `json:"source_id"`
	Title             string                `json:"title"`
	WorkID            string                `json:"work_id,omitempty"`
	EditionID         string                `json:"edition_id,omitempty"`
	Bound             bool                  `json:"bound"`
	State             string                `json:"state"`
	Issue             watcher.Failure       `json:"issue,omitempty"`
	Link              *watchLinkView        `json:"link,omitempty"`
	Remote            *watchRemoteView      `json:"remote,omitempty"`
	Scan              *watcher.ScanResult   `json:"scan,omitempty"`
	Scans             []watcher.ScanSummary `json:"scans"`
	InventoryComplete *bool                 `json:"inventory_complete"`
	Reconciled        bool                  `json:"reconciled,omitempty"`
}

type watchHistoryView struct {
	EditionID      string                `json:"edition_id"`
	WorkID         string                `json:"work_id"`
	WatchID        string                `json:"watch_id"`
	SourceID       string                `json:"source_id"`
	State          string                `json:"state"`
	Issue          watcher.Failure       `json:"issue,omitempty"`
	Enabled        bool                  `json:"enabled"`
	Failed         bool                  `json:"failed"`
	LastCheck      *time.Time            `json:"checked_at"`
	LastSuccess    *time.Time            `json:"success_at"`
	Next           *time.Time            `json:"next_at"`
	Removed        *time.Time            `json:"removed_at,omitempty"`
	Scans          []watcher.ScanSummary `json:"scans"`
	Chapter        *app.LastChapter      `json:"chapter,omitempty"`
	InventoryState string                `json:"inventory_state,omitempty"`
}

func init() {
	trackTools(ToolListWatches, ToolGetWatchStatus, ToolGetWatchHistory)
}

// RegisterWatchReadTools installs the read-only Watcher overview, status and
// history tools. They call the same application services as the browser
// routes and never scan, add, pause, resume or change interval settings.
func RegisterWatchReadTools(s *Server) {
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolListWatches,
		Description: "List the Release Watcher subscriptions overview. Calls the same WatchOverview service as the browser: reports checked and next times, enabled/failed/removed state, the stable work_id link when the remote watch matches a local binding, total and truncation. A watcher_disabled or watcher_unavailable issue is returned explicitly instead of pretending the list is empty; this tool never scans or changes a subscription.",
		InputSchema: listWatchesSchema,
		Annotations: externalReadAnnotations(),
	}, s.handleListWatches)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetWatchStatus,
		Description: "Read the current watch status for one edition's external Narou source. Calls the same WatchStatus service as the browser without scanning or writing: reports whether a saved association exists (state saved/detached/active/paused/removed/unknown), checked/next/success times, recent verification results, inventory completeness (true, false or null when unobserved), remote schedule metadata and the local link revision. Private upstream handles and diagnostics stay internal.",
		InputSchema: watchTargetSchema,
		Annotations: externalReadAnnotations(),
	}, s.handleGetWatchStatus)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetWatchHistory,
		Description: "Read the verification log and last confirmed active chapter for one edition's external Narou source. Calls the same WatchHistory service as the browser on demand; no watcher scan, event enqueue, download job or subscription update occurs. Reports checked/success/next times, state, recent scan results and the last confirmed active chapter only from a complete consistent inventory; removed watches and missing logs are distinguished. Private upstream handles and diagnostics stay internal.",
		InputSchema: watchTargetSchema,
		Annotations: externalReadAnnotations(),
	}, s.handleGetWatchHistory)
}

func (s *Server) handleListWatches(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, watchListView, error) {
	overview, err := s.Service().WatchOverview(ctx, s.watcher)
	if err != nil {
		return Failure(err), watchListView{}, nil
	}
	return nil, projectWatchOverview(overview), nil
}

func (s *Server) handleGetWatchStatus(ctx context.Context, _ *mcpsdk.CallToolRequest, in watchTargetInput) (*mcpsdk.CallToolResult, watchStatusView, error) {
	view, err := s.Service().WatchStatus(ctx, s.watcher, in.EditionID, in.SourceID)
	if err != nil {
		return Failure(err), watchStatusView{}, nil
	}
	return nil, projectWatchStatus(view), nil
}

func (s *Server) handleGetWatchHistory(ctx context.Context, _ *mcpsdk.CallToolRequest, in watchTargetInput) (*mcpsdk.CallToolResult, watchHistoryView, error) {
	history, err := s.Service().WatchHistory(ctx, s.watcher, in.EditionID, in.SourceID)
	if err != nil {
		return Failure(err), watchHistoryView{}, nil
	}
	return nil, projectWatchHistory(history, in.EditionID), nil
}

func projectWatchOverview(overview app.WatchOverview) watchListView {
	out := watchListView{
		Items:     make([]watchListItem, 0, len(overview.Items)),
		Total:     overview.Total,
		Truncated: overview.Truncated,
		Issue:     overview.Issue,
	}
	for _, item := range overview.Items {
		state := "paused"
		switch {
		case item.Removed != nil:
			state = "removed"
		case item.Enabled:
			state = "active"
		}
		out.Items = append(out.Items, watchListItem{
			WatchID: item.ID, Title: item.Title, Source: item.Source, WorkID: item.WorkID,
			State: state, Enabled: item.Enabled, Failed: item.Failed,
			CheckedAt: item.Checked, NextAt: item.Next, RemovedAt: item.Removed,
		})
	}
	return out
}

func projectWatchStatus(view app.WatchView) watchStatusView {
	scans := []watcher.ScanSummary{}
	out := watchStatusView{
		LostScan: view.LostScan, Match: view.Match,
		CanonicalURL: view.CanonicalURL,
		SourceID:     view.SourceID,
		Title:        view.Title,
		WorkID:       view.WorkID,
		EditionID:    view.EditionID,
		Bound:        view.Bound,
		State:        watchStatusState(view),
		Issue:        view.Issue,
		Scan:         view.Scan,
		Scans:        scans,
		Reconciled:   view.Reconciled,
	}
	if view.Link != nil {
		out.Link = &watchLinkView{
			WatchID: view.Link.WatchID, EditionID: view.Link.EditionID,
			SourceID: view.Link.SourceID, Owned: view.Link.Owned,
			Desired: view.Link.Desired, Observed: view.Link.Observed,
			Revision: view.Link.Revision, UpdatedAt: view.Link.UpdatedAt,
		}
	}
	if view.Remote != nil {
		r := view.Remote
		enabled := r.Enabled != nil && *r.Enabled
		out.Remote = &watchRemoteView{
			WatchID: r.ID, OriginalURL: r.URL, SourceType: r.SourceType,
			OriginalTitle: r.Title, Enabled: enabled, IntervalSeconds: r.IntervalSeconds,
			CanScan: r.CanScan, LastChecked: r.LastChecked, CheckFailed: r.CheckFailed,
			CatalogComplete: r.Complete, LastSuccess: r.LastSuccess,
			NextCheck: r.NextCheck, RemovedAt: r.Removed,
		}
		out.Scans = append(out.Scans, r.Recent...)
		out.InventoryComplete = r.Complete
	}
	return out
}

func watchStatusState(view app.WatchView) string {
	if view.Link == nil {
		if !view.Bound {
			return "unbound"
		}
		return "saved"
	}
	if view.Link.Desired == "detached" {
		return "detached"
	}
	if view.Remote == nil {
		return "unknown"
	}
	if view.Remote.Removed != nil {
		return "removed"
	}
	if view.Remote.Enabled != nil && *view.Remote.Enabled {
		return "active"
	}
	return "paused"
}

func projectWatchHistory(history app.WatchHistory, editionID string) watchHistoryView {
	scans := history.Scans
	if scans == nil {
		scans = []watcher.ScanSummary{}
	}
	state := "paused"
	switch {
	case history.Removed != nil:
		state = "removed"
	case history.Issue != "":
		state = "unknown"
	case history.Enabled:
		state = "active"
	}
	return watchHistoryView{
		EditionID: editionID, WorkID: history.WorkID, WatchID: history.WatchID,
		SourceID: history.SourceID, State: state, Issue: history.Issue,
		Enabled: history.Enabled, Failed: history.Failed,
		LastCheck: history.LastCheck, LastSuccess: history.LastSuccess,
		Next: history.Next, Removed: history.Removed, Scans: scans,
		Chapter: history.Chapter, InventoryState: history.InventoryState,
	}
}
