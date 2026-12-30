package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/store"
)

// The client confirms a snapshot. It cannot supply a trigger, attempt
// budget, source URL, removed set or executable.
type DownloadIntent struct {
	IntentID  string `json:"intent_id"`
	PlanID    string `json:"plan_id"`
	Confirm   bool   `json:"confirm"`
	Action    string `json:"action"`
	Chapters  []int  `json:"chapters,omitempty"`
	JobID     string `json:"job_id,omitempty"`
	FailureID string `json:"failure_id,omitempty"`
}

type DownloadReceipt struct {
	Jobs        []string `json:"jobs"`
	Queued      int      `json:"queued"`
	Active      int      `json:"active"`
	Present     int      `json:"present"`
	Unavailable int      `json:"unavailable"`
}

func (a *DownloadIntent) validate() error {
	if !a.Confirm || !validSourceID(a.IntentID) || !validSHA(a.PlanID) || len(a.Chapters) > 500 {
		return ErrInvalidInput
	}
	if a.Action != "retry" && (a.JobID != "" || a.FailureID != "") {
		return ErrInvalidInput
	}
	switch a.Action {
	case "all", "missing":
		if len(a.Chapters) != 0 {
			return ErrInvalidInput
		}
	case "selected", "refresh":
		if len(a.Chapters) == 0 {
			return ErrInvalidInput
		}
		n, err := normalizeChapterNumbers(a.Chapters)
		if err != nil || len(n) != len(a.Chapters) {
			return ErrInvalidInput
		}
		a.Chapters = n
	case "retry":
		if len(a.Chapters) > 0 || !validSHA(a.FailureID) || !validSourceID(a.JobID) {
			return ErrInvalidInput
		}
	default:
		return ErrInvalidInput
	}
	return nil
}

func retryMarker(failure string) string { return "download-retry/" + failure }

// Failed attempts and their staging directories stay immutable. A browser
// retry is a new intent over the outstanding members of that failure.
func retryNumbers(ctx context.Context, tx *sql.Tx, snap downloadSnapshot, a DownloadIntent) (map[int]bool, error) {
	row := tx.QueryRowContext(ctx, historyQuery+" AND j.id=?", snap.SourceID, a.JobID)
	j, err := scanDownloadHistory(row, snap.prefix())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDownloadJobNotFound
	}
	if err != nil {
		return nil, err
	}
	if j.FailureID != a.FailureID {
		return nil, ErrDownloadJobConflict
	}
	var used bool
	var missing, refresh string
	if err := tx.QueryRowContext(ctx, `SELECT missing_chapters_json,refresh_chapters_json,
 EXISTS(SELECT 1 FROM mutation_journal WHERE request_id=?) FROM download_jobs WHERE id=?`,
		retryMarker(j.FailureID), j.ID).Scan(&missing, &refresh, &used); err != nil {
		return nil, err
	}
	if used {
		return nil, ErrDownloadJobConflict
	}
	out := make(map[int]bool, j.Count)
	for i, raw := range []string{missing, refresh} {
		var set []int
		if err := json.Unmarshal([]byte(raw), &set); err != nil {
			return nil, err
		}
		for _, n := range set {
			if _, ok := out[n]; ok || n < 1 {
				return nil, ErrDownloadJobConflict
			}
			out[n] = i == 1
		}
	}
	return out, nil
}

type requestedChapter struct {
	number  int
	refresh bool
}

