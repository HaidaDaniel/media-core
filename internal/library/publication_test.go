package library

import (
	"errors"
	"os"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestPublicationImportSiblings(t *testing.T) {
	ctx := t.Context()
	st, db, _ := newTestStore(t)
	if _, err := st.BindSource(ctx, "local", "source", "e1", "ja", "Fixture"); err != nil {
		t.Fatal(err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{Provider: "local", SourceID: "source", Language: "ja", Title: "Fixture", Chapters: []InputChapter{chapter(7, "a")}})
	if err != nil {
		t.Fatal(err)
	}
	req := ImportExternalTranslationRequest{EditionID: "e1", Provider: "local", SourceID: "source", Language: "ru", SourceRevision: pub.RevisionID, Chapters: []InputChapter{chapter(7, "one")}}
	a, err := st.ImportExternalTranslation(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.Chapters[0] = chapter(7, "two")
	b, err := st.ImportExternalTranslation(ctx, req)
	if err != nil || a.ID == b.ID {
		t.Fatalf("changed import reused sibling=%t error=%v", a.ID == b.ID, err)
	}
	again, err := st.ImportExternalTranslation(ctx, req)
	if err != nil || again.ID != b.ID {
		t.Fatal("lost retry", err)
	}
	var n int
	if err := db.DB().QueryRow("SELECT COUNT(DISTINCT import_identity) FROM translation_versions WHERE origin='imported' AND translator_run_id IS NULL").Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
}

func TestPublicationSelection(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.Web)
	src, err := st.BindSource(ctx, "local", "book", "e1", "ja", "Fixture")
	if err != nil {
		t.Fatal(err)
	}
	req := PublishRequest{Provider: "local", SourceID: "book", Language: "ja", Title: "Fixture"}
	for i := 0; i < 10; i++ {
		req.Chapters = append(req.Chapters, chapter(2*i+1, "source"))
	}
	rev, err := st.PublishRevision(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	key := order.Entries[2].Key
	makeChoice := func(text string) ChapterChoice {
		v, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", SourceRevision: rev.RevisionID, Language: "ru", TranslatorRunID: text})
		if err != nil {
			t.Fatal(err)
		}
		c, err := st.PutTranslationChapter(ctx, v.ID, 5, []byte(text), "")
		if err != nil {
			t.Fatal(err)
		}
		return ChapterChoice{EditionID: "e1", SourceID: src.SourceID, Revision: rev.RevisionID, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256, Key: key}
	}
	a, b := makeChoice("first"), makeChoice("second")
	read := func(seq int64, want string) {
		t.Helper()
		p, data, err := st.ReadPublishedChapter(ctx, "e1", src.SourceID, key, "ru", seq)
		if err != nil || string(data) != want || p.Number != 5 || p.Layer != "machine" || p.Actor != "shared_owner" {
			t.Fatalf("read %d, number %d, matches %t: %v", seq, p.Number, string(data) == want, err)
		}
	}
	if _, _, err := st.ReadPublishedChapter(ctx, "e1", src.SourceID, key, "ru", 0); !errors.Is(err, ErrTranslationNotFound) {
		t.Fatal("draft visible", err)
	}
	wrong := a
	wrong.Key = order.Entries[3].Key
	if _, err := st.SelectChapter(ctx, wrong); !errors.Is(err, ErrTranslationNotFound) {
		t.Fatal("missing draft accepted", err)
	}
	wrong = a
	wrong.BlobSHA256 = b.BlobSHA256
	if _, err := st.SelectChapter(ctx, wrong); !errors.Is(err, ErrTranslationConflict) {
		t.Fatal("wrong digest accepted", err)
	}
	first, err := st.SelectChapter(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := st.SelectChapter(ctx, a); err != nil || again != first {
		t.Fatal("lost replay", err)
	}
	read(0, "first")
	for i, c := range order.Entries {
		if i == 2 {
			continue
		}
		if _, _, err := st.ReadPublishedChapter(ctx, "e1", src.SourceID, c.Key, "ru", 0); !errors.Is(err, ErrTranslationNotFound) {
			t.Fatal(i, err)
		}
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", a.VersionID); !errors.Is(err, ErrNotReady) {
		t.Fatal(err)
	}
	if _, err := st.PutTranslationChapter(ctx, a.VersionID, 5, []byte("overwrite"), ""); !errors.Is(err, ErrTranslationConflict) {
		t.Fatal(err)
	}
	if _, err := st.PutTranslationChapter(ctx, a.VersionID, 5, []byte("first"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SelectChapter(ctx, b); !errors.Is(err, ErrTranslationConflict) {
		t.Fatal("stale previous choice", err)
	}
	b.PreviousSeq = first.Seq
	second, err := st.SelectChapter(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	read(0, "second")
	read(first.Seq, "first")
	if _, err := st.PutTranslationChapter(ctx, a.VersionID, 5, []byte("earlier"), ""); !errors.Is(err, ErrTranslationConflict) {
		t.Fatal(err)
	}
	a.PreviousSeq = second.Seq
	third, err := st.SelectChapter(ctx, a)
	if err != nil || third.Seq <= second.Seq {
		t.Fatal(err)
	}
	read(0, "first")
	read(second.Seq, "second")
	for _, q := range []string{"DELETE FROM chapter_publications", "INSERT OR REPLACE INTO chapter_publications SELECT * FROM chapter_publications", "UPDATE chapter_publications SET layer='imported'", "UPDATE translation_chapters SET blob_sha256='changed'", "DELETE FROM translation_chapters", "INSERT OR REPLACE INTO translation_chapters SELECT * FROM translation_chapters"} {
		if _, err := db.DB().Exec(q); err == nil {
			t.Fatal(q)
		}
	}
	for i, c := range order.Entries {
		if i != 2 {
			if _, err := st.PutTranslationChapter(ctx, a.VersionID, c.Number, []byte("more"), ""); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v, err := st.FinalizeTranslationVersion(ctx, "e1", a.VersionID); err != nil || v.Status != "approved" {
		t.Fatal(v.Status, err)
	}
	req.Chapters[2] = chapter(5, "advanced")
	if _, err := st.PublishRevision(ctx, req); err != nil {
		t.Fatal(err)
	}
	b.PreviousSeq = third.Seq
	if _, err := st.SelectChapter(ctx, b); !errors.Is(err, ErrRevisionConflict) {
		t.Fatal("stale source accepted", err)
	}
	read(first.Seq, "first")
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM chapter_publications").Scan(&n); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	path, err := st.layout.blobPath(a.BlobSHA256)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, data, err := st.ReadPublishedChapter(ctx, "e1", src.SourceID, key, "ru", first.Seq); err == nil || len(data) != 0 {
		t.Fatal("corrupt blob returned")
	}
	t.Log("1/10 selected, 3 choices after rollback, finalization required 10/10, stale and corrupt content rejected")
}

func TestPublicationConcurrentChoice(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.Web)
	src, err := st.BindSource(ctx, "local", "book", "e1", "ja", "Fixture")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{Provider: "local", SourceID: "book", Language: "ja", Title: "Fixture", Chapters: []InputChapter{chapter(9, "source")}})
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, pub.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	var choices []ChapterChoice
	for _, text := range []string{"one", "two"} {
		v, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", SourceRevision: pub.RevisionID, Language: "ru", TranslatorRunID: text})
		if err != nil {
			t.Fatal(err)
		}
		c, err := st.PutTranslationChapter(ctx, v.ID, 9, []byte(text), "")
		if err != nil {
			t.Fatal(err)
		}
		choices = append(choices, ChapterChoice{EditionID: "e1", SourceID: src.SourceID, Revision: pub.RevisionID, Key: order.Entries[0].Key, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256})
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, choice := range choices {
		go func() { <-start; _, err := st.SelectChapter(ctx, choice); results <- err }()
	}
	close(start)
	var wins, conflicts, n int
	for range choices {
		if err := <-results; err == nil {
			wins++
		} else if errors.Is(err, ErrTranslationConflict) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if err := db.DB().QueryRow("SELECT count(*) FROM chapter_publications").Scan(&n); err != nil || wins != 1 || conflicts != 1 || n != 1 {
		t.Fatalf("wins %d conflicts %d rows %d %v", wins, conflicts, n, err)
	}
}
