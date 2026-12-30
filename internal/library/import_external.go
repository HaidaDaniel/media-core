// Single-file manual import and imported external translations. The inbox
// gains a single-file mode (.txt, .epub, .pdf) alongside the untouched
// canonical NNNN.txt directory mode: preview, duplicate detection,
// confirmation, quarantine and immutable publication. Imported external
// translations bind only to an operator-confirmed existing source revision
// and carry origin "imported", never fabricating per-chapter source
// alignment.
package library

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/ledongthuc/pdf"
)

const (
	// maxInboxFileBytes bounds one staged single file. PDFs may be larger
	// than the canonical chapter-text limit, but the bound stays explicit.
	maxInboxFileBytes = 256 << 20
	// maxEPUBUncompressedBytes bounds the total decompressed EPUB payload
	// so a zip bomb cannot exhaust memory before publication.
	maxEPUBUncompressedBytes = 256 << 20
	// maxInboxStagedScan bounds how many other inbox entries the duplicate
	// scan inspects, keeping preview bounded.
	maxInboxStagedScan = 64
)

// InboxDuplicate is one candidate whose normalized title matches an
// imported work's extracted title: either an existing library work or
// another staged inbox entry. The operator must acknowledge or override
// duplicates before publication.
type InboxDuplicate struct {
	// Where is "library" for an existing work or "staged" for another
	// inbox entry.
	Where  string `json:"where"`
	WorkID string `json:"work_id,omitempty"`
	Name   string `json:"name,omitempty"`
	Title  string `json:"title"`
}

// InboxPreview is the read-only inspection of one inbox entry. It never
// publishes, quarantines or writes; confirmation is a separate import call.
type InboxPreview struct {
	Name       string           `json:"name"`
	Format     string           `json:"format"`
	Chapters   int              `json:"chapters"`
	Title      string           `json:"title,omitempty"`
	Creator    string           `json:"creator,omitempty"`
	Language   string           `json:"language,omitempty"`
	Duplicates []InboxDuplicate `json:"duplicates,omitempty"`
	Warnings   []string         `json:"warnings,omitempty"`
}

// singleFileFormat maps an inbox file extension to its import format.
func singleFileFormat(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt":
		return "txt", true
	case ".epub":
		return "epub", true
	case ".pdf":
		return "pdf", true
	}
	return "", false
}

// extractedWork is one single file's extracted import content.
type extractedWork struct {
	FileSHA256 string
	Format     string
	Title      string
	Creator    string
	Language   string
	Chapters   []InputChapter
}

// extractInboxFile extracts one staged single file into import chapters.
// Extraction failures return a bounded human reason for quarantine.
func extractInboxFile(p string) (extractedWork, string, error) {
	format, ok := singleFileFormat(p)
	if !ok {
		return extractedWork{}, fmt.Sprintf("unsupported file extension %q: expected .txt, .epub or .pdf", filepath.Ext(p)),
			fmt.Errorf("%w: unsupported inbox file %q", ErrInvalidInput, filepath.Ext(p))
	}
	info, err := os.Lstat(p)
	if err != nil {
		return extractedWork{}, "cannot inspect inbox file", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return extractedWork{}, fmt.Sprintf("file %q must be a regular, non-symlinked file", filepath.Base(p)),
			fmt.Errorf("%w: inbox file is not regular", ErrUnsafePath)
	}
	if info.Size() > maxInboxFileBytes {
		return extractedWork{}, "inbox file exceeds the byte limit", fmt.Errorf("%w: inbox file is too large", ErrInvalidInput)
	}
	raw, err := readInboxBytes(p, info, maxInboxFileBytes)
	if err != nil {
		return extractedWork{}, "cannot read inbox file", err
	}
	work, reason, err := extractInboxBytes(format, raw)
	if err == nil {
		work.FileSHA256 = SHA256(raw)
	}
	return work, reason, err
}

