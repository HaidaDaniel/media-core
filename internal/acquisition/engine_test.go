package acquisition

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type fakeDownloader struct {
	mu       sync.Mutex
	texts    map[int]string
	before   func()
	fail     string
	badHash  bool
	status   string
	manifest CompletionManifest
	requests [][]int
}

// Only compiled in tests. Real callers cannot opt into this fake.
func (f *fakeDownloader) AllowsText(provider, sourceID string) bool {
	return provider == "narou" && sourceID != ""
}

func (f *fakeDownloader) Download(ctx context.Context, req DownloadRequest, stage string) (CompletionManifest, error) {
	f.mu.Lock()
	f.requests = append(f.requests, append([]int(nil), req.ExpectedChapters...))
	f.mu.Unlock()
	if f.before != nil {
		f.before()
	}
	if f.fail != "" {
		return CompletionManifest{Version: 1, RequestSHA256: "", Status: "failed", Source: SourceRef{Provider: req.Provider, ID: req.SourceID}, OutputDir: req.OutputDir, ExpectedChapters: req.ExpectedChapters, Chapters: []ManifestChapter{}, Diagnostics: []string{f.fail}}, errors.New(f.fail)
	}
	if err := os.MkdirAll(req.OutputDir, 0o700); err != nil {
		return CompletionManifest{}, err
	}
	hash, err := req.RequestSHA256()
	if err != nil {
		return CompletionManifest{}, err
	}
	chapters := make([]ManifestChapter, 0, len(req.ExpectedChapters))
	for _, number := range req.ExpectedChapters {
		text := f.texts[number]
		if text == "" {
			text = "chapter " + itoa(number) + "\n"
		}
		name := canonicalFilename(number)
		if err := os.WriteFile(filepath.Join(req.OutputDir, name), []byte(text), 0o600); err != nil {
			return CompletionManifest{}, err
		}
		sum := sha256.Sum256([]byte(text))
		h := hex.EncodeToString(sum[:])
		if f.badHash && number == req.ExpectedChapters[0] {
			h = "deadbeef"
		}
		chapters = append(chapters, ManifestChapter{Number: number, Filename: name, SHA256: h})
	}
	status := f.status
	if status == "" {
		status = "complete"
	}
	m := CompletionManifest{
		Version: 1, RequestSHA256: hash, Status: status,
		Source:    SourceRef{Provider: req.Provider, ID: req.SourceID, URL: req.SourceURL},
		OutputDir: req.OutputDir, ExpectedChapters: req.ExpectedChapters, Chapters: chapters,
		Diagnostics: []string{},
	}
	f.manifest = m
	return m, nil
}

func (f *fakeDownloader) requested() [][]int {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]int, len(f.requests))
	for i := range f.requests {
		out[i] = append([]int(nil), f.requests[i]...)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	out := ""
	for n > 0 {
		out = string(byte('0'+n%10)) + out
		n /= 10
	}
	return out
}

