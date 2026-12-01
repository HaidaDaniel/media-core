package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadRejectsSymlinkedBlob(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nsym", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nsym", Language: "ja", Title: "t",
		Chapters: []InputChapter{chapter(1, "source\n")},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	digest := SHA256([]byte("source\n"))
	blob, err := resolveMustRoot(t, root).blobPath(digest)
	if err != nil {
		t.Fatalf("blob path: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("source\n"), 0o600); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	if err := os.Remove(blob); err != nil {
		t.Fatalf("remove blob: %v", err)
	}
	if err := os.Symlink(outside, blob); err != nil {
		t.Fatalf("symlink blob: %v", err)
	}
	if _, _, err := st.ReadChapter(ctx, "narou", "nsym", pub.RevisionID, 1); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("read through symlink error = %v, want ErrUnsafePath", err)
	}
}

func TestFinalizeRejectsSymlinkedVersionDir(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nsymt", "e1", "ja", "t"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nsymt", Language: "ja", Title: "t",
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
	if _, err := st.PutTranslationChapter(ctx, version.ID, 1, []byte("translated\n"), SHA256([]byte("source\n"))); err != nil {
		t.Fatalf("put chapter: %v", err)
	}
	dir, err := st.layout.translationDir("e1", version.ID)
	if err != nil {
		t.Fatalf("translation dir: %v", err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("remove version dir: %v", err)
	}
	if err := os.Symlink(t.TempDir(), dir); err != nil {
		t.Fatalf("symlink version dir: %v", err)
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", version.ID); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("finalize through symlink error = %v, want ErrUnsafePath", err)
	}
	still, err := st.translationVersionByID(ctx, version.ID)
	if err != nil {
		t.Fatalf("read version: %v", err)
	}
	if still.Status != "draft" {
		t.Fatalf("status after filesystem failure = %q, want draft", still.Status)
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", version.ID); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("second finalize error = %v, want ErrUnsafePath", err)
	}
	_ = root
}