func extractInboxBytes(format string, raw []byte) (extractedWork, string, error) {
	switch format {
	case "txt":
		if !utf8.Valid(raw) {
			return extractedWork{}, "file is not valid UTF-8", fmt.Errorf("%w: inbox file is not UTF-8", ErrInvalidInput)
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			return extractedWork{}, "file is empty", fmt.Errorf("%w: inbox file is empty", ErrInvalidInput)
		}
		// Plain text carries no metadata; its first line is the title
		// candidate used for preview and duplicate detection only.
		title := inboxTextTitle(raw)
		return extractedWork{Format: "txt", Title: title, Chapters: []InputChapter{{Number: 1, Text: raw}}}, "", nil
	case "epub":
		content, reason, err := extractEPUB(raw)
		if err != nil {
			return extractedWork{}, reason, err
		}
		return extractedWork{
			Format: "epub", Title: content.Title, Creator: content.Creator,
			Language: content.Language, Chapters: content.Chapters,
		}, "", nil
	case "pdf":
		text, err := extractPDFText(raw)
		if err != nil {
			return extractedWork{}, "PDF text extraction failed (encrypted or corrupt?)", err
		}
		if len(bytes.TrimSpace([]byte(text))) == 0 {
			return extractedWork{}, "PDF carries no extractable text", fmt.Errorf("%w: PDF has no extractable text", ErrInvalidInput)
		}
		return extractedWork{Format: "pdf", Chapters: []InputChapter{{Number: 1, Text: []byte(text)}}}, "", nil
	}
	return extractedWork{}, "unreachable format", fmt.Errorf("%w: unreachable format", ErrInvalidInput)
}

// Truncate only at a UTF-8 boundary. Otherwise encoding the preview as
// JSON could change a multibyte title before the user returned it.
func inboxTextTitle(raw []byte) string {
	for line := range bytes.Lines(raw) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		if len(line) > 200 {
			end := 200
			for end > 0 && !utf8.RuneStart(line[end]) {
				end--
			}
			line = line[:end]
		}
		return string(line)
	}
	return ""
}

// PreviewInboxImport inspects one inbox entry without publishing or
// quarantining anything. Directory entries preview in canonical mode;
// single files preview their extracted metadata and duplicate candidates.
func (s *Store) PreviewInboxImport(ctx context.Context, name string) (InboxPreview, error) {
	work, err := s.inspectInbox(name)
	if err != nil {
		return InboxPreview{}, err
	}
	return s.inboxPreview(ctx, name, work)
}

// Inspection and extraction produce one in-memory snapshot. Both CLI
// inspection and bound session confirmation use this same interpretation.
func (s *Store) inspectInbox(name string) (extractedWork, error) {
	entry, dir, err := s.resolveInboxEntry(name)
	if err != nil {
		return extractedWork{}, err
	}
	if dir {
		chapters, _, err := s.readInboxEntry(entry)
		if err != nil {
			return extractedWork{}, fmt.Errorf("inbox entry %q: %w", name, err)
		}
		return extractedWork{Format: "chapters", Chapters: chapters}, nil
	}
	work, reason, err := extractInboxFile(entry)
	if err != nil {
		return extractedWork{}, fmt.Errorf("inbox entry %q: %s: %w", name, reason, err)
	}
	return work, nil
}

func (s *Store) inboxPreview(ctx context.Context, name string, work extractedWork) (InboxPreview, error) {
	preview := InboxPreview{Name: name, Format: work.Format, Chapters: len(work.Chapters), Title: work.Title, Creator: work.Creator, Language: work.Language}
	if work.Format != "chapters" {
		duplicates, err := s.duplicateCandidates(ctx, name, work.Title)
		if err != nil {
			return InboxPreview{}, err
		}
		preview.Duplicates = duplicates
	}
	return preview, nil
}

// duplicateCandidates lists existing library works and other staged inbox
// entries whose normalized title matches the given title, bounding both
// scans so the preview stays bounded.
func (s *Store) duplicateCandidates(ctx context.Context, excludeName, title string) ([]InboxDuplicate, error) {
	key := domain.SearchKey(title)
	out := []InboxDuplicate{}
	if key == "" {
		return out, nil
	}
	out, err := libraryDuplicates(ctx, s.db, key)
	if err != nil {
		return nil, err
	}
	staged, err := s.stagedDuplicateCandidates(excludeName, key)
	if err != nil {
		return nil, err
	}
	return append(out, staged...), nil
}

