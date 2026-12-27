package library

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// InboxListing is a bounded view of the immediate children of inbox/.
// It contains no absolute paths, file contents, or user-selected directories.
type InboxListing struct {
	Entries   []InboxChoice `json:"entries"`
	Truncated bool          `json:"truncated"`
}

type InboxChoice struct {
	Label  string `json:"label"`
	Format string `json:"format"`
	Handle string `json:"handle"`
}

func selectableName(name string) bool {
	return len(name) > 0 && len(name) <= 255 && utf8.ValidString(name) &&
		!strings.HasPrefix(name, ".") && !strings.ContainsAny(name, "/\\") &&
		strings.TrimSpace(name) == name && strings.IndexFunc(name, func(r rune) bool {
		return !unicode.IsPrint(r)
	}) < 0
}

// ListInbox intentionally does not extract any file or traverse a directory.
// A handle indexes this bounded set and is never interpreted as a path.
// The separate publication digest covers the actual reviewed bytes.
func (s *Store) ListInbox(ctx context.Context) (InboxListing, error) {
	var result InboxListing
	info, err := os.Lstat(s.layout.inbox)
	if err != nil {
		return result, err
	}
	if !info.IsDir() {
		return result, ErrUnsafePath
	}
	dir, err := os.Open(s.layout.inbox)
	if err != nil {
		return result, err
	}
	defer dir.Close()
	actual, err := dir.Stat()
	if err != nil {
		return result, err
	}
	if !os.SameFile(info, actual) {
		return result, ErrUnsafePath
	}
	entries, err := dir.ReadDir(maxInboxStagedScan + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return result, err
	}
	if len(entries) > maxInboxStagedScan {
		result.Truncated = true
		entries = entries[:maxInboxStagedScan]
	}
	result.Entries = make([]InboxChoice, 0, len(entries))
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return InboxListing{}, err
		}
		name := entry.Name()
		if !selectableName(name) || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		stat, err := entry.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return InboxListing{}, err
		}
		format, supported := singleFileFormat(name)
		if stat.IsDir() {
			format = "chapters"
		} else if !stat.Mode().IsRegular() || !supported || stat.Size() > maxInboxFileBytes {
			continue
		}
		handle := SHA256([]byte(fmt.Sprintf("inbox-choice-v1\x00%s\x00%s\x00%d\x00%d", name, format, stat.Size(), stat.ModTime().UnixNano())))
		result.Entries = append(result.Entries, InboxChoice{Label: name, Format: format, Handle: handle})
	}
	slices.SortFunc(result.Entries, func(a, b InboxChoice) int { return strings.Compare(a.Label, b.Label) })
	return result, nil
}

func (s *Store) PickInboxEntry(ctx context.Context, handle string) (string, error) {
	if !validSHA(handle) {
		return "", fmt.Errorf("%w: invalid inbox selection", ErrInvalidInput)
	}
	listing, err := s.ListInbox(ctx)
	if err != nil {
		return "", err
	}
	for _, entry := range listing.Entries {
		if entry.Handle == handle {
			return entry.Label, nil
		}
	}
	return "", ErrRevisionConflict
}

// HideExcludedInboxLabels is a presentation step for handle-based responses
// only. Keep the number of matches. The stored preview digest still covers
// the original names and confirmation recomputes it from the full set.
func (p *InboxPreview) HideExcludedInboxLabels() {
	for i, d := range p.Duplicates {
		if d.Where == "staged" && !selectableName(d.Name) {
			p.Duplicates[i].Name = ""
			p.Duplicates[i].Title = p.Title
		}
	}
}
