package library

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestConcurrentDifferentPublishesHaveOneWinner(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "ncas", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	empty := ""
	start := make(chan struct{})
	type outcome struct {
		err error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	texts := []string{"first\n", "second\n"}
	for _, text := range texts {
		text := text
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := st.PublishRevision(ctx, PublishRequest{
				Provider: "narou", SourceID: "ncas", Language: "ja", Title: "t",
				ExpectedRevision: &empty,
				Chapters:         []InputChapter{chapter(1, text)},
			})
			results <- outcome{err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success, conflicts := 0, 0
	for result := range results {
		switch {
		case result.err == nil:
			success++
		case errors.Is(result.err, ErrRevisionConflict):
			conflicts++
		default:
			t.Fatalf("unexpected publish error: %v", result.err)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatalf("success=%d conflicts=%d, want 1/1", success, conflicts)
	}
	src, err := st.Source(ctx, "narou", "ncas")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision == "" {
		t.Fatal("winner did not set a current revision")
	}
}

func TestConcurrentFinalizeIsIdempotent(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nfin", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nfin", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "a\n"), chapter(2, "b\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	version, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{
		EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID,
	})
	if err != nil {
		t.Fatalf("create version: %v", err)
	}
	for _, c := range []struct {
		number int
		hash   string
	}{{1, SHA256([]byte("a\n"))}, {2, SHA256([]byte("b\n"))}} {
		if _, err := st.PutTranslationChapter(ctx, version.ID, c.number, []byte("translated\n"), c.hash); err != nil {
			t.Fatalf("put chapter: %v", err)
		}
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := st.FinalizeTranslationVersion(ctx, "e1", version.ID)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent finalize: %v", err)
		}
	}
	final, err := st.translationVersionByID(ctx, version.ID)
	if err != nil {
		t.Fatalf("read version: %v", err)
	}
	if final.Status != "approved" {
		t.Fatalf("status = %q, want approved", final.Status)
	}
	raw, err := os.ReadFile(filepath.Join(root, "translations", "e1", version.ID, "translation.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if manifest.Status != "approved" {
		t.Fatalf("manifest status = %q, want approved", manifest.Status)
	}
}

func TestTranslationWriteRejectsChangedSourceHash(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nhash", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nhash", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "source\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	version, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{
		EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID,
	})
	if err != nil {
		t.Fatalf("create version: %v", err)
	}
	_, err = st.PutTranslationChapter(ctx, version.ID, 1, []byte("translated\n"), SHA256([]byte("different\n")))
	if !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("error = %v, want revision conflict", err)
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", version.ID); !errors.Is(err, ErrNotReady) {
		t.Fatalf("finalize incomplete version error = %v, want not ready", err)
	}
}