func libraryDuplicates(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, key string) ([]InboxDuplicate, error) {
	out := []InboxDuplicate{}
	rows, err := q.QueryContext(ctx, `SELECT w.id, t.text
		FROM work_titles t JOIN works w ON w.id = t.work_id
		WHERE t.search_key = ? AND t.retired_at IS NULL
		ORDER BY t.text, t.id LIMIT 10`, key)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d InboxDuplicate
		if err := rows.Scan(&d.WorkID, &d.Title); err != nil {
			rows.Close()
			return nil, err
		}
		d.Where = "library"
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	return out, nil
}

// stagedDuplicateCandidates extracts titles from other inbox entries and
// reports the ones whose normalized title matches. Title-only extraction
// keeps the scan cheap: plain text uses its first line, EPUB its metadata,
// and PDFs and directories are skipped.
func (s *Store) stagedDuplicateCandidates(excludeName, key string) ([]InboxDuplicate, error) {
	root, err := filepath.Abs(s.layout.root)
	if err != nil {
		return nil, err
	}
	inbox := filepath.Join(root, "inbox")
	dir, err := os.Open(inbox)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer dir.Close()
	// Stop enumerating after the scan budget plus the selected entry.
	entries, err := dir.ReadDir(maxInboxStagedScan + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	out := []InboxDuplicate{}
	scanned := 0
	for _, e := range entries {
		if e.Name() == excludeName || scanned >= maxInboxStagedScan {
			continue
		}
		scanned++
		title, ok := stagedEntryTitle(filepath.Join(inbox, e.Name()), e.IsDir())
		if !ok || domain.SearchKey(title) != key {
			continue
		}
		out = append(out, InboxDuplicate{Where: "staged", Name: e.Name(), Title: title})
	}
	return out, nil
}

// stagedEntryTitle extracts a cheap title guess from one inbox entry.
func stagedEntryTitle(p string, isDir bool) (string, bool) {
	if isDir {
		return "", false
	}
	format, ok := singleFileFormat(p)
	if !ok {
		return "", false
	}
	if format == "pdf" {
		return "", false
	}
	info, err := os.Lstat(p)
	if err != nil {
		return "", false
	}
	raw, err := readInboxBytes(p, info, maxInboxFileBytes)
	if err != nil {
		return "", false
	}
	switch format {
	case "txt":
		title := inboxTextTitle(raw)
		return title, title != ""
	case "epub":
		content, _, err := extractEPUB(raw)
		if err != nil {
			return "", false
		}
		return content.Title, content.Title != ""
	}
	return "", false
}

// ImportExternalTranslationRequest binds one imported external translation
// to an operator-confirmed existing source revision.
type ImportExternalTranslationRequest struct {
	Staged          *InboxImportRequest
	ParentVersionID string
	EditionID       string
	Provider        string
	SourceID        string
	SourceRevision  string
	Language        string
	Chapters        []InputChapter
}

// ImportExternalTranslation creates one imported translation version bound
// to a confirmed existing source revision, with origin "imported". It never
// fabricates per-chapter source alignment: stored chapters record an empty
// source hash, and the version binds only through the (source_id,
// source_revision) foreign key migrations 0015/0017 establish. A repeated
// identical import returns the existing version instead of duplicating it.
func (s *Store) ImportExternalTranslation(ctx context.Context, req ImportExternalTranslationRequest) (TranslationVersion, error) {
	ctx = domain.AsImport(ctx)
	if req.EditionID == "" || req.Language == "" {
		return TranslationVersion{}, fmt.Errorf("%w: edition id and language are required", ErrTranslationConflict)
	}
	if !validSourceID(req.Provider) || !validSourceID(req.SourceID) {
		return TranslationVersion{}, fmt.Errorf("%w: unsafe source identity %q/%q", ErrUnsafePath, req.Provider, req.SourceID)
	}
	if !validSHA(req.SourceRevision) {
		return TranslationVersion{}, fmt.Errorf("%w: invalid source revision %q", ErrUnsafePath, req.SourceRevision)
	}
	// Consume only the exact bytes inspected for the selected translation.
	// A staged choice is bound to the current source at preview and commit.
	var reviewed inboxSnapshot
	if staged := req.Staged; staged != nil {
		if len(req.Chapters) != 0 || staged.Destination == nil || staged.EditionID != req.EditionID || staged.Provider != req.Provider || staged.SourceID != req.SourceID || staged.BaseRevision != req.SourceRevision {
			return TranslationVersion{}, ErrTranslationConflict
		}
		snapshot, err := s.boundInbox(ctx, staged.Name, req.Provider, req.SourceID, nil)
		if err != nil {
			return TranslationVersion{}, err
		}
		if snapshot.view.PreviewID != staged.PreviewID || snapshot.view.BaseRevision != req.SourceRevision || snapshot.view.EditionID != req.EditionID {
			return TranslationVersion{}, ErrRevisionConflict
		}
		if staged.OverrideDuplicates != (len(snapshot.view.Duplicates) > 0) {
			return TranslationVersion{}, ErrTranslationConflict
		}
		reviewed = snapshot
		req.Chapters = reviewed.chapters
	}
	if len(req.Chapters) == 0 {
		return TranslationVersion{}, fmt.Errorf("%w: at least one translated chapter is required", ErrTranslationConflict)
	}
	for i, c := range req.Chapters {
		if len(c.Text) == 0 {
			return TranslationVersion{}, fmt.Errorf("%w: chapter %d text is empty", ErrTranslationConflict, i+1)
		}
	}
	src, err := s.Source(ctx, req.Provider, req.SourceID)
	if err != nil {
		return TranslationVersion{}, err
	}
	if src.EditionID != req.EditionID {
		return TranslationVersion{}, fmt.Errorf("%w: source is bound to a different edition", ErrTranslationConflict)
	}
	if _, found, err := s.revisionExists(ctx, src.SourceID, req.SourceRevision); err != nil {
		return TranslationVersion{}, err
	} else if !found {
		return TranslationVersion{}, ErrRevisionNotFound
	}
	// Use canonical numbered content, independent of the submitted order.
	digest, chapters, err := importDigest(req.Chapters)
	if err != nil {
		return TranslationVersion{}, err
	}
	for i := range req.Chapters {
		if err := s.putBlob(req.Chapters[i].Text); err != nil {
			return TranslationVersion{}, err
		}
	}
	id, err := domain.NewUUID()
	if err != nil {
		return TranslationVersion{}, err
	}
	now := nowUTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TranslationVersion{}, err
	}
	defer tx.Rollback()
	if staged := req.Staged; staged != nil {
		if err := staged.Destination.check(ctx, tx, req.EditionID); err != nil {
			return TranslationVersion{}, err
		}
		if err := reviewed.checkSource(ctx, tx, req.SourceRevision); err != nil {
			return TranslationVersion{}, err
		}
	}
	if req.ParentVersionID != "" {
		parent, err := loadTranslationVersion(ctx, tx, req.ParentVersionID)
		if err != nil {
			return TranslationVersion{}, err
		}
		if parent.SourceID != src.SourceID || parent.SourceRevision != req.SourceRevision || parent.EditionID != req.EditionID || parent.Language != req.Language {
			return TranslationVersion{}, ErrTranslationConflict
		}
		var current string
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(current_revision,'') FROM content_sources WHERE id=?", src.SourceID).Scan(&current); err != nil {
			return TranslationVersion{}, err
		}
		if current != req.SourceRevision {
			return TranslationVersion{}, ErrRevisionConflict
		}
	}
	// The same write lock covers matching and creating the version.
	var existing string
	var identity sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT id,import_identity FROM translation_versions WHERE
 edition_id=? AND language=? AND source_id=? AND source_revision=? AND origin='imported'
 AND COALESCE(parent_version_id,'')=? AND (import_identity=? OR import_identity IS NULL)
 ORDER BY import_identity IS NULL LIMIT 1`, req.EditionID, req.Language, src.SourceID, req.SourceRevision, req.ParentVersionID, digest).Scan(&existing, &identity)
	if err == nil {
		match, err := sameImportedChapters(ctx, tx, existing, chapters)
		if err != nil {
			return TranslationVersion{}, err
		}
		if match {
			return loadTranslationVersion(ctx, tx, existing)
		}
		if identity.Valid {
			return TranslationVersion{}, ErrTranslationConflict
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return TranslationVersion{}, err
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO translation_versions
  (id, edition_id, language, source_id, source_revision, translator_run_id, origin, status, created_at, updated_at,import_identity,parent_version_id)
  VALUES (?, ?, ?, ?, ?, NULL, 'imported', 'draft', ?, ?,?,NULLIF(?,''))`,
		id, req.EditionID, req.Language, src.SourceID, req.SourceRevision, now, now, digest, req.ParentVersionID); err != nil {
		return TranslationVersion{}, fmt.Errorf("library: insert imported translation version: %w", err)
	}
	for _, c := range chapters {
		// The empty source hash is the explicit "no source alignment"
		// marker: an imported external translation is not claimed to align
		// chapter-for-chapter with the bound source revision.
		if _, err := tx.ExecContext(ctx, `INSERT INTO translation_chapters
			(version_id, number, source_sha256, blob_sha256, status, updated_at)
			VALUES (?, ?, '', ?, 'draft', ?)`,
			id, c.Number, c.BlobSHA256, now); err != nil {
			return TranslationVersion{}, fmt.Errorf("library: store imported translation chapter: %w", err)
		}
	}
	v := TranslationVersion{
		ID: id, EditionID: req.EditionID, Language: req.Language, SourceID: src.SourceID,
		SourceRevision: req.SourceRevision, Origin: "imported",
		Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	return s.commitNewDraft(ctx, tx, v)
}

