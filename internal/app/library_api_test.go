package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func newLibraryService(t *testing.T) (*Service, *store.Database, string, string) {
	t.Helper()
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")
	if err := os.MkdirAll(state, 0o700); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	maint, err := store.OpenForMaintenance(state)
	if err != nil {
		t.Fatalf("OpenForMaintenance: %v", err)
	}
	if _, err := store.RunMigrations(maint.DB()); err != nil {
		maint.Close()
		t.Fatalf("RunMigrations: %v", err)
	}
	if err := maint.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}
	db, err := store.Open(state)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return NewService(db, WithLibraryRoot(root)), db, state, root
}

func librarySeedEntry(t *testing.T, svc *Service, requestID string) (string, string) {
	t.Helper()
	kind := domain.KindWebNovel
	res, err := svc.CreateLibraryEntry(context.Background(), AdditionRequest{
		MutationBase: MutationBase{RequestID: requestID, Actor: Actor{Principal: "test", Origin: domain.OriginUser}},
		Titles:       []store.TitleInput{{Text: "Library " + requestID, Kind: domain.TitleOriginal, Provenance: "manual"}},
		Kind:         &kind,
	})
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	if res.EditionID == nil {
		t.Fatal("create entry: no edition")
	}
	return res.WorkID, *res.EditionID
}

func TestLibraryAPIStateSurvivesBackupRestore(t *testing.T) {
	svc, db, state, root := newLibraryService(t)
	ctx := context.Background()
	_, editionID := librarySeedEntry(t, svc, "backup")
	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nbackup", EditionID: editionID, Language: "ja", Title: "作品",
	}); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "nbackup", Language: "ja", Title: "作品",
		Chapters: []PublishChapter{{Number: 1, Filename: library.CanonicalFileName(1), Text: "源\n"}},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	key, err := svc.CreateAPIKey(ctx, "backup-key", []string{store.ScopeLibraryRead})
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	if _, err := svc.SetAcquisitionPolicy(ctx, AcquisitionPolicyRequest{Provider: "narou", SourceID: "nbackup", Mode: "automatic"}); err != nil {
		t.Fatalf("acquisition policy: %v", err)
	}
	job, err := svc.CreateLibraryDownloadJob(ctx, CreateDownloadJobRequest{Provider: "narou", SourceID: "nbackup", MissingChapters: []int{2}, RefreshChapters: []int{1}, Trigger: "event", MaxAttempts: 7}, key.ID)
	if err != nil {
		t.Fatalf("download job: %v", err)
	}
	version, err := svc.CreateLibraryTranslation(ctx, CreateTranslationRequest{
		EditionID: editionID, Language: "ru", SourceRevision: pub.RevisionID, TranslatorRunID: "run",
	})
	if err != nil {
		t.Fatalf("create translation: %v", err)
	}
	if _, err := svc.PutLibraryTranslationChapter(ctx, editionID, version.ID, PutTranslationChapterRequest{
		Number: 1, SourceSHA256: library.SHA256([]byte("源\n")), Text: "перевод\n",
	}); err != nil {
		t.Fatalf("put translation: %v", err)
	}
	if _, err := svc.FinalizeLibraryTranslation(ctx, editionID, version.ID); err != nil {
		t.Fatalf("finalize: %v", err)
	}

	dest := filepath.Join(t.TempDir(), "backups")
	archive, err := svc.CreateBackup(ctx, BackupRequest{DestDir: dest, Name: "library"})
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close source db: %v", err)
	}
	restoredState := filepath.Join(t.TempDir(), "state")
	if _, err := Restore(ctx, RestoreRequest{Archive: archive.Archive, StateDir: restoredState}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	restoredDB, err := store.Open(restoredState)
	if err != nil {
		t.Fatalf("open restored: %v", err)
	}
	defer restoredDB.Close()
	restored := NewService(restoredDB, WithLibraryRoot(root))

	// The raw key was never stored; its hash still authenticates after restore.
	auth, err := restored.AuthenticateAPIKey(ctx, key.Key)
	if err != nil || auth == nil {
		t.Fatalf("restored key auth = %v, %v", auth, err)
	}
	restoredJob, err := restored.LibraryDownloadJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("restored download job: %v", err)
	}
	if restoredJob.Trigger != "event" || restoredJob.MaxAttempts != 7 || len(restoredJob.RefreshChapters) != 1 {
		t.Fatalf("restored job = %+v", restoredJob)
	}
	restoredPolicy, err := restored.GetAcquisitionPolicy(ctx, "narou", "nbackup")
	if err != nil || restoredPolicy.Mode != "automatic" {
		t.Fatalf("restored policy = %+v %v", restoredPolicy, err)
	}
	detail, err := restored.LibraryTranslation(ctx, editionID, version.ID)
	if err != nil {
		t.Fatalf("restored translation: %v", err)
	}
	if detail.Status != "approved" {
		t.Fatalf("restored translation status = %q", detail.Status)
	}
	data, chapter, err := restored.ReadLibrarySourceChapter(ctx, "narou", "nbackup", pub.RevisionID, 1)
	if err != nil {
		t.Fatalf("restored content read: %v", err)
	}
	if string(data) != "源\n" || chapter.SourceSHA256 != library.SHA256([]byte("源\n")) {
		t.Fatalf("restored chapter = %q %q", data, chapter.SourceSHA256)
	}
	var export bytes.Buffer
	doc, err := restored.Export(ctx, &export)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	seen := map[string]bool{}
	for _, table := range doc.Tables {
		seen[table.Name] = true
	}
	for _, name := range []string{"api_keys", "api_audit", "download_jobs", "acquisition_policies", "acquisition_runs", "acquisition_remote_chapters", "translation_versions", "content_revisions"} {
		if !seen[name] {
			t.Fatalf("export is missing %s", name)
		}
	}
	_ = state
}

