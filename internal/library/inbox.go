// Package library gains explicit manual inbox import. The caller supplies
// only a name; the service resolves it inside the library root's inbox and
// never accepts a path, and never scans the directory implicitly.
package library

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

const (
	maxInboxChapters = 10000
	maxInboxBytes    = 64 << 20
	maxReasonBytes   = 4096
)

// InboxImportRequest names one entry in the library root's inbox. A
// directory entry imports in canonical NNNN.txt mode; a single .txt, .epub
// or .pdf file imports in single-file mode. OverrideDuplicates publishes a
// single-file import whose extracted title collides with the library or
// another staged entry instead of quarantining it.
type InboxImportRequest struct {
	Name               string
	Provider           string
	SourceID           string
	Language           string
	Title              string
	DryRun             bool
	OverrideDuplicates bool
	// The browser always requires the preview's target. CLI callers
	// use ImportInbox directly and retain the original dry-run contract.
	PreviewID    string
	EditionID    string
	BaseRevision string
}

// InboxImportResult reports a validated manual import.
type InboxImportResult struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Chapters   int    `json:"chapters"`
	RevisionID string `json:"revision_id,omitempty"`
	Quarantine string `json:"quarantine,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// ImportInbox reads one named entry from inbox/, validates canonical
// NNNN.txt chapters, and publishes it as an immutable source revision by
// reusing PublishRevision. Invalid input moves the entry to quarantine with
// a bounded reason file and leaves the database untouched. A single .txt,
// .epub or .pdf file entry imports through the single-file path in
// import_external.go; directory entries keep the canonical behavior
// unchanged.
func (s *Store) ImportInbox(ctx context.Context, req InboxImportRequest) (InboxImportResult, error) {
	ctx = domain.AsImport(ctx)
	result := InboxImportResult{Name: req.Name, Status: "imported"}
	if !validSourceID(req.Provider) || !validSourceID(req.SourceID) {
		return result, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, req.Provider, req.SourceID)
	}
	if req.Language == "" {
		return result, fmt.Errorf("%w: language is required", ErrInvalidInput)
	}
	entry, isDir, err := s.resolveInboxEntry(req.Name)
	if err != nil {
		return result, err
	}
	if !isDir {
		return s.importInboxSingleFile(ctx, req, entry, result)
	}
	if req.Title == "" {
		return result, fmt.Errorf("%w: language and title are required", ErrInvalidInput)
	}
	chapters, reason, err := s.readInboxEntry(entry)
	if err != nil {
		if q, qerr := s.quarantine(req.Name, entry, reason); qerr != nil {
			return result, fmt.Errorf("import failed and quarantine failed: %v; %w", qerr, err)
		} else {
			result.Status = "quarantined"
			result.Quarantine = q
			result.Reason = reason
			return result, err
		}
	}
	if req.DryRun {
		result.Status = "validated"
		result.Chapters = len(chapters)
		return result, nil
	}
	pub, err := s.PublishRevision(ctx, PublishRequest{
		Provider: req.Provider, SourceID: req.SourceID,
		Language: req.Language, Title: req.Title,
		Chapters:   chapters,
		Provenance: Provenance{Version: 1, Publisher: "manual-inbox", PublishedAt: time.Now().UTC().Format(time.RFC3339)},
	})
	if err != nil {
		return result, err
	}
	result.Chapters = len(chapters)
	result.RevisionID = pub.RevisionID
	if pub.Status == "unchanged" || pub.Status == "existing" {
		result.Status = pub.Status
	}
	return result, nil
}

func (s *Store) inboxEntry(name string) (string, error) {
	entry, isDir, err := s.resolveInboxEntry(name)
	if err != nil {
		return "", err
	}
	if !isDir {
		return "", fmt.Errorf("%w: inbox entry %q must be a directory", ErrInvalidInput, name)
	}
	return entry, nil
}

// resolveInboxEntry resolves one inbox entry name to its absolute path,
// rejecting traversal, symlinks and escapes exactly as before. It reports
// whether the entry is a directory so callers can dispatch canonical
// chapter-directory imports and single-file imports.
func (s *Store) resolveInboxEntry(name string) (string, bool, error) {
	if err := s.CheckStorage(); err != nil {
		return "", false, err
	}
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", false, fmt.Errorf("%w: inbox name %q must be a single entry name", ErrUnsafePath, name)
	}
	root, err := filepath.Abs(s.layout.root)
	if err != nil {
		return "", false, err
	}
	inbox := filepath.Join(root, "inbox")
	if info, err := os.Lstat(inbox); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", false, fmt.Errorf("%w: inbox must not be a symlink", ErrUnsafePath)
	}
	entry := filepath.Join(inbox, name)
	info, err := os.Lstat(entry)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, fmt.Errorf("%w: inbox entry %q does not exist", ErrInvalidInput, name)
		}
		return "", false, fmt.Errorf("inbox entry %q: %w", name, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", false, fmt.Errorf("%w: inbox entry %q must not be a symlink", ErrUnsafePath, name)
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return "", false, fmt.Errorf("%w: inbox entry %q must be a directory or a regular file", ErrInvalidInput, name)
	}
	abs, err := filepath.Abs(entry)
	if err != nil {
		return "", false, err
	}
	if filepath.Dir(abs) != inbox {
		return "", false, fmt.Errorf("%w: inbox entry %q escapes the inbox", ErrUnsafePath, name)
	}
	return entry, info.IsDir(), nil
}

func (s *Store) readInboxEntry(entry string) ([]InputChapter, string, error) {
	dir, err := os.Open(entry)
	if err != nil {
		return nil, "cannot open inbox entry", err
	}
	defer dir.Close()
	items, err := dir.ReadDir(maxInboxChapters + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, "cannot read inbox entry", err
	}
	if len(items) == 0 {
		return nil, "inbox entry is empty", fmt.Errorf("%w: inbox entry is empty", ErrInvalidInput)
	}
	if len(items) > maxInboxChapters {
		return nil, "inbox entry has too many files", fmt.Errorf("%w: too many files in inbox entry", ErrInvalidInput)
	}
	chapters := make([]InputChapter, 0, len(items))
	total := int64(0)
	for _, item := range items {
		name := item.Name()
		number, ok := parseCanonicalFileName(name)
		if !ok {
			return nil, fmt.Sprintf("unexpected file %q: expected canonical NNNN.txt", name),
				fmt.Errorf("%w: unexpected file %q", ErrInvalidInput, name)
		}
		path := filepath.Join(entry, name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, "cannot inspect inbox file", err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil, fmt.Sprintf("file %q must be a regular, non-symlinked file", name),
				fmt.Errorf("%w: file %q must be a regular file", ErrUnsafePath, name)
		}
		raw, err := readInboxBytes(path, info, maxInboxBytes-total)
		if err != nil {
			return nil, "cannot read bounded inbox file", err
		}
		total += int64(len(raw))
		if !utf8.Valid(raw) {
			return nil, fmt.Sprintf("file %q is not valid UTF-8", name), fmt.Errorf("%w: file %q is not UTF-8", ErrInvalidInput, name)
		}
		chapters = append(chapters, InputChapter{Number: number, Text: raw})
	}
	sort.Slice(chapters, func(i, j int) bool { return chapters[i].Number < chapters[j].Number })
	return chapters, "", nil
}

// Read through the inspected descriptor, limiting actual bytes even if
// an SMB transfer is in progress. Never reopen the file to parse a PDF.
func readInboxBytes(path string, info os.FileInfo, limit int64) ([]byte, error) {
	if !info.Mode().IsRegular() {
		return nil, ErrUnsafePath
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%w: inbox file exceeds the byte limit", ErrInvalidInput)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, ErrUnsafePath
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() || int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: inbox file changed during read", ErrInvalidInput)
	}
	return data, nil
}

func parseCanonicalFileName(name string) (int, bool) {
	if len(name) != 8 || !strings.HasSuffix(name, ".txt") {
		return 0, false
	}
	for _, r := range name[:4] {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	number, err := strconv.Atoi(name[:4])
	if err != nil || number < 1 {
		return 0, false
	}
	return number, true
}

func (s *Store) quarantine(name, entry, reason string) (string, error) {
	root, err := filepath.Abs(s.layout.root)
	if err != nil {
		return "", err
	}
	txn := time.Now().UTC().Format("20060102T150405.000000000Z")
	dest := filepath.Join(root, "quarantine", txn)
	entryInfo, err := os.Lstat(entry)
	if err != nil {
		return "", err
	}
	if entryInfo.IsDir() {
		if err := s.layout.secureMkdirAll(filepath.Dir(dest)); err != nil {
			return "", err
		}
		if err := s.CheckStorage(); err != nil {
			return "", err
		}
		if err := os.Rename(entry, dest); err != nil {
			return "", err
		}
	} else {
		// A single file lands in its own quarantine directory so the
		// reason file can sit beside it, exactly like a directory entry.
		if err := s.layout.secureMkdirAll(dest); err != nil {
			return "", err
		}
		if err := s.CheckStorage(); err != nil {
			return "", err
		}
		if err := os.Rename(entry, filepath.Join(dest, filepath.Base(entry))); err != nil {
			return "", err
		}
	}
	if len(reason) > maxReasonBytes {
		reason = reason[:maxReasonBytes]
	}
	info := fmt.Sprintf("entry=%s\nreason=%s\nquarantined_at=%s\n", name, reason, time.Now().UTC().Format(time.RFC3339))
	return filepath.Join(s.Root(), "quarantine", txn), s.writeFileAtomic(filepath.Join(dest, "reason.txt"), []byte(info))
}