func TestConcurrentIdenticalTranslationCreatesOneVersion(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "ncreate", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "ncreate", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "a\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	req := CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID, TranslatorRunID: "run"}
	start := make(chan struct{})
	var wg sync.WaitGroup
	ids := make(chan string, 16)
	errs := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			v, err := st.CreateTranslationVersion(ctx, req)
			if err != nil {
				errs <- err
				return
			}
			ids <- v.ID
		}()
	}
	close(start)
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatalf("create: %v", err)
	}
	seen := map[string]bool{}
	for id := range ids {
		seen[id] = true
	}
	if len(seen) != 1 {
		t.Fatalf("distinct version ids = %d, want 1 (%v)", len(seen), seen)
	}
	var count int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM translation_versions WHERE edition_id = 'e1'`).Scan(&count); err != nil {
		t.Fatalf("count versions: %v", err)
	}
	if count != 1 {
		t.Fatalf("translation version rows = %d, want 1", count)
	}
}

func TestRestoreDraftManifestOnlyWhenStillDraft(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nrestore", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nrestore", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "a\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	approved, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID, TranslatorRunID: "run-a"})
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if _, err := st.PutTranslationChapter(ctx, approved.ID, 1, []byte("x\n"), SHA256([]byte("a\n"))); err != nil {
		t.Fatalf("put: %v", err)
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", approved.ID); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	dir, _ := st.layout.translationDir("e1", approved.ID)
	before, err := os.ReadFile(filepath.Join(dir, "translation.json"))
	if err != nil {
		t.Fatalf("read approved manifest: %v", err)
	}
	st.restoreDraftManifestIfDraft(ctx, dir, approved)
	after, err := os.ReadFile(filepath.Join(dir, "translation.json"))
	if err != nil || string(after) != string(before) {
		t.Fatalf("approved manifest was reverted: %v", err)
	}

	draft, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID, TranslatorRunID: "run-b"})
	if err != nil {
		t.Fatalf("draft version: %v", err)
	}
	draftDir, _ := st.layout.translationDir("e1", draft.ID)
	approvedView := draft
	approvedView.Status = "approved"
	if err := st.writeTranslationManifest(draftDir, approvedView); err != nil {
		t.Fatalf("write approved manifest: %v", err)
	}
	st.restoreDraftManifestIfDraft(ctx, draftDir, draft)
	raw, err := os.ReadFile(filepath.Join(draftDir, "translation.json"))
	if err != nil {
		t.Fatalf("read restored manifest: %v", err)
	}
	var manifest struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Status != "draft" {
		t.Fatalf("draft manifest not restored: %+v %v", manifest, err)
	}
}

// Pause at the storage boundary with a real draft snapshot and staged blob.
// Another writer commits first. No sleep or scheduler ordering is required.
func TestTranslationCommitFence(t *testing.T) {
	for _, action := range []string{"advance", "approve", "missing", "extra", "modified", "retry"} {
		t.Run(action, func(t *testing.T) {
			st, db, root := newTestStore(t)
			ctx := t.Context()
			if _, err := st.BindSource(ctx, "narou", "fence", "e1", "ja", "Fixture"); err != nil {
				t.Fatal(err)
			}
			req := PublishRequest{Provider: "narou", SourceID: "fence", Language: "ja", Title: "Fixture", Chapters: []InputChapter{chapter(1, "first"), chapter(7, "last")}}
			pub, err := st.PublishRevision(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			v, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: pub.RevisionID})
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range []int{1, 7} {
				if _, err = st.PutTranslationChapter(ctx, v.ID, n, []byte("original"), ""); err != nil {
					t.Fatal(err)
				}
			}
			snapshot, err := st.translationVersionByID(ctx, v.ID)
			if err != nil {
				t.Fatal(err)
			}
			delayed := []byte("late")
			if err = st.putBlob(delayed); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "translations", "e1", v.ID, "translation.json")
			manifest := func() string {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			before := manifest()
			wantStatus := "draft"
			switch action {
			case "advance":
				req.Chapters[0] = chapter(1, "new")
				if _, err = st.PublishRevision(ctx, req); err != nil {
					t.Fatal(err)
				}
				if _, err = st.commitTranslationChapter(ctx, snapshot, 1, SHA256([]byte("first")), SHA256(delayed)); !errors.Is(err, ErrRevisionConflict) {
					t.Errorf("late PUT = %v, want revision conflict", err)
				}
				if _, err = st.approveDraft(ctx, snapshot); !errors.Is(err, ErrRevisionConflict) {
					t.Errorf("late finalize = %v, want revision conflict", err)
				}
			case "approve":
				approved, err := st.FinalizeTranslationVersion(ctx, "e1", v.ID)
				if err != nil {
					t.Fatal(err)
				}
				before = manifest()
				if _, err = st.commitTranslationChapter(ctx, snapshot, 1, SHA256([]byte("first")), SHA256(delayed)); !errors.Is(err, ErrTranslationConflict) {
					t.Errorf("late PUT = %v, want translation conflict", err)
				}
				if replay, err := st.approveDraft(ctx, snapshot); err != nil || replay != approved {
					t.Fatalf("replay differs %v", err)
				}
				wantStatus = "approved"
			case "retry":
				if _, err = db.DB().Exec("CREATE TRIGGER fail_chapter BEFORE UPDATE ON translation_chapters WHEN NEW.status='approved' AND NEW.number=7 BEGIN SELECT RAISE(IGNORE); END"); err != nil {
					t.Fatal(err)
				}
				if _, err = st.FinalizeTranslationVersion(ctx, "e1", v.ID); err == nil || manifest() != before {
					t.Fatal("injected failure should retain draft")
				}
				if _, err = db.DB().Exec("DROP TRIGGER fail_chapter"); err != nil {
					t.Fatal(err)
				}
				if _, err = st.FinalizeTranslationVersion(ctx, "e1", v.ID); err != nil {
					t.Fatal(err)
				}
				before = manifest()
				if _, err = st.FinalizeTranslationVersion(ctx, "e1", v.ID); err != nil {
					t.Fatal(err)
				}
				wantStatus = "approved"
			default:
				q := map[string]string{"missing": "DELETE FROM translation_chapters WHERE version_id=? AND number=7", "extra": "UPDATE translation_chapters SET number=8 WHERE version_id=? AND number=7", "modified": "UPDATE translation_chapters SET source_sha256='wrong' WHERE version_id=? AND number=7"}[action]
				if _, err = db.DB().Exec(q, v.ID); err != nil {
					t.Fatal(err)
				}
				if _, err = st.approveDraft(ctx, snapshot); !errors.Is(err, ErrNotReady) {
					t.Errorf("changed membership accepted: %v", err)
				}
			}
			after, err := st.translationVersionByID(ctx, v.ID)
			if err != nil || after.Status != wantStatus || manifest() != before {
				t.Errorf("version=%s want %s, unchanged manifest=%t error=%v", after.Status, wantStatus, manifest() == before, err)
			}
			data, c, err := st.ReadTranslationChapter(ctx, "e1", v.ID, 1)
			if err != nil || string(data) != "original" || c.Status != wantStatus {
				t.Errorf("chapter status=%s unchanged=%t err=%v", c.Status, string(data) == "original", err)
			}
		})
	}
}
