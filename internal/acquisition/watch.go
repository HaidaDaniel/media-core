package acquisition

import (
	"context"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
)

// SyncResult is one consumed producer event's outcome.
type SyncResult struct {
	EventID   string `json:"event_id"`
	EventType string `json:"event_type"`
	Status    string `json:"status"`
	JobID     string `json:"job_id,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// SyncReport is the bounded outcome of one event sync.
type SyncReport struct {
	Events    []SyncResult `json:"events"`
	Applied   int          `json:"applied"`
	Replayed  int          `json:"replayed"`
	Queued    int          `json:"queued"`
	Completed int          `json:"completed"`
	Unbound   int          `json:"unbound"`
	Ignored   int          `json:"ignored"`
}

// SyncEvents reconciles decoded Release Watcher events into remote inventory
// and deduplicated acquisition jobs. It is idempotent by event_id.
func (e *Engine) SyncEvents(ctx context.Context, events []importer.Event) (SyncReport, error) {
	return e.syncEvents(ctx, events, true)
}

// PlanEvents uses the normal durable projection, without dispatching inline.
// Tick drains all eligible sources exactly once under a shared limit.
func (e *Engine) PlanEvents(ctx context.Context, events []importer.Event) (SyncReport, error) {
	return e.syncEvents(ctx, events, false)
}

func (e *Engine) syncEvents(ctx context.Context, events []importer.Event, inline bool) (SyncReport, error) {
	report := SyncReport{Events: []SyncResult{}}
	for _, ev := range events {
		result, err := e.syncEvent(ctx, ev, inline)
		if err != nil {
			report.Events = append(report.Events, result)
			return report, err
		}
		report.Events = append(report.Events, result)
		switch result.Status {
		case "replayed":
			report.Replayed++
		case "unbound":
			report.Unbound++
		case "job_queued":
			report.Queued++
		case "job_completed":
			report.Completed++
		case "ignored", "count_only", "disabled", "noop", "stale":
			report.Ignored++
		default:
			report.Applied++
		}
	}
	return report, nil
}

func (e *Engine) syncEvent(ctx context.Context, ev importer.Event, inline bool) (SyncResult, error) {
	result := SyncResult{EventID: ev.EventID, EventType: ev.EventType}
	state, found, err := e.lib.GetAcquisitionEventState(ctx, ev.EventID)
	if err != nil {
		return result, err
	}
	if found && state.Status != "unbound" {
		result.Status = "replayed"
		result.JobID = state.JobID
		result.Detail = state.Status
		return result, nil
	}
	provider, sourceID, ok := eventSource(ev)
	if !ok {
		result.Status = "ignored"
		result.Detail = "event carries no supported source identity"
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
	}
	src, err := e.lib.Source(ctx, provider, sourceID)
	if err != nil {
		if errors.Is(err, library.ErrSourceNotFound) {
			result.Status = "unbound"
			result.Detail = "no bound content source"
			return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
		}
		if errors.Is(err, library.ErrUnsafePath) {
			// A malformed identity is terminal for this event: settle it so
			// one bad event cannot abort the whole batch or block the tick
			// cursor behind it.
			result.Status = "ignored"
			result.Detail = "event carries an unsafe source identity"
			return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
		}
		return result, err
	}
	_ = src
	if provider == "narou" && ev.Publication != nil {
		setNarouSourceURL(ctx, e.lib, provider, sourceID, ev.Publication.OriginalURL)
	}
	eventType := ev.EventType
	updates := chapterUpdates(ev)
	if len(updates) == 0 {
		result.Status = "noop"
		result.Detail = "event carries no chapter identity"
		if ev.CurrentCount != nil {
			result.Status = "count_only"
		}
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
	}
	observed := eventObservedAt(ev)
	for i := range updates {
		updates[i].ObservedAt = observed
	}
	applied, err := e.lib.UpsertRemoteChapters(ctx, provider, sourceID, updates)
	if err != nil {
		return result, err
	}
	if applied == 0 {
		result.Status = "stale"
		result.Detail = "an older observation did not advance the remote inventory"
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
	}
	if eventType != "release.added" && eventType != "release.updated" && eventType != "release.removed" {
		result.Status = "ignored"
		result.Detail = "event type carries no chapter acquisition identity"
		if ev.CurrentCount != nil {
			result.Status = "count_only"
		}
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
	}
	policy, err := e.lib.GetAcquisitionPolicy(ctx, provider, sourceID)
	if err != nil {
		return result, err
	}
	if !policy.Enabled {
		result.Status = "disabled"
		result.Detail = "acquisition policy is disabled"
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", result.Detail)
	}
	missing, refresh, remove, err := reconcileNumbers(ctx, e.lib, provider, sourceID)
	if err != nil {
		return result, err
	}
	if len(missing)+len(refresh)+len(remove) == 0 {
		result.Status = "noop"
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, "", "")
	}
	refreshToken := ""
	if len(refresh) > 0 {
		refreshToken = ev.EventID
	}
	in := library.DownloadJobInput{
		Provider: provider, SourceID: sourceID, MissingChapters: missing,
		RefreshChapters: refresh, RemoveChapters: remove, RefreshToken: refreshToken,
		RequestedBy: "release-watcher", Trigger: "event", MaxAttempts: 3,
	}
	job, err := e.lib.CreateAcquisitionJob(ctx, in)
	// The same set can become missing again after removal or rollback.
	// Retain the historical receipt and distinguish this new observation.
	if err == nil && in.RefreshToken == "" && (job.Status == "completed" || job.Status == "failed" && job.LastError == library.SupersededJob) {
		in.RefreshToken = ev.EventID
		job, err = e.lib.CreateAcquisitionJob(ctx, in)
	}
	if err != nil {
		return result, err
	}
	result.JobID = job.ID
	if job.Status == "failed" {
		result.Status = "ignored"
		result.Detail = "matching request failed and requires explicit retry"
		return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, job.ID, result.Detail)
	}
	if inline && policy.Mode == library.PolicyAutomatic && e.downloader != nil && job.Status == "queued" {
		runResult, runErr := e.runJob(ctx, job.ID, true)
		switch {
		case runErr == nil:
			result.Status = "job_completed"
			result.Detail = runResult.Revision
			return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, job.ID, result.Detail)
		case errors.Is(runErr, library.ErrJobBusy), errors.Is(runErr, library.ErrRevisionConflict):
			result.Status = "job_queued"
			result.Detail = runErr.Error()
			return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, job.ID, result.Detail)
		default:
			result.Status = "job_queued"
			result.Detail = "automatic execution failed; job remains retryable: " + runErr.Error()
			return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, job.ID, result.Detail)
		}
	}
	result.Status = "job_queued"
	if policy.Mode == library.PolicyAutomatic && e.downloader == nil {
		result.Detail = "downloader is not configured"
	}
	return result, e.lib.RecordAcquisitionEventState(ctx, ev.EventID, result.Status, job.ID, result.Detail)
}

func reconcileNumbers(ctx context.Context, lib *library.Store, provider, sourceID string) (missing, refresh, remove []int, err error) {
	_, localNumbers, err := lib.CurrentRevisionNumbers(ctx, provider, sourceID)
	if err != nil {
		return nil, nil, nil, err
	}
	local := map[int]bool{}
	for _, n := range localNumbers {
		local[n] = true
	}
	remote, err := lib.ListRemoteChapters(ctx, provider, sourceID, true)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, c := range remote {
		switch {
		case c.RemovedAt != "":
			if local[c.Number] {
				remove = append(remove, c.Number)
			}
		case !local[c.Number]:
			missing = append(missing, c.Number)
		case c.Dirty:
			refresh = append(refresh, c.Number)
		}
	}
	sort.Ints(missing)
	sort.Ints(refresh)
	sort.Ints(remove)
	return missing, refresh, remove, nil
}

func eventSource(ev importer.Event) (string, string, bool) {
	provider := ""
	if ev.Publication != nil {
		switch ev.Publication.SourceType {
		case "naro", "narou":
			provider = "narou"
		}
	}
	if ev.ExternalWorkRef != nil {
		ref := strings.TrimSpace(*ev.ExternalWorkRef)
		lower := strings.ToLower(ref)
		if strings.HasPrefix(lower, "ncode:") {
			id := strings.TrimSpace(lower[len("ncode:"):])
			if id != "" && library.ValidSourceID(id) {
				return "narou", id, true
			}
		}
	}
	if provider == "narou" {
		for _, rel := range ev.Releases {
			if id := releaseNCODE(rel.ExternalID); id != "" {
				return "narou", id, true
			}
		}
	}
	return "", "", false
}

// releaseNCODE extracts a safe Narou work identity from a release external
// id. Producers emit "N1234AB/<chapter>"; URL-shaped ids (older producers,
// or feed entries whose guid is a link) reduce to the URL's first path
// segment. Anything that is not a safe source identity is rejected so it can
// never resolve to a scheme fragment such as "https:".
func releaseNCODE(raw string) string {
	id := strings.ToLower(strings.TrimSpace(raw))
	if strings.Contains(id, "://") {
		u, err := url.Parse(id)
		if err != nil {
			return ""
		}
		segment := strings.Trim(u.Path, "/")
		if slash := strings.Index(segment, "/"); slash >= 0 {
			segment = segment[:slash]
		}
		id = segment
	} else if idx := strings.Index(id, "/"); idx > 0 {
		id = id[:idx]
	}
	if id == "" || !library.ValidSourceID(id) {
		return ""
	}
	return id
}

func chapterUpdates(ev importer.Event) []library.RemoteChapterUpdate {
	removedEvent := ev.EventType == "release.removed"
	updatedEvent := ev.EventType == "release.updated"
	type candidate struct {
		number int
		rel    importer.Release
	}
	var candidates []candidate
	if len(ev.Releases) > 0 {
		for _, rel := range ev.Releases {
			number, ok := releaseNumber(rel)
			if !ok {
				continue
			}
			candidates = append(candidates, candidate{number: number, rel: rel})
		}
	} else if ev.ReleaseNumber != nil {
		number, err := strconv.Atoi(strings.TrimSpace(*ev.ReleaseNumber))
		if err == nil && number > 0 {
			rel := importer.Release{}
			if ev.ReleaseID != nil {
				rel.ExternalID = *ev.ReleaseID
			}
			if ev.ReleaseTitle != nil {
				rel.Title = ev.ReleaseTitle
			}
			if ev.ReleaseURL != nil {
				rel.URL = ev.ReleaseURL
			}
			candidates = append(candidates, candidate{number: number, rel: rel})
		}
	} else if len(ev.ReleaseIDs) > 0 {
		for _, externalID := range ev.ReleaseIDs {
			rel := importer.Release{ExternalID: externalID}
			if number, ok := releaseNumber(rel); ok {
				candidates = append(candidates, candidate{number: number, rel: rel})
			}
		}
	}
	seen := map[int]bool{}
	out := make([]library.RemoteChapterUpdate, 0, len(candidates))
	for _, c := range candidates {
		if seen[c.number] {
			continue
		}
		seen[c.number] = true
		update := library.RemoteChapterUpdate{Number: c.number, ReleaseID: c.rel.ExternalID}
		if c.rel.Title != nil {
			update.Title = *c.rel.Title
		}
		if c.rel.URL != nil {
			update.URL = *c.rel.URL
		}
		update.Removed = removedEvent || c.rel.RemovedAt != nil
		update.Dirty = updatedEvent
		out = append(out, update)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

func releaseNumber(rel importer.Release) (int, bool) {
	if rel.Number != nil {
		if n, err := strconv.Atoi(strings.TrimSpace(*rel.Number)); err == nil && n > 0 {
			return n, true
		}
	}
	idx := strings.LastIndex(rel.ExternalID, "/")
	if idx < 0 || idx == len(rel.ExternalID)-1 {
		return 0, false
	}
	n, err := strconv.Atoi(rel.ExternalID[idx+1:])
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

func eventObservedAt(ev importer.Event) string {
	for _, value := range []*string{ev.DetectionTime, ev.DetectedAt, ev.SourceTime} {
		if value == nil {
			continue
		}
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(*value)); err == nil {
			return library.FormatInstant(t)
		}
	}
	return library.FormatInstant(time.Now())
}

func setNarouSourceURL(ctx context.Context, lib *library.Store, provider, sourceID, raw string) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return
	}
	host := strings.ToLower(u.Hostname())
	if host != "ncode.syosetu.com" && !strings.HasSuffix(host, ".syosetu.com") {
		return
	}
	_ = lib.SetSourceURL(ctx, provider, sourceID, u.String())
}
