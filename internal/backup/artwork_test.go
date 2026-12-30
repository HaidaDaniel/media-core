package backup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"

	"github.com/HaidaDaniel/media-core/internal/artwork"
)

func TestBackupIncludesAndRestoresSelectedCoverBytes(t *testing.T) {
	ctx := context.Background()
	stateDir, db := initState(t)
	now := "2026-11-24T00:00:00Z"
	mustExec(t, db, `INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w1', 0, ?, ?)`, now, now)
	data := []byte("selected cover bytes")
	ref := artwork.Ref("kitsu", "https://kitsu.io/manga/1")
	cacheDir := filepath.Join(stateDir, artwork.CacheDirName)
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, ref), data, 0o600); err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, `INSERT INTO work_artwork
		(id, work_id, provider, external_id, title, source_url, attribution_url, kind, local_ref, mime_type, byte_size, provenance, created_at, updated_at)
		VALUES ('a1', 'w1', 'kitsu', '1', 'Cover', 'https://kitsu.io/manga/1', 'https://kitsu.io/', 'manga', ?, 'image/jpeg', ?, 'artwork-search:kitsu', ?, ?)`,
		ref, len(data), now, now)

	dest := t.TempDir()
	result, err := Create(ctx, Options{StateDir: stateDir, DestDir: dest, Name: "with-art"})
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if result.Manifest.Artwork == nil || len(result.Manifest.Artwork.Files) != 1 {
		t.Fatalf("manifest artwork = %+v", result.Manifest.Artwork)
	}
	entry := result.Manifest.Artwork.Files[0]
	if entry.Name != ref || entry.Size != int64(len(data)) || entry.SHA256 == "" {
		t.Fatalf("manifest artwork entry = %+v", entry)
	}
	if _, err := os.Stat(filepath.Join(result.Path, ArtworkDirName, ref)); err != nil {
		t.Fatalf("archived cover: %v", err)
	}

	restored := t.TempDir()
	res, err := Restore(ctx, RestoreOptions{Archive: result.Path, StateDir: restored})
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if res.ArtworkFiles != 1 {
		t.Fatalf("restored artwork files = %d, want 1", res.ArtworkFiles)
	}
	got, err := os.ReadFile(filepath.Join(restored, artwork.CacheDirName, ref))
	if err != nil {
		t.Fatalf("restored cover bytes: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("restored cover bytes differ")
	}
	cache, err := artwork.NewCache(restored, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	if removed, _, err := cache.Clear(); err != nil || removed != 1 {
		t.Fatalf("cache clear after restore = %d, %v", removed, err)
	}

	// Tampering with an archived cover must fail before the database publish.
	if err := os.WriteFile(filepath.Join(result.Path, ArtworkDirName, ref), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if _, err := Restore(ctx, RestoreOptions{Archive: result.Path, StateDir: other}); !errors.Is(err, ErrArchiveInvalid) {
		t.Fatalf("tampered restore err = %v, want ErrArchiveInvalid", err)
	}
	if _, err := os.Stat(filepath.Join(other, "media-core.db")); !os.IsNotExist(err) {
		t.Fatalf("tampered restore published a database: %v", err)
	}
}

func TestUndoCoverAfterRestore(t *testing.T) {
	ctx := t.Context()
	dir, _ := initState(t)
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	w, err := db.CreateWork(ctx, now, []store.TitleInput{{Text: "Test", Kind: domain.TitleOriginal, Provenance: "manual"}})
	if err != nil {
		t.Fatal(err)
	}
	cache, err := artwork.NewCache(dir, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	var img bytes.Buffer
	if err = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	var current store.ArtworkRecord
	for _, title := range []string{"A", "B"} {
		source := "https://example.org/" + title
		ref := artwork.Ref("fixture", fmt.Sprintf("%s#%x", source, sha256.Sum256(img.Bytes())))
		if _, err = cache.Put(ref, img.Bytes(), "image/png", nil); err != nil {
			t.Fatal(err)
		}
		current, err = db.SaveArtwork(ctx, store.ArtworkInput{WorkID: w.ID, Provider: "fixture", ExternalID: title, Title: title, SourceURL: source, AttributionURL: "https://example.org/", Kind: "book", LocalRef: ref, MIMEType: "image/png", ByteSize: int64(img.Len()), Provenance: "manual"}, now, true)
		if err != nil {
			t.Fatal(err)
		}
	}
	seq, _, err := db.TimelineBoundary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	before, err := db.PreviewUndo(store.WithUndoArtwork(ctx, cache), seq)
	if err != nil || before.Current.ID != current.ID || before.Restore.ID == "" {
		t.Fatal(before, err)
	}
	archive, err := Create(ctx, Options{StateDir: dir, DestDir: t.TempDir(), Name: "undo"})
	if err != nil {
		t.Fatal(err)
	}
	restored := t.TempDir()
	r, err := Restore(ctx, RestoreOptions{Archive: archive.Path, StateDir: restored})
	if err != nil || r.ArtworkFiles != 1 {
		t.Fatal(err, r)
	}
	fresh, err := store.Open(restored)
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	cache, err = artwork.NewCache(restored, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatal(err)
	}
	ctx = store.WithUndoArtwork(ctx, cache)
	_, err = fresh.PreviewUndo(ctx, seq)
	var unavailable store.PriorImageUnavailable
	if !errors.As(err, &unavailable) || unavailable.PickerPath != "/works/"+w.ID {
		t.Fatal(err)
	}
	if _, err = fresh.ApplyUndo(ctx, now, before.Target, store.JournalInput{Operation: "undo_change", RequestID: "retry", Actor: "local", RequestHash: "h"}); !errors.As(err, &unavailable) {
		t.Fatal(err)
	}
	if _, err = fresh.ArtworkByID(ctx, current.ID); err != nil {
		t.Fatal(err)
	}
	t.Log("A available before capture, one restored image B, prior_image_unavailable after restore, B still active")
}
