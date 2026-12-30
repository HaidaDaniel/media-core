package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/library"
)

const MaxBookChapters = library.MaxExportChapters
const MaxBookBytes = 8 << 20

// Range positions refer to the confirmed reading order, not chapter aliases.
// No keys means the complete range. Explicit keys must belong to the range.
type BookSelection struct {
	Provider  string   `json:"provider"`
	SourceID  string   `json:"source_id"`
	Revision  string   `json:"revision"`
	Format    string   `json:"format"`
	Language  string   `json:"language,omitempty"`
	VersionID string   `json:"version_id,omitempty"`
	First     int      `json:"first,omitempty"`
	Last      int      `json:"last,omitempty"`
	Keys      []string `json:"keys,omitempty"`
}

type BookPlan struct {
	Modified   string                `json:"modified"`
	Title      string                `json:"title"`
	Language   string                `json:"language"`
	Generation int                   `json:"generation"`
	Total      int                   `json:"total"`
	Chapters   []library.ExportEntry `json:"chapters"`
	Omitted    []library.ExportEntry `json:"omitted"`
	MaxBytes   int                   `json:"max_bytes"`
	Expires    int64                 `json:"expires"`
	Token      string                `json:"token,omitempty"`
}

type BookExportRequest struct {
	Selection       BookSelection `json:"selection"`
	Token           string        `json:"token"`
	AuthorizeExport bool          `json:"authorize_export"`
	AcceptOmissions bool          `json:"accept_omissions,omitempty"`
}

type BookFile struct {
	Data       []byte
	MIME, Name string
}

func (s *Service) bookPlan(ctx context.Context, edition string, in BookSelection) (BookPlan, library.ExportIndex, error) {
	var index library.ExportIndex
	p := BookPlan{MaxBytes: MaxBookBytes, Chapters: []library.ExportEntry{}, Omitted: []library.ExportEntry{}}
	invalid := func() (BookPlan, library.ExportIndex, error) {
		return BookPlan{}, library.ExportIndex{}, NewAppError(ErrInvalidArgument, "select a verified TXT or EPUB range of 1 to 128 chapters")
	}
	if edition == "" || in.Format != "epub" && in.Format != "txt" || len(in.Keys) > MaxBookChapters || in.First < 0 || in.Last < 0 || in.Keys != nil && len(in.Keys) == 0 {
		return invalid()
	}
	st, err := s.libraryReadStore()
	if err != nil {
		return p, index, err
	}
	index, err = st.ExportIndex(ctx, edition, in.Provider, in.SourceID, in.Revision, in.VersionID, in.Language, in.First, in.Last)
	if err != nil {
		return p, index, mapLibraryError(err)
	}
	p.Modified = index.Modified
	p.Title, p.Language, p.Generation, p.Total = index.Title, index.Language, index.Generation, index.Total
	keys := make(map[string]bool, len(in.Keys))
	for _, k := range in.Keys {
		if k == "" || keys[k] {
			return invalid()
		}
		keys[k] = true
	}
	for _, e := range index.Entries {
		if len(in.Keys) != 0 && !keys[e.Key] {
			continue
		}
		delete(keys, e.Key)
		if len(e.Title) > 1024 {
			e.Title = string([]rune(e.Title)[:256]) + "…"
		}
		if e.Missing {
			p.Omitted = append(p.Omitted, e)
		} else {
			p.Chapters = append(p.Chapters, e)
		}
	}
	if len(keys) != 0 {
		return invalid()
	}
	return p, index, nil
}

func (s *Service) bookToken(caller, edition string, selection BookSelection, expires int64, digest string) string {
	mac := hmac.New(sha256.New, []byte(s.bookKey))
	_ = json.NewEncoder(mac).Encode([]any{"book-export-v1", caller, edition, selection, expires, digest})
	return strconv.FormatInt(expires, 10) + "." + digest + "." + hex.EncodeToString(mac.Sum(nil))
}

// The transport supplies the authenticated caller binding. A preview grants
// no content access by itself. The owner must authorize this export separately.
func (s *Service) PreviewBookExport(ctx context.Context, caller, edition string, in BookSelection) (BookPlan, error) {
	if caller == "" || s.bookKey == "" {
		return BookPlan{}, NewAppError(ErrForbidden, "export session required")
	}
	p, _, err := s.bookPlan(ctx, edition, in)
	if err != nil {
		return BookPlan{}, err
	}
	digest := payloadHash(p)
	p.Expires = s.now().Add(5 * time.Minute).Unix()
	if len(p.Chapters) > 0 {
		p.Token = s.bookToken(caller, edition, in, p.Expires, digest)
	}
	return p, nil
}

// ValidateBookExport rechecks permission and the live revision, order and
// publication pins before a transport continues an already rendered file.
func (s *Service) ValidateBookExport(ctx context.Context, caller, edition string, req BookExportRequest) error {
	_, err := s.exportBook(ctx, caller, edition, req, true)
	return err
}

func (s *Service) ExportBook(ctx context.Context, caller, edition string, req BookExportRequest) (BookFile, error) {
	return s.exportBook(ctx, caller, edition, req, false)
}

func (s *Service) exportBook(ctx context.Context, caller, edition string, req BookExportRequest, validateOnly bool) (BookFile, error) {
	denied := NewAppError(ErrForbidden, "confirm export rights against a fresh preview")
	stale := NewAppError(ErrRevisionConflict, "book selection changed, preview again")
	fields := strings.SplitN(req.Token, ".", 3)
	if caller == "" || s.bookKey == "" || !req.AuthorizeExport || len(fields) != 3 || len(req.Token) > 200 {
		return BookFile{}, denied
	}
	expires, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || s.now().Unix() >= expires || !hmac.Equal([]byte(req.Token), []byte(s.bookToken(caller, edition, req.Selection, expires, fields[1]))) {
		return BookFile{}, denied
	}
	p, index, err := s.bookPlan(ctx, edition, req.Selection)
	if err != nil {
		return BookFile{}, err
	}
	if payloadHash(p) != fields[1] || len(p.Chapters) == 0 {
		return BookFile{}, stale
	}
	if len(p.Omitted) != 0 && !req.AcceptOmissions {
		return BookFile{}, NewAppError(ErrNotReady, "review and confirm missing chapters")
	}
	if validateOnly {
		if s.now().Unix() >= expires {
			return BookFile{}, denied
		}
		return BookFile{}, ctx.Err()
	}
	text := make([]string, 0, len(p.Chapters))
	size := 0
	for _, chapter := range p.Chapters {
		data, err := index.Read(ctx, chapter.Key)
		if err != nil {
			return BookFile{}, NewAppError(ErrStorageError, fmt.Sprintf("chapter %d unavailable or damaged, restore the matching library", chapter.Number))
		}
		size += len(data)
		if size > MaxBookBytes {
			return BookFile{}, bookSizeError()
		}
		text = append(text, string(data))
	}
	file, err := renderBook(ctx, p, text, req.Selection.Format, fields[1])
	if err != nil {
		return BookFile{}, err
	}
	// Re-read the manifest and generation after all I/O, before publishing
	// any bytes. No temporary files or durable partial exports exist.
	fresh, _, err := s.bookPlan(ctx, edition, req.Selection)
	if err != nil {
		return BookFile{}, err
	}
	if payloadHash(fresh) != fields[1] {
		return BookFile{}, stale
	}
	if s.now().Unix() >= expires {
		return BookFile{}, denied
	}
	if err = ctx.Err(); err != nil {
		return BookFile{}, err
	}
	return file, nil
}
