package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

func reviewedBookFixture(t *testing.T, withRoot bool) (*inventoryEnv, string) {
	e := openInventoryEnv(t, "", "", withRoot, RuntimeConfig{}, true)
	w := seedWork(t, e.db, store.TitleInput{Text: "review", Kind: domain.TitleOriginal, Provenance: "manual"})
	return e, seedEdition(t, e.db, w, domain.KindWebNovel)
}

func TestReviewedJob(t *testing.T) {
	e, id := reviewedBookFixture(t, true)
	inventoryBindAndPublish(t, e, id, "n1234ab", "ja", "Original", map[int]string{1: "ja"})
	j, err := e.svc.CreateLibraryDownloadJob(e.ctx, app.CreateDownloadJobRequest{Provider: "narou", SourceID: "n1234ab", MissingChapters: []int{2}, Trigger: "manual"}, "tester")
	if err != nil {
		t.Fatal(err)
	}
	const synthetic = "/fake/download/run-123/not-a-real-library"
	_, err = e.svc.SubmitLibraryDownloadResult(e.ctx, j.ID, app.SubmitDownloadResultRequest{Status: "failed", Error: "could not open " + synthetic})
	if err != nil {
		t.Fatal(err)
	}
	r := e.call(ToolGetLibraryJob, map[string]any{"job_id": j.ID})
	var job library.DownloadJob
	inventoryDecode(t, r, &job)
	serialized, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != "failed" || job.Result == nil || job.Result.Status != "failed" || strings.Contains(string(serialized), synthetic) {
		t.Fatalf("bad job projection: %s", serialized)
	}
}

func TestReviewedMissingTranslation(t *testing.T) {
	e, id := reviewedBookFixture(t, true)
	ja := map[int]string{1: "original"}
	pub := inventoryBindAndPublish(t, e, id, "n1234ab", "ja", "Original", ja)
	ru := "Перевод"
	v := inventoryTranslation(t, e, id, "n1234ab", "ru", pub.RevisionID, "test", ja, map[int]string{1: ru}, true)
	if _, err := e.db.DB().Exec("UPDATE translation_versions SET status='published' WHERE id=?", v.ID); err != nil {
		t.Fatal(err)
	}
	get := func() bookStatusView {
		var s bookStatusView
		inventoryDecode(t, e.call(ToolGetBookStatus, map[string]any{"edition_id": id}), &s)
		return s
	}
	if get().PublishedTranslation == nil {
		t.Fatal("missing before removal")
	}
	_, chapter, err := e.svc.ReadLibraryTranslationChapter(e.ctx, id, v.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	hash := chapter.BlobSHA256
	path := filepath.Join(e.root, "blobs", hash[:2], hash)
	if err := os.Rename(path, path+".absent"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.ReadLibraryTranslationChapter(e.ctx, id, v.ID, 1); err == nil {
		t.Fatal("expected read failure")
	}
	after := get()
	assertUnverified := func(got bookStatusView) {
		t.Helper()
		if got.PublishedTranslation != nil || len(got.PublishedTranslations) != 0 || !got.Partial || len(got.Translations) != 1 || got.Translations[0].Verified || got.Translations[0].VerificationIssue != "translation_content_unverified" {
			t.Errorf("unreadable translation: %+v", got)
		}
	}
	assertUnverified(after)
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	assertUnverified(get())
	if err := os.WriteFile(path, []byte(ru), 0600); err != nil {
		t.Fatal(err)
	}
	if x := get(); x.PublishedTranslation == nil || x.Partial {
		t.Fatal("repair not reflected by fresh read")
	}
}

func TestReviewedWatchUnknown(t *testing.T) {
	f := newFakeWatchServer(t)
	e := openWatchTestEnv(t, f.client)
	linked := seedLinkedWatch(t, e, f)
	get := func() bookStatusView {
		var s bookStatusView
		watchDecode(t, e.call(ToolGetBookStatus, map[string]any{"edition_id": linked.EditionID}), &s)
		return s
	}
	if x := get(); len(x.Upstreams) != 1 || x.Upstreams[0].InventoryState != "complete" ||
		x.Upstreams[0].LastActiveChapter == nil || *x.Upstreams[0].LastActiveChapter != 210 || x.ImportedEvents == nil || *x.ImportedEvents != 0 {
		t.Fatal("baseline")
	}
	f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Complete = watchBool(false) })
	partial := get()
	f.update(watchLinkedID, func(r *fakeWatchRecord) {
		r.Complete = watchBool(true)
		r.Pages = []fakeInventoryPage{{After: "", Items: []watcher.Item{}, Next: "", Total: 0}}
	})
	empty := get()
	f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Pages = nil })
	failed := get()
	f.update(watchLinkedID, func(r *fakeWatchRecord) { r.Complete = nil })
	for state, got := range map[string]bookStatusView{"incomplete": partial, "empty": empty, "unavailable": failed, "missing": get()} {
		if len(got.Upstreams) != 1 || got.Upstreams[0].LastActiveChapter != nil || got.Upstreams[0].InventoryState != state || got.Partial != (state != "empty") {
			t.Errorf("expected %s, got %+v", state, got)
		}
	}
	var history watchHistoryView
	watchDecode(t, e.call(ToolGetWatchHistory, map[string]any{"edition_id": linked.EditionID, "source_id": watchTestSource}), &history)
	if history.InventoryState != "missing" {
		t.Fatalf("missing snapshot: %+v", history)
	}
}