func TestLibraryAPIErrorMappingAndCanonicalOrder(t *testing.T) {
	svc, db, _, _ := newLibraryService(t)
	defer db.Close()
	ctx := context.Background()
	_, editionID := librarySeedEntry(t, svc, "err1")
	_, otherEdition := librarySeedEntry(t, svc, "err2")

	expectCode := func(name string, err error, want ErrorCode) {
		t.Helper()
		var appErr *AppError
		if !errors.As(err, &appErr) || appErr.Code != want {
			t.Fatalf("%s: error = %v, want %s", name, err, want)
		}
	}
	_, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nmissing", EditionID: "no-such-edition", Language: "ja", Title: "t",
	})
	expectCode("missing edition", err, ErrNotFound)
	_, err = svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "nmissing", Title: "t",
		Chapters: []PublishChapter{{Number: 1, Text: "a\n"}},
	})
	expectCode("missing language", err, ErrInvalidArgument)

	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nconflict", EditionID: editionID, Language: "ja", Title: "t",
	}); err != nil {
		t.Fatalf("first bind: %v", err)
	}
	_, err = svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "nconflict", EditionID: otherEdition, Language: "ja", Title: "t",
	})
	expectCode("source conflict", err, ErrConflict)

	if _, err := svc.BindLibrarySource(ctx, BindSourceRequest{
		Provider: "narou", SourceID: "norder", EditionID: editionID, Language: "ja", Title: "t",
	}); err != nil {
		t.Fatalf("bind order: %v", err)
	}
	hash1 := library.SHA256([]byte("one\n"))
	hash3 := library.SHA256([]byte("three\n"))
	digest, err := library.InventoryDigest([]library.Chapter{
		{Number: 1, Filename: library.CanonicalFileName(1), SourceSHA256: hash1},
		{Number: 3, Filename: library.CanonicalFileName(3), SourceSHA256: hash3},
	})
	if err != nil {
		t.Fatalf("digest: %v", err)
	}
	res, err := svc.PublishLibraryRevision(ctx, PublishRevisionRequest{
		Provider: "narou", SourceID: "norder", Language: "ja", Title: "t",
		InventorySHA256: digest,
		Chapters: []PublishChapter{
			{Number: 3, Text: "three\n"},
			{Number: 1, Text: "one\n"},
		},
	})
	if err != nil {
		t.Fatalf("out-of-order publish: %v", err)
	}
	if res.InventorySHA256 != digest {
		t.Fatalf("inventory = %q, want %q", res.InventorySHA256, digest)
	}
}
