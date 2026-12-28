package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// DefaultLease bounds one acquisition run; a process that disappears is
// recovered after the lease expires.
const DefaultLease = 30 * time.Minute

// Config wires the engine's fixed downloader and clock.
type Config struct {
	Downloader Downloader
	Lease      time.Duration
	Now        func() time.Time
}

// Engine runs acquisition jobs through one canonical publication path.
type Engine struct {
	lib        *library.Store
	downloader Downloader
	lease      time.Duration
	now        func() time.Time
}

// New builds an acquisition engine over one library store.
func New(lib *library.Store, cfg Config) *Engine {
	if cfg.Lease <= 0 {
		cfg.Lease = DefaultLease
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Engine{lib: lib, downloader: cfg.Downloader, lease: cfg.Lease, now: cfg.Now}
}

// RunResult is the outcome of one execution attempt.
type RunResult struct {
	Job      library.DownloadJob    `json:"job"`
	Run      library.AcquisitionRun `json:"run"`
	Revision string                 `json:"published_revision,omitempty"`
	Chapters []ManifestChapter      `json:"chapters"`
}

// Recover marks expired runs interrupted and requeues or fails their jobs.
func (e *Engine) Recover(ctx context.Context) (int, error) {
	return e.lib.RecoverStaleRuns(ctx)
}

// UploadChapter stages one bounded chapter upload for a job.
func (e *Engine) UploadChapter(ctx context.Context, jobID string, number int, data []byte, expectedSHA string) (string, error) {
	return e.lib.StageJobChapter(ctx, jobID, number, data, expectedSHA)
}

// RunJob executes one queued job. A completed job is an idempotent no-op.
func (e *Engine) RunJob(ctx context.Context, jobID string) (RunResult, error) {
	return e.runJob(ctx, jobID, false)
}

func (e *Engine) runJob(ctx context.Context, jobID string, scheduled bool) (out RunResult, err error) {
	if err := e.lib.CheckStorage(); err != nil {
		return RunResult{}, err
	}
	if _, err := e.lib.RecoverStaleRuns(ctx); err != nil {
		return RunResult{}, err
	}
	job, err := e.lib.GetDownloadJob(ctx, jobID)
	if err != nil {
		return RunResult{}, err
	}
	if job.Status == "completed" {
		return RunResult{Job: job, Revision: job.PublishedRevision}, nil
	}
	if job.Status != "queued" {
		return RunResult{}, fmt.Errorf("%w: job is %s", library.ErrDownloadJobConflict, job.Status)
	}
	src, err := e.lib.Source(ctx, job.Provider, job.SourceID)
	if err != nil {
		return RunResult{}, err
	}
	base := src.CurrentRevision
	expected := expectedNumbers(job)
	var downloaded []DownloadedChapter
	stage := ""
	dispatch := library.Dispatch{Scheduled: scheduled, ExpectedRevision: &base}
	// Count the lease even if dispatch, validation or publication later
	// fails. A pre-claim denial leaves the result uncharged.
	var acquired library.AcquisitionRun
	defer func() {
		if err != nil {
			out.Run = acquired
		}
	}()
	if len(expected) > 0 {
		if e.downloader == nil {
			return RunResult{}, ErrDownloaderUnavailable
		}
		if job.Provider != "narou" {
			return RunResult{}, fmt.Errorf("%w: provider %q has no typed local adapter", library.ErrNotReady, job.Provider)
		}
		// Policy and job creation are not permissions. Check before claiming a
		// lease so a disabled worker cannot consume the retry budget.
		dispatch.Authorize = func() error {
			if !e.downloader.AllowsText(job.Provider, job.SourceID) {
				return ErrTextPermission
			}
			return nil
		}
		if err := dispatch.Authorize(); err != nil {
			return RunResult{}, err
		}
		src.SourceURL = narouEpisodeURL(job.SourceID)
		stage, err = e.lib.NewAcquisitionStagingDir("acq-" + job.ID)
		if err != nil {
			return RunResult{}, err
		}
		defer os.RemoveAll(stage)
	}
	run, job, claimErr := e.lib.ClaimDispatch(ctx, job.ID, e.lease, dispatch)
	if claimErr != nil {
		return RunResult{}, claimErr
	}
	acquired = run
	// The authoritative claim may have narrowed overlapping plans.
	if expected = expectedNumbers(job); len(expected) > 0 {
		outputDir := filepath.Join(stage, "out")
		req := DownloadRequest{
			Provider: job.Provider, SourceID: job.SourceID, SourceURL: narouURL(src),
			Title: src.Title, ExpectedChapters: expected, OutputDir: outputDir,
		}
		hash, err := req.RequestSHA256()
		if err != nil {
			_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", err.Error(), "", "", "", nil, "")
			return RunResult{}, err
		}
		var manifest CompletionManifest
		if err = e.lib.CheckStorage(); err == nil {
			manifest, err = e.downloader.Download(ctx, req, stage)
		}
		if err != nil {
			_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", err.Error(), "", "", "", nil, "")
			return RunResult{}, err
		}
		manifestJSON, _ := json.Marshal(manifest)
		canonical, err := e.lib.CanonicalStagingPath(outputDir)
		if err == nil {
			downloaded, err = validateCompletion(manifest, hash, job.Provider, job.SourceID, outputDir, canonical, expected)
		}
		if err != nil {
			_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", err.Error(), string(manifestJSON), strings.Join(manifest.Diagnostics, "\n"), "", nil, "")
			return RunResult{}, err
		}
		if !e.downloader.AllowsText(job.Provider, job.SourceID) {
			_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", ErrTextPermission.Error(), "", "", "", nil, "")
			return RunResult{}, ErrTextPermission
		}
		return e.publish(ctx, job, run, src, downloaded, base, manifestJSON, manifest.Diagnostics)
	}
	return e.publish(ctx, job, run, src, nil, base, nil, nil)
}

func (e *Engine) publish(ctx context.Context, job library.DownloadJob, run library.AcquisitionRun, src library.Source, downloaded []DownloadedChapter, expected string, manifestJSON []byte, diagnostics []string) (RunResult, error) {
	// A queued job can be superseded by later remote inventory events. Apply
	// only additions/refreshes that are still active and removals that are
	// still tombstoned at publication time.
	remote, err := e.lib.ListRemoteChapters(ctx, job.Provider, job.SourceID, true)
	if err != nil {
		_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", err.Error(), string(manifestJSON), strings.Join(diagnostics, "\n"), "", nil, "")
		return RunResult{}, err
	}
	remoteState := map[int]library.RemoteChapter{}
	for _, c := range remote {
		remoteState[c.Number] = c
	}
	removeSet := map[int]bool{}
	for _, n := range job.RemoveChapters {
		if c, ok := remoteState[n]; ok && c.RemovedAt == "" {
			continue
		}
		removeSet[n] = true
	}
	inputs := make([]library.InputChapter, 0, len(downloaded))
	manifestChapters := make([]ManifestChapter, 0, len(downloaded))
	for _, c := range downloaded {
		if state, ok := remoteState[c.Number]; ok && state.RemovedAt != "" {
			// A download is never authorization to apply another job's
			// removal. Leave the pointer and the tombstone independent.
			_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", library.ErrRevisionConflict.Error(), string(manifestJSON), strings.Join(diagnostics, "\n"), "", nil, "")
			return RunResult{}, library.ErrRevisionConflict
		}
		inputs = append(inputs, library.InputChapter{Number: c.Number, Text: c.Text})
		manifestChapters = append(manifestChapters, ManifestChapter{Number: c.Number, Filename: c.Filename, SHA256: c.SHA256})
	}
	remove := make([]int, 0, len(removeSet))
	for n := range removeSet {
		remove = append(remove, n)
	}
	sort.Ints(remove)
	sort.Slice(manifestChapters, func(i, j int) bool { return manifestChapters[i].Number < manifestChapters[j].Number })
	view := library.DownloadJobResultView{Status: "completed", Chapters: []library.DownloadJobChapter{}}
	for _, c := range manifestChapters {
		view.Chapters = append(view.Chapters, library.DownloadJobChapter{Number: c.Number, Filename: c.Filename, SourceSHA256: c.SHA256})
	}
	receipt := library.AcquisitionReceipt{Run: run, Manifest: string(manifestJSON), Diagnostics: strings.Join(diagnostics, "\n"), Result: view}
	pub, err := e.lib.CommitAcquisition(ctx, receipt, inputs, remove, expected, library.Provenance{
		RequestSHA256: job.RequestSHA256, Downloader: "narou-text-downloader",
		SourceURL: narouURL(src), FetchedAt: library.FormatInstant(e.now()), Publisher: "media-core-acquisition",
	})
	if err != nil {
		_ = e.lib.FinishAcquisitionRun(ctx, run, "failed", err.Error(), string(manifestJSON), strings.Join(diagnostics, "\n"), "", nil, "")
		return RunResult{}, err
	}
	if len(inputs) > 0 {
		_ = e.lib.ClearJobStaging(job.ID)
	}
	updated, err := e.lib.GetDownloadJob(ctx, job.ID)
	if err != nil {
		return RunResult{}, err
	}
	run.Status = "completed"
	run.PublishedRevision = pub.RevisionID
	return RunResult{Job: updated, Run: run, Revision: pub.RevisionID, Chapters: manifestChapters}, nil
}

// RunQueued executes up to limit queued jobs.
func (e *Engine) RunQueued(ctx context.Context, limit int) ([]RunResult, error) {
	jobs, err := e.lib.ListDownloadJobs(ctx, "queued", limit)
	if err != nil {
		return nil, err
	}
	results := make([]RunResult, 0, len(jobs))
	for _, job := range jobs {
		result, err := e.RunJob(ctx, job.ID)
		if err != nil {
			if errors.Is(err, library.ErrJobBusy) || errors.Is(err, library.ErrDownloadJobConflict) {
				continue
			}
			return results, err
		}
		results = append(results, result)
	}
	return results, nil
}

// CompleteStagedJob validates a bounded remote manifest against the uploaded
// chapter files, then publishes and completes the job.
func (e *Engine) CompleteStagedJob(ctx context.Context, jobID string, manifest CompletionManifest) (RunResult, error) {
	if err := e.lib.CheckStorage(); err != nil {
		return RunResult{}, err
	}
	job, err := e.lib.GetDownloadJob(ctx, jobID)
	if err != nil {
		return RunResult{}, err
	}
	if job.Status == "completed" {
		if !completedManifestMatches(job, manifest) {
			return RunResult{}, fmt.Errorf("%w: job already completed with a different manifest", library.ErrDownloadJobConflict)
		}
		return RunResult{Job: job, Revision: job.PublishedRevision}, nil
	}
	if job.Status != "queued" {
		return RunResult{}, fmt.Errorf("%w: job is %s", library.ErrDownloadJobConflict, job.Status)
	}
	src, err := e.lib.Source(ctx, job.Provider, job.SourceID)
	if err != nil {
		return RunResult{}, err
	}
	expected := expectedNumbers(job)
	if len(expected) == 0 {
		return RunResult{}, fmt.Errorf("%w: staged completion requires at least one chapter", library.ErrNotReady)
	}
	downloaded, err := validateStagedManifest(e.lib, job, manifest, expected)
	if err != nil {
		return RunResult{}, err
	}
	base, err := e.lib.StagedJobBase(ctx, job.ID)
	if err != nil {
		return RunResult{}, err
	}
	run, _, err := e.lib.ClaimAcquisitionRun(ctx, job.ID, e.lease)
	if err != nil {
		return RunResult{}, err
	}
	result, err := e.publish(ctx, job, run, src, downloaded, base, nil, nil)
	if err != nil && errors.Is(err, library.ErrRevisionConflict) {
		// The source moved after staging; the uploaded bytes may be stale.
		// Retry safely with a fresh job that re-stages current chapters.
		if e.lib.FailStagedAttempt(ctx, run, "source revision changed after staging; recreate the job") == nil {
			_ = e.lib.ClearJobStaging(job.ID)
		}
	}
	return result, err
}

func completedManifestMatches(job library.DownloadJob, manifest CompletionManifest) bool {
	if manifest.Version != 1 || manifest.Status != "complete" {
		return false
	}
	if manifest.RequestSHA256 == "" || manifest.RequestSHA256 != job.RequestSHA256 {
		return false
	}
	if manifest.Source.Provider != job.Provider || manifest.Source.ID != job.SourceID {
		return false
	}
	if job.Result == nil {
		return false
	}
	expected := expectedNumbers(job)
	wantExpected := map[int]bool{}
	for _, n := range expected {
		wantExpected[n] = true
	}
	if len(manifest.ExpectedChapters) != len(wantExpected) {
		return false
	}
	seenExpected := map[int]bool{}
	for _, n := range manifest.ExpectedChapters {
		if !wantExpected[n] || seenExpected[n] {
			return false
		}
		seenExpected[n] = true
	}
	if len(manifest.Chapters) != len(job.Result.Chapters) {
		return false
	}
	byNumber := map[int]ManifestChapter{}
	for _, c := range manifest.Chapters {
		if c.SHA256 == "" {
			return false
		}
		byNumber[c.Number] = c
	}
	for _, c := range job.Result.Chapters {
		got, ok := byNumber[c.Number]
		if !ok || got.Filename != c.Filename || got.SHA256 != c.SourceSHA256 {
			return false
		}
	}
	return true
}

func validateStagedManifest(lib *library.Store, job library.DownloadJob, manifest CompletionManifest, expected []int) ([]DownloadedChapter, error) {
	if manifest.Version != 1 {
		return nil, &CompletionError{Reason: "unsupported manifest version"}
	}
	if manifest.RequestSHA256 == "" || manifest.RequestSHA256 != job.RequestSHA256 {
		return nil, &CompletionError{Reason: "request_sha256 does not match the job"}
	}
	if manifest.Status != "complete" {
		return nil, &CompletionError{Reason: "status is " + manifest.Status}
	}
	if manifest.Source.Provider != job.Provider || manifest.Source.ID != job.SourceID {
		return nil, &CompletionError{Reason: "source identity does not match the job"}
	}
	want := map[int]bool{}
	for _, n := range expected {
		want[n] = true
	}
	if len(manifest.ExpectedChapters) != len(want) {
		return nil, &CompletionError{Reason: "expected chapter set differs from the job"}
	}
	seenExpected := map[int]bool{}
	for _, n := range manifest.ExpectedChapters {
		if !want[n] || seenExpected[n] {
			return nil, &CompletionError{Reason: "expected chapter set differs from the job"}
		}
		seenExpected[n] = true
	}
	got := map[int]ManifestChapter{}
	for _, c := range manifest.Chapters {
		if !want[c.Number] {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d was not requested", c.Number)}
		}
		if got[c.Number].Number != 0 {
			return nil, &CompletionError{Reason: fmt.Sprintf("duplicate chapter %d", c.Number)}
		}
		if c.Filename != canonicalFilename(c.Number) {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d filename is not canonical", c.Number)}
		}
		_, hash, err := lib.ReadStagedJobChapter(job.ID, c.Number)
		if err != nil {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d was not uploaded", c.Number)}
		}
		if c.SHA256 == "" || c.SHA256 != hash {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d SHA-256 mismatch", c.Number)}
		}
		c.SHA256 = hash
		got[c.Number] = c
	}
	if len(got) != len(want) {
		return nil, &CompletionError{Reason: "manifest chapter set differs from the requested set"}
	}
	out := make([]DownloadedChapter, 0, len(got))
	for n := range want {
		data, hash, err := lib.ReadStagedJobChapter(job.ID, n)
		if err != nil {
			return nil, &CompletionError{Reason: fmt.Sprintf("chapter %d was not uploaded", n)}
		}
		out = append(out, DownloadedChapter{Number: n, Filename: canonicalFilename(n), SHA256: hash, Text: data})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

func expectedNumbers(job library.DownloadJob) []int {
	set := map[int]bool{}
	for _, n := range job.MissingChapters {
		set[n] = true
	}
	for _, n := range job.RefreshChapters {
		set[n] = true
	}
	out := make([]int, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

func narouURL(src library.Source) string {
	if strings.TrimSpace(src.SourceURL) != "" {
		return src.SourceURL
	}
	return "https://ncode.syosetu.com/" + strings.ToLower(src.Identity.ID) + "/1/"
}