func newEngineTest(t *testing.T, downloader Downloader) (*Engine, *library.Store, string) {
	t.Helper()
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")
	if err := os.MkdirAll(state, 0o700); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	maint, err := store.OpenForMaintenance(state)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(maint.DB()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := maint.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.DB().Exec(`INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert work: %v", err)
	}
	if _, err := db.DB().Exec(`INSERT INTO editions (id, work_id, kind, revision, created_at, updated_at) VALUES ('e1', 'w1', 'web_novel', 0, ?, ?)`, now, now); err != nil {
		t.Fatalf("insert edition: %v", err)
	}
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatalf("library new: %v", err)
	}
	engine := New(lib, Config{Downloader: downloader, Lease: time.Minute})
	return engine, lib, root
}

func seedSource(t *testing.T, lib *library.Store, publisher string) {
	t.Helper()
	if _, err := lib.BindSource(context.Background(), "narou", publisher, "e1", "ja", "作品"); err != nil {
		t.Fatalf("bind: %v", err)
	}
}

func publishChapters(t *testing.T, lib *library.Store, publisher string, texts map[int]string) string {
	t.Helper()
	chapters := make([]library.InputChapter, 0, len(texts))
	for n, text := range texts {
		chapters = append(chapters, library.InputChapter{Number: n, Title: "c", Text: []byte(text)})
	}
	res, err := lib.PublishRevision(context.Background(), library.PublishRequest{
		Provider: "narou", SourceID: publisher, Language: "ja", Title: "作品", Chapters: chapters,
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	return res.RevisionID
}

func TestInitialAcquisitionPublishesRevision(t *testing.T) {
	dl := &fakeDownloader{texts: map[int]string{1: "one\n", 2: "two\n"}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "ninit")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "ninit", MissingChapters: []int{1, 2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	result, err := engine.RunJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Revision == "" || result.Job.Status != "completed" {
		t.Fatalf("result = %+v", result)
	}
	data, _, err := lib.ReadChapter(context.Background(), "narou", "ninit", result.Revision, 2)
	if err != nil || string(data) != "two\n" {
		t.Fatalf("read chapter = %q %v", data, err)
	}
	runs, err := lib.ListAcquisitionRuns(context.Background(), job.ID)
	if err != nil || len(runs) != 1 || runs[0].Status != "completed" {
		t.Fatalf("runs = %+v %v", runs, err)
	}
}

func TestIncrementalAcquisitionKeepsOldRevision(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "ninc")
	base := map[int]string{}
	for n := 1; n <= 10; n++ {
		base[n] = "chapter " + itoa(n) + "\n"
	}
	first := publishChapters(t, lib, "ninc", base)
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "ninc", MissingChapters: []int{11, 12, 13}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	result, err := engine.RunJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.Revision == first {
		t.Fatal("expected a new revision")
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "ninc", first, 1); err != nil || string(data) != "chapter 1\n" {
		t.Fatalf("old revision lost: %q %v", data, err)
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "ninc", result.Revision, 13); err != nil || string(data) != "chapter 13\n" {
		t.Fatalf("new chapter missing: %q %v", data, err)
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "ninc", result.Revision, 10); err != nil || string(data) != "chapter 10\n" {
		t.Fatalf("existing chapter lost: %q %v", data, err)
	}
}

func TestChangedAndRemovedChapters(t *testing.T) {
	dl := &fakeDownloader{texts: map[int]string{2: "changed\n"}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nchg")
	first := publishChapters(t, lib, "nchg", map[int]string{1: "a\n", 2: "b\n", 3: "c\n"})
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nchg", RefreshChapters: []int{2}, RemoveChapters: []int{3}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	result, err := engine.RunJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nchg", result.Revision, 2); err != nil || string(data) != "changed\n" {
		t.Fatalf("changed chapter = %q %v", data, err)
	}
	if _, _, err := lib.ReadChapter(context.Background(), "narou", "nchg", result.Revision, 3); !errors.Is(err, library.ErrRevisionNotFound) {
		t.Fatalf("removed chapter still readable: %v", err)
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "nchg", first, 3); err != nil || string(data) != "c\n" {
		t.Fatalf("old revision lost removal history: %q %v", data, err)
	}
}

func TestInvalidManifestDoesNotPublish(t *testing.T) {
	dl := &fakeDownloader{badHash: true}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nbad")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nbad", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if _, err := engine.RunJob(context.Background(), job.ID); err == nil {
		t.Fatal("invalid manifest published")
	}
	src, err := lib.Source(context.Background(), "narou", "nbad")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision != "" {
		t.Fatalf("current revision = %q, want none", src.CurrentRevision)
	}
	updated, err := lib.GetDownloadJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if updated.Status != "queued" || updated.Attempts != 1 || updated.LastError == "" {
		t.Fatalf("failed attempt not retryable: %+v", updated)
	}
}

func TestRecoverExpiredRunRequeues(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{})
	seedSource(t, lib, "nrec")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nrec", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if _, _, err := lib.ClaimAcquisitionRun(context.Background(), job.ID, -time.Second); err != nil {
		t.Fatalf("claim: %v", err)
	}
	n, err := engine.Recover(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("recover = %d %v", n, err)
	}
	updated, _ := lib.GetDownloadJob(context.Background(), job.ID)
	if updated.Status != "queued" {
		t.Fatalf("status = %q, want queued", updated.Status)
	}
	if _, err := engine.RunJob(context.Background(), job.ID); err != nil {
		t.Fatalf("run after recovery: %v", err)
	}
}

func TestConcurrentRunIsExclusive(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	dl := &fakeDownloader{before: func() {
		select {
		case <-started:
		default:
			close(started)
		}
		<-release
	}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "nconc")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nconc", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); _, err := engine.RunJob(context.Background(), job.ID); results <- err }()
	<-started
	go func() { defer wg.Done(); _, err := engine.RunJob(context.Background(), job.ID); results <- err }()
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	close(results)
	busy := 0
	for err := range results {
		if errors.Is(err, library.ErrJobBusy) || errors.Is(err, library.ErrDownloadJobConflict) {
			busy++
		} else if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
	}
	if busy != 1 {
		t.Fatalf("busy errors = %d, want 1", busy)
	}
	runs, _ := lib.ListAcquisitionRuns(context.Background(), job.ID)
	if len(runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(runs))
	}
}

func TestStagedManifestUploadPublishes(t *testing.T) {
	engine, lib, _ := newEngineTest(t, nil)
	seedSource(t, lib, "nupload")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nupload", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	text := []byte("uploaded\n")
	hash, err := engine.UploadChapter(context.Background(), job.ID, 1, text, "")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	manifest := CompletionManifest{
		Version: 1, RequestSHA256: job.RequestSHA256, Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nupload"}, ExpectedChapters: []int{1},
		Chapters: []ManifestChapter{{Number: 1, Filename: "0001.txt", SHA256: hash}},
	}
	result, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	data, _, err := lib.ReadChapter(context.Background(), "narou", "nupload", result.Revision, 1)
	if err != nil || string(data) != "uploaded\n" {
		t.Fatalf("published upload = %q %v", data, err)
	}
}

func TestCASConflictKeepsHistory(t *testing.T) {
	dl := &fakeDownloader{before: func() {}}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "ncas")
	first := publishChapters(t, lib, "ncas", map[int]string{1: "a\n"})
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "ncas", MissingChapters: []int{2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	// Advance the source while the acquisition is staged; publication must
	// refuse to overwrite the newer revision.
	dl.before = func() {
		_, _ = lib.PublishRevision(context.Background(), library.PublishRequest{
			Provider: "narou", SourceID: "ncas", Language: "ja", Title: "作品",
			Chapters: []library.InputChapter{{Number: 1, Text: []byte("a\n")}, {Number: 3, Text: []byte("c\n")}},
		})
	}
	if _, err := engine.RunJob(context.Background(), job.ID); !errors.Is(err, library.ErrRevisionConflict) {
		t.Fatalf("run error = %v, want revision conflict", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "ncas")
	if src.CurrentRevision == first {
		t.Fatal("concurrent publish did not move the source")
	}
	if data, _, err := lib.ReadChapter(context.Background(), "narou", "ncas", src.CurrentRevision, 3); err != nil || string(data) != "c\n" {
		t.Fatalf("concurrent revision lost: %q %v", data, err)
	}
}

func TestPartialDownloadFailureDoesNotPublish(t *testing.T) {
	engine, lib, _ := newEngineTest(t, &fakeDownloader{fail: "chapter 2 failed"})
	seedSource(t, lib, "npart")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "npart", MissingChapters: []int{1, 2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	if _, err := engine.RunJob(context.Background(), job.ID); err == nil {
		t.Fatal("partial failure published")
	}
	src, err := lib.Source(context.Background(), "narou", "npart")
	if err != nil || src.CurrentRevision != "" {
		t.Fatalf("source after failure = %+v %v", src, err)
	}
	updated, err := lib.GetDownloadJob(context.Background(), job.ID)
	if err != nil || updated.Status != "queued" || updated.Attempts != 1 {
		t.Fatalf("job after failure = %+v %v", updated, err)
	}
}

func TestInitialAcquisitionCASRejectsConcurrentRevision(t *testing.T) {
	dl := &fakeDownloader{}
	engine, lib, _ := newEngineTest(t, dl)
	seedSource(t, lib, "ncas0")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "ncas0", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	dl.before = func() {
		_, _ = lib.PublishRevision(context.Background(), library.PublishRequest{
			Provider: "narou", SourceID: "ncas0", Language: "ja", Title: "作品",
			Chapters: []library.InputChapter{{Number: 1, Text: []byte("concurrent\n")}},
		})
	}
	if _, err := engine.RunJob(context.Background(), job.ID); !errors.Is(err, library.ErrRevisionConflict) {
		t.Fatalf("run error = %v, want revision conflict", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "ncas0")
	data, _, err := lib.ReadChapter(context.Background(), "narou", "ncas0", src.CurrentRevision, 1)
	if err != nil || string(data) != "concurrent\n" {
		t.Fatalf("concurrent revision overwritten: %q %v", data, err)
	}
}

func TestStagedCompletionCASRejectsSourceAdvance(t *testing.T) {
	engine, lib, _ := newEngineTest(t, nil)
	seedSource(t, lib, "nstagecas")
	publishChapters(t, lib, "nstagecas", map[int]string{1: "one\n"})
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nstagecas", MissingChapters: []int{2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	text := []byte("stale client\n")
	hash, err := engine.UploadChapter(context.Background(), job.ID, 2, text, "")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	// Advance the source after staging but before completion.
	publishChapters(t, lib, "nstagecas", map[int]string{1: "one\n", 2: "newer server\n"})
	manifest := CompletionManifest{
		Version: 1, RequestSHA256: job.RequestSHA256, Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nstagecas"}, ExpectedChapters: []int{2},
		Chapters: []ManifestChapter{{Number: 2, Filename: "0002.txt", SHA256: hash}},
	}
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest); !errors.Is(err, library.ErrRevisionConflict) {
		t.Fatalf("complete error = %v, want revision conflict", err)
	}
	src, _ := lib.Source(context.Background(), "narou", "nstagecas")
	data, _, err := lib.ReadChapter(context.Background(), "narou", "nstagecas", src.CurrentRevision, 2)
	if err != nil || string(data) != "newer server\n" {
		t.Fatalf("concurrent staged revision overwritten: %q %v", data, err)
	}
}

func TestCompletedStagedJobRejectsDifferentManifest(t *testing.T) {
	engine, lib, _ := newEngineTest(t, nil)
	seedSource(t, lib, "nstageidem")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nstageidem", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	hash, err := engine.UploadChapter(context.Background(), job.ID, 1, []byte("one\n"), "")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	manifest := CompletionManifest{
		Version: 1, RequestSHA256: job.RequestSHA256, Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nstageidem"}, ExpectedChapters: []int{1},
		Chapters: []ManifestChapter{{Number: 1, Filename: "0001.txt", SHA256: hash}},
	}
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest); err != nil {
		t.Fatalf("complete: %v", err)
	}
	manifest.Version = 999
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest); !errors.Is(err, library.ErrDownloadJobConflict) {
		t.Fatalf("different completed manifest error = %v, want conflict", err)
	}
}

func TestCompletionRejectsSymlinkedOutputDir(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(outside, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	text := []byte("one\n")
	sum := sha256.Sum256(text)
	if err := os.WriteFile(filepath.Join(outside, "0001.txt"), text, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	stage := filepath.Join(root, "stage")
	if err := os.MkdirAll(stage, 0o700); err != nil {
		t.Fatalf("mkdir stage: %v", err)
	}
	link := filepath.Join(stage, "out")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	hash := hex.EncodeToString(sum[:])
	manifest := CompletionManifest{
		Version: 1, RequestSHA256: "abc", Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nsym"}, OutputDir: link,
		ExpectedChapters: []int{1},
		Chapters:         []ManifestChapter{{Number: 1, Filename: "0001.txt", SHA256: hash}},
	}
	if _, err := ValidateCompletion(manifest, "abc", "narou", "nsym", link, []int{1}); err == nil {
		t.Fatal("symlinked output_dir was accepted")
	}
}

func TestBoundedCASConflictCanBeRetriedAfterRecreate(t *testing.T) {
	engine, lib, _ := newEngineTest(t, nil)
	seedSource(t, lib, "nretry")
	publishChapters(t, lib, "nretry", map[int]string{1: "one\n"})
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nretry", MissingChapters: []int{2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	hash, err := engine.UploadChapter(context.Background(), job.ID, 2, []byte("stale\n"), "")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	publishChapters(t, lib, "nretry", map[int]string{1: "one\n", 2: "newer\n"})
	manifest := CompletionManifest{
		Version: 1, RequestSHA256: job.RequestSHA256, Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nretry"}, ExpectedChapters: []int{2},
		Chapters: []ManifestChapter{{Number: 2, Filename: "0002.txt", SHA256: hash}},
	}
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest); !errors.Is(err, library.ErrRevisionConflict) {
		t.Fatalf("complete error = %v, want conflict", err)
	}
	failed, _ := lib.GetDownloadJob(context.Background(), job.ID)
	if failed.Status != "failed" {
		t.Fatalf("job status = %q, want failed", failed.Status)
	}
	// The same canonical request resets the failed job and clears staging.
	reopened, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nretry", MissingChapters: []int{2}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("recreate: %v", err)
	}
	if reopened.ID != job.ID || reopened.Status != "queued" {
		t.Fatalf("reopened job = %+v", reopened)
	}
	hash2, err := engine.UploadChapter(context.Background(), job.ID, 2, []byte("fresh\n"), "")
	if err != nil {
		t.Fatalf("re-upload: %v", err)
	}
	manifest.Chapters[0].SHA256 = hash2
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, manifest); err != nil {
		t.Fatalf("retry complete: %v", err)
	}
}

func TestStagedManifestRequiresExactShape(t *testing.T) {
	engine, lib, _ := newEngineTest(t, nil)
	seedSource(t, lib, "nshape")
	job, err := lib.CreateAcquisitionJob(context.Background(), library.DownloadJobInput{
		Provider: "narou", SourceID: "nshape", MissingChapters: []int{1}, RequestedBy: "test", Trigger: "event",
	})
	if err != nil {
		t.Fatalf("job: %v", err)
	}
	hash, err := engine.UploadChapter(context.Background(), job.ID, 1, []byte("one\n"), "")
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	bad := CompletionManifest{
		Version: 1, RequestSHA256: job.RequestSHA256, Status: "complete",
		Source: SourceRef{Provider: "narou", ID: "nshape"}, ExpectedChapters: []int{999},
		Chapters: []ManifestChapter{{Number: 1, Filename: "0001.txt", SHA256: hash}},
	}
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, bad); err == nil {
		t.Fatal("manifest with a different expected set was accepted")
	}
	bad.ExpectedChapters = []int{1}
	bad.Chapters[0].SHA256 = ""
	if _, err := engine.CompleteStagedJob(context.Background(), job.ID, bad); err == nil {
		t.Fatal("manifest with an empty chapter hash was accepted")
	}
}