func (s *Store) selectDownloads(ctx context.Context, tx *sql.Tx, snap downloadSnapshot, a DownloadIntent, r *DownloadReceipt) ([]requestedChapter, error) {
	var filter map[int]bool
	switch a.Action {
	case "selected", "refresh":
		filter = map[int]bool{}
		for _, n := range a.Chapters {
			filter[n] = a.Action == "refresh"
		}
	case "retry":
		var err error
		filter, err = retryNumbers(ctx, tx, snap, a)
		if err != nil {
			return nil, err
		}
	}
	var targets []requestedChapter
	var verify []int
	for _, c := range snap.entries {
		refresh, wanted := filter[c.Number]
		if filter != nil && !wanted {
			continue
		}
		delete(filter, c.Number)
		switch {
		case c.Removed:
			if a.Action == "selected" || a.Action == "refresh" {
				return nil, ErrRevisionConflict
			}
			r.Unavailable++
		case a.Action == "refresh" && !c.Local:
			return nil, ErrInvalidInput
		case c.Active:
			r.Active++
		case !c.Local:
			targets = append(targets, requestedChapter{number: c.Number})
		case a.Action == "refresh" || c.Changed && (a.Action == "all" || a.Action == "selected" || refresh):
			targets = append(targets, requestedChapter{number: c.Number, refresh: true})
		default:
			r.Present++
			if a.Action == "retry" {
				verify = append(verify, c.Number)
			}
		}
	}
	if len(filter) != 0 {
		if a.Action != "retry" {
			return nil, ErrInvalidInput
		}
		r.Unavailable += len(filter)
	}
	if len(verify) > 0 {
		raw, err := jsonMarshal(verify)
		if err != nil {
			return nil, err
		}
		run := AcquisitionRun{Provider: "narou", SourceID: snap.SourceID}
		if _, ok := s.verifiedAcquisitionResult(ctx, tx, run, snap.source, snap.Revision, raw, "[]", "[]"); !ok {
			return nil, ErrRevisionConflict
		}
	}
	// A running direct legacy worker can fetch a wider set than a tick
	// (including a clean refresh). The lease does not describe its narrowed
	// subset. If the remainder cannot prove coverage, refuse a colliding
	// request until the lease settles rather than silently deduplicating it.
	if len(targets) > 0 {
		numbers := make([]int, len(targets))
		for i, target := range targets {
			numbers[i] = target.number
		}
		raw, err := jsonMarshal(numbers)
		if err != nil {
			return nil, err
		}
		var leased bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM acquisition_runs a JOIN download_jobs j ON j.id=a.job_id
 WHERE a.provider='narou' AND a.source_id=? AND a.status='running' AND (
 EXISTS(SELECT 1 FROM json_each(j.missing_chapters_json) WHERE value IN (SELECT value FROM json_each(?)))
 OR EXISTS(SELECT 1 FROM json_each(j.refresh_chapters_json) WHERE value IN (SELECT value FROM json_each(?)))))`, snap.SourceID, raw, raw).Scan(&leased); err != nil {
			return nil, err
		}
		if leased {
			return nil, ErrJobBusy
		}
	}
	return targets, nil
}

func queueDownloadBatches(ctx context.Context, tx *sql.Tx, snap downloadSnapshot, targets []requestedChapter, intent string, r *DownloadReceipt) error {
	for start := 0; start < len(targets); start += downloadBatchSize {
		missing, refresh := []int{}, []int{}
		for _, item := range targets[start:min(start+downloadBatchSize, len(targets))] {
			if item.refresh {
				refresh = append(refresh, item.number)
			} else {
				missing = append(missing, item.number)
			}
		}
		slices.Sort(missing)
		slices.Sort(refresh)
		token := snap.prefix() + intent + "/" + strconv.Itoa(start)
		req, err := downloadRequestHashDetail("narou", snap.SourceID, missing, refresh, []int{}, token)
		if err != nil {
			return err
		}
		in := DownloadJobInput{Provider: "narou", SourceID: snap.SourceID, Trigger: "manual", RequestedBy: "browser-owner", RefreshToken: token}
		id, err := insertDownload(ctx, tx, in, in.Trigger, req, missing, refresh, []int{})
		if err != nil {
			return err
		}
		r.Jobs = append(r.Jobs, id)
	}
	r.Queued = len(targets)
	return nil
}

// RequestDownloads uses the same immediate transaction for confirmation,
// exclusion of active work, bounded batches and the idempotency receipt.
func (s *Store) RequestDownloads(ctx context.Context, edition, code string, a DownloadIntent) (DownloadReceipt, error) {
	ctx = store.ChangeGroup(ctx)
	empty := DownloadReceipt{}
	if err := a.validate(); err != nil {
		return empty, err
	}
	raw, err := json.Marshal([]any{edition, code, a})
	if err != nil {
		return empty, err
	}
	hash := SHA256(raw)
	key := "download-intent/" + a.IntentID
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	snap, err := loadDownloadSnapshot(ctx, tx, edition, code)
	if err != nil {
		return empty, err
	}
	var existing, saved, operation string
	receipt := DownloadReceipt{Jobs: []string{}}
	err = tx.QueryRowContext(ctx, "SELECT operation,request_hash,result_json FROM mutation_journal WHERE request_id=?", key).Scan(&operation, &existing, &saved)
	if err == nil {
		if operation != "browser_download" || existing != hash {
			return empty, ErrDownloadJobConflict
		}
		if err := json.Unmarshal([]byte(saved), &receipt); err != nil {
			return empty, err
		}
		return receipt, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, err
	}
	if snap.State != "ready" {
		return empty, ErrNotReady
	}
	if snap.PlanID != a.PlanID {
		return empty, ErrRevisionConflict
	}
	targets, err := s.selectDownloads(ctx, tx, snap, a, &receipt)
	if err != nil {
		return empty, err
	}
	token := hash
	if a.Action != "refresh" {
		token = "reconcile/" + hash
	}
	if err := queueDownloadBatches(ctx, tx, snap, targets, token, &receipt); err != nil {
		return empty, err
	}
	result, err := jsonMarshal(receipt)
	if err != nil {
		return empty, err
	}
	save := func(id string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO mutation_journal(request_id,operation,request_hash,result_json,actor,created_at)
   VALUES(?,'browser_download',?,?,'browser-owner',?)`, id, hash, result, nowUTC())
		return err
	}
	if err := save(key); err != nil {
		return empty, err
	}
	if a.Action == "retry" && receipt.Queued > 0 {
		if err := save(retryMarker(a.FailureID)); err != nil {
			return empty, err
		}
	}
	if err := tx.Commit(); err != nil {
		return empty, err
	}
	return receipt, nil
}
