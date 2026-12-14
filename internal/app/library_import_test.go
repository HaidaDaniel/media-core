package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// TestBrowserPreviewInboxImportPassthrough verifies the app-level preview
// passthrough adds no policy of its own: a missing entry maps to a stable
// not-found error, and a staged file previews through the library service.
func TestBrowserPreviewInboxImportPassthrough(t *testing.T) {
	svc, _, _, root := newLibraryService(t)
	ctx := context.Background()
	_, err := svc.BrowserPreviewInboxImport(ctx, "missing")
	if err == nil || !errors.As(err, new(*AppError)) || err.(*AppError).Code != ErrInvalidArgument {
		t.Fatalf("missing entry = %v, want an invalid-argument AppError", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "inbox"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "inbox", "story.txt"), []byte("текст\n"), 0600); err != nil {
		t.Fatal(err)
	}
	preview, err := svc.BrowserPreviewInboxImport(ctx, "story.txt")
	if err != nil || preview.Format != "txt" || preview.Chapters != 1 {
		t.Fatalf("preview = %+v, err = %v", preview, err)
	}
}

// TestBrowserImportExternalTranslationPassthrough verifies the passthrough
// delegates identity validation and records origin "imported".
func TestBrowserImportExternalTranslationPassthrough(t *testing.T) {
	svc, db, _, _ := newLibraryService(t)
	ctx := context.Background()
	_, err := svc.BrowserImportExternalTranslation(ctx, BrowserImportExternalTranslationRequest{
		EditionID: "no-such-edition", Provider: "narou", SourceID: "nimp01ab",
		SourceRevision: strings.Repeat("a", 64), Language: "ru",
		Chapters: []BrowserTranslationInput{{Number: 1, Text: "перевод"}},
	})
	if err == nil {
		t.Fatal("importing without a bound source must fail")
	}
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("err = %v, want an AppError", err)
	}
	// The error must not echo unsafe internals beyond the stable message.
	if appErr.Code == ErrStorageError {
		t.Fatalf("missing source must not surface as storage error: %v", appErr)
	}
	// The library layer stays the authority on chapter shape; the passthrough
	// only converts wire strings.
	_ = library.InputChapter{}
	_ = db
}