// epubContent is one EPUB's extracted metadata and spine chapters.
type epubContent struct {
	Title    string
	Creator  string
	Language string
	Chapters []InputChapter
}

type epubContainer struct {
	Rootfiles struct {
		Rootfile struct {
			FilePath string `xml:"full-path,attr"`
		} `xml:"rootfile"`
	} `xml:"rootfiles"`
}

type epubOPF struct {
	Metadata struct {
		Title    string `xml:"title"`
		Creator  string `xml:"creator"`
		Language string `xml:"language"`
	} `xml:"metadata"`
	Manifest struct {
		Items []struct {
			ID        string `xml:"id,attr"`
			Href      string `xml:"href,attr"`
			MediaType string `xml:"media-type,attr"`
		} `xml:"item"`
	} `xml:"manifest"`
	Spine struct {
		ItemRefs []struct {
			IDRef string `xml:"idref,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

// extractEPUB parses the container, OPF metadata and spine of an EPUB and
// extracts each spine document's text. It is best-effort by design: an
// unparseable EPUB quarantines with a reason instead of importing garbage.
func extractEPUB(raw []byte) (epubContent, string, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return epubContent{}, "EPUB container is not a readable zip", fmt.Errorf("%w: epub container: %v", ErrInvalidInput, err)
	}
	var containerFile *zip.File
	for _, f := range zr.File {
		if f.Name == "META-INF/container.xml" {
			containerFile = f
			break
		}
	}
	if containerFile == nil {
		return epubContent{}, "EPUB lacks META-INF/container.xml", fmt.Errorf("%w: epub lacks container", ErrInvalidInput)
	}
	containerRaw, err := readBoundedZipFile(containerFile, maxEPUBUncompressedBytes)
	if err != nil {
		return epubContent{}, "EPUB container.xml is unreadable", err
	}
	var container epubContainer
	if err := xml.Unmarshal(containerRaw, &container); err != nil {
		return epubContent{}, "EPUB container.xml is not valid XML", fmt.Errorf("%w: epub container xml: %v", ErrInvalidInput, err)
	}
	byName := map[string]*zip.File{}
	for _, f := range zr.File {
		byName[strings.TrimPrefix(f.Name, "/")] = f
	}
	opfPath := strings.TrimSpace(container.Rootfiles.Rootfile.FilePath)
	if opfPath == "" {
		return epubContent{}, "EPUB container names no root file", fmt.Errorf("%w: epub has no rootfile", ErrInvalidInput)
	}
	opfFile := byName[strings.TrimPrefix(opfPath, "/")]
	if opfFile == nil {
		return epubContent{}, fmt.Sprintf("EPUB root file %q is missing", opfPath), fmt.Errorf("%w: epub rootfile missing", ErrInvalidInput)
	}
	opfRaw, err := readBoundedZipFile(opfFile, maxEPUBUncompressedBytes)
	if err != nil {
		return epubContent{}, "EPUB root file is unreadable", err
	}
	var opf epubOPF
	if err := xml.Unmarshal(opfRaw, &opf); err != nil {
		return epubContent{}, "EPUB root file is not valid XML", fmt.Errorf("%w: epub opf xml: %v", ErrInvalidInput, err)
	}
	content := epubContent{
		Title:    strings.TrimSpace(opf.Metadata.Title),
		Creator:  strings.TrimSpace(opf.Metadata.Creator),
		Language: strings.TrimSpace(opf.Metadata.Language),
	}
	byID := map[string]string{}
	for _, item := range opf.Manifest.Items {
		byID[item.ID] = item.Href
	}
	opfDir := path.Dir(filepath.ToSlash(opfPath))
	total := int64(0)
	for _, ref := range opf.Spine.ItemRefs {
		href, ok := byID[ref.IDRef]
		if !ok || !safeEPUBHref(href) {
			continue
		}
		joined := href
		if opfDir != "." && opfDir != "" {
			joined = opfDir + "/" + href
		}
		f := byName[strings.TrimPrefix(path.Clean("/"+joined), "/")]
		if f == nil {
			continue
		}
		data, err := readBoundedZipFile(f, maxEPUBUncompressedBytes)
		if err != nil {
			return epubContent{}, "an EPUB spine document is unreadable or the archive is too large", err
		}
		total += int64(len(data))
		if total > maxEPUBUncompressedBytes {
			return epubContent{}, "EPUB exceeds the decompressed byte limit", fmt.Errorf("%w: epub too large", ErrInvalidInput)
		}
		text := strings.TrimSpace(htmlToText(data))
		if text == "" {
			continue
		}
		content.Chapters = append(content.Chapters, InputChapter{Number: len(content.Chapters) + 1, Text: []byte(text)})
	}
	if len(content.Chapters) == 0 {
		return epubContent{}, "EPUB spine yields no extractable text", fmt.Errorf("%w: epub has no text", ErrInvalidInput)
	}
	return content, "", nil
}

// safeEPUBHref rejects absolute and escaping hrefs inside the archive.
func safeEPUBHref(href string) bool {
	href = strings.TrimSpace(href)
	if href == "" || strings.HasPrefix(href, "/") || strings.Contains(href, "\\") {
		return false
	}
	for _, segment := range strings.Split(href, "/") {
		if segment == ".." {
			return false
		}
	}
	return true
}

func readBoundedZipFile(f *zip.File, limit int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("%w: zip entry exceeds the decompressed limit", ErrInvalidInput)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: zip entry: %v", ErrInvalidInput, err)
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, limit+1))
}

// extractPDFText extracts a PDF's plain text through the recorded
// pure-Go extractor (ADR-0026). Encrypted or corrupt PDFs fail here and
// quarantine with a reason.
func extractPDFText(raw []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return "", fmt.Errorf("%w: pdf open: %v", ErrInvalidInput, err)
	}
	plain, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("%w: pdf text: %v", ErrInvalidInput, err)
	}
	data, err := io.ReadAll(io.LimitReader(plain, maxInboxFileBytes+1))
	if err != nil {
		return "", fmt.Errorf("%w: pdf read: %v", ErrInvalidInput, err)
	}
	if int64(len(data)) > maxInboxFileBytes {
		return "", fmt.Errorf("%w: pdf text exceeds the limit", ErrInvalidInput)
	}
	return string(data), nil
}

// htmlToText is a best-effort XHTML-to-text reduction: it drops markup,
// keeps paragraph breaks, skips style/script bodies and unescapes entities.
// It is not a conforming HTML parser; imported text is operator-reviewed
// through the preview flow before publication.
func htmlToText(src []byte) string {
	var b strings.Builder
	skip := 0
	for i := 0; i < len(src); {
		if src[i] == '<' {
			end := bytes.IndexByte(src[i:], '>')
			if end < 0 {
				break
			}
			tag := strings.ToLower(string(src[i : i+end+1]))
			switch {
			case strings.HasPrefix(tag, "<script"), strings.HasPrefix(tag, "<style"):
				skip++
			case strings.HasPrefix(tag, "</script"), strings.HasPrefix(tag, "</style"):
				if skip > 0 {
					skip--
				}
			case skip == 0:
				if strings.HasPrefix(tag, "<p") || strings.HasPrefix(tag, "<div") ||
					strings.HasPrefix(tag, "<br") || strings.HasPrefix(tag, "</p") ||
					strings.HasPrefix(tag, "</div") || strings.HasPrefix(tag, "<h") {
					b.WriteByte('\n')
				}
			}
			i += end + 1
			continue
		}
		if skip == 0 {
			b.WriteByte(src[i])
		}
		i++
	}
	text := html.UnescapeString(b.String())
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// importInboxSingleFile imports one staged single file: extract, check
// duplicates, quarantine rejects with a reason, or publish immutably. A
// successful import leaves the inbox entry intact, matching the canonical
// directory-mode replay behavior.
func (s *Store) importInboxSingleFile(ctx context.Context, req InboxImportRequest, entry string, result InboxImportResult) (InboxImportResult, error) {
	work, reason, err := extractInboxFile(entry)
	if err != nil {
		if req.DryRun {
			return result, fmt.Errorf("inbox entry %q: %s: %w", req.Name, reason, err)
		}
		q, qerr := s.quarantine(req.Name, entry, reason)
		if qerr != nil {
			return result, fmt.Errorf("import failed and quarantine failed: %v; %w", qerr, err)
		}
		result.Status = "quarantined"
		result.Quarantine = q
		result.Reason = reason
		return result, err
	}
	title := req.Title
	if title == "" {
		title = work.Title
	}
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(entry), filepath.Ext(entry))
	}
	duplicates, err := s.duplicateCandidates(ctx, req.Name, title)
	if err != nil {
		return result, err
	}
	if len(duplicates) > 0 && !req.OverrideDuplicates && !req.DryRun {
		reason := fmt.Sprintf("duplicate title candidates found (%d); re-import with duplicate override to publish anyway", len(duplicates))
		q, qerr := s.quarantine(req.Name, entry, reason)
		if qerr != nil {
			return result, fmt.Errorf("import failed and quarantine failed: %v", qerr)
		}
		result.Status = "quarantined"
		result.Quarantine = q
		result.Reason = reason
		return result, fmt.Errorf("%w: %s", ErrInvalidInput, reason)
	}
	if req.DryRun {
		result.Status = "validated"
		result.Chapters = len(work.Chapters)
		return result, nil
	}
	pub, err := s.PublishRevision(ctx, PublishRequest{
		Provider: req.Provider, SourceID: req.SourceID,
		Language: req.Language, Title: title,
		Chapters:   work.Chapters,
		Provenance: Provenance{Version: 1, Publisher: "manual-inbox-file", PublishedAt: nowUTC()},
	})
	if err != nil {
		return result, err
	}
	result.Chapters = len(work.Chapters)
	result.RevisionID = pub.RevisionID
	if pub.Status == "unchanged" || pub.Status == "existing" || pub.Status == "already_present" {
		result.Status = pub.Status
	}
	return result, nil
}

// A legacy NULL identity can only match by comparing its actual rows.
func sameImportedChapters(ctx context.Context, tx *sql.Tx, version string, want []TranslationChapter) (bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT number,blob_sha256 FROM translation_chapters WHERE version_id=? ORDER BY number", version)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	i := 0
	for rows.Next() {
		var number int
		var digest string
		if err := rows.Scan(&number, &digest); err != nil {
			return false, err
		}
		if i >= len(want) || want[i].Number != number || want[i].BlobSHA256 != digest {
			return false, nil
		}
		i++
	}
	return i == len(want), rows.Err()
}

func importDigest(input []InputChapter) (string, []TranslationChapter, error) {
	rows := make([]TranslationChapter, len(input))
	for i, c := range input {
		n := c.Number
		if n < 1 {
			n = i + 1
		}
		rows[i] = TranslationChapter{Number: n, BlobSHA256: SHA256(c.Text)}
	}
	slices.SortFunc(rows, func(a, b TranslationChapter) int { return a.Number - b.Number })
	var key strings.Builder
	for i, c := range rows {
		if i > 0 && c.Number == rows[i-1].Number {
			return "", nil, ErrTranslationConflict
		}
		fmt.Fprintf(&key, "%d:%s\n", c.Number, c.BlobSHA256)
	}
	return SHA256([]byte(key.String())), rows, nil
}