func TestReviewedUnconfigured(t *testing.T) {
	e, id := reviewedBookFixture(t, false)
	r := e.call(ToolGetBookStatus, map[string]any{"edition_id": id})
	var status bookStatusView
	inventoryDecode(t, r, &status)
	if !status.Partial || len(status.Issues) != 1 || status.Issues[0] != "library_unconfigured" || status.ImportedEvents == nil || status.EditionID != id {
		t.Fatalf("missing partial catalog response: %+v", status)
	}
}

func TestReviewedMissingRoot(t *testing.T) {
	e, id := reviewedBookFixture(t, true)
	inventoryBindAndPublish(t, e, id, "n1234ab", "ja", "Original", map[int]string{1: "ja"})
	edition, err := e.svc.GetEdition(e.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.RecordProgress(e.ctx, app.RecordProgressRequest{
		MutationBase: app.MutationBase{RequestID: "progress-before-detach",
			Actor: app.Actor{Principal: "test", Origin: domain.OriginUser}, ExpectedRevision: &edition.Revision},
		EditionID: id, Unit: domain.UnitChapter, Position: "42", ObservedAt: time.Now().UTC(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.root, e.root+".offline"); err != nil {
		t.Fatal(err)
	}
	r := e.call(ToolGetLibraryEdition, map[string]any{"edition_id": id})
	if !r.IsError || failureCode(t, r) != "storage_error" {
		t.Fatal("expected storage_error")
	}
	watch := e.call(ToolGetWatchStatus, map[string]any{"edition_id": id, "source_id": "n1234ab"})
	if !watch.IsError || failureCode(t, watch) != "storage_error" {
		t.Fatal("expected watch read to fail on missing root")
	}
	var status bookStatusView
	inventoryDecode(t, e.call(ToolGetBookStatus, map[string]any{"edition_id": id}), &status)
	if !status.Partial || len(status.Issues) != 1 || status.Issues[0] != "library_unavailable" || status.ImportedEvents == nil {
		t.Fatalf("expected unavailable content, got %+v", status)
	}
	if status.Progress.Chapter == nil || status.Progress.Chapter.Position != "42" {
		t.Fatal("lost personal progress while content was offline")
	}
	if dirs, err := os.ReadDir(e.root); !os.IsNotExist(err) {
		t.Errorf("get_library_edition recreated missing unpinned volume with %d entries, code=%s", len(dirs), failureCode(t, r))
	}
}

func TestReviewedOpenWorldTools(t *testing.T) {
	e, _ := reviewedBookFixture(t, false)
	result, err := e.session.ListTools(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		ToolGetWatchStatus: true, ToolGetWatchHistory: true, ToolListWatches: true,
		ToolSearchArtwork: true, ToolGetBookStatus: true, ToolGetArtworkImage: false,
		ToolGetArtworkPreview: false, ToolReadOriginal: false, ToolGetLibraryJob: false,
	}
	for _, tool := range result.Tools {
		external, ok := want[tool.Name]
		if !ok {
			continue
		}
		a := tool.Annotations
		if a == nil || !a.ReadOnlyHint || a.OpenWorldHint == nil || *a.OpenWorldHint != external {
			t.Errorf("%s annotations: %+v", tool.Name, a)
		}
		delete(want, tool.Name)
	}
	if len(want) > 0 {
		t.Errorf("missing tools %v", want)
	}
}

func TestMCPWriteHints(t *testing.T) {
	env := openInventoryEnv(t, "", "", false, RuntimeConfig{}, true)
	result, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	external := map[string]bool{"change_watch": true, "confirm_watch": true, "discover_book": true, "create_entry": true, "create_download_job": true, "request_downloads": true, "set_acquisition_policy": true}
	additive := map[string]bool{"propose_edits": true, "bind_release": true, "import_releases": true, "create_translation_draft": true, "import_translation": true}
	for _, tool := range result.Tools {
		a := tool.Annotations
		if a == nil {
			t.Fatalf("missing hints for %s", tool.Name)
		}
		if a.ReadOnlyHint {
			continue
		}
		if a.OpenWorldHint == nil || *a.OpenWorldHint != external[tool.Name] || a.DestructiveHint == nil || *a.DestructiveHint == additive[tool.Name] {
			t.Errorf("incorrect write hints for %s", tool.Name)
		}
	}
}
