package library

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

// writeInboxFile stages one single file in the inbox and returns its name.
func writeInboxFile(t *testing.T, root, name string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "inbox"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "inbox", name), content, 0600); err != nil {
		t.Fatal(err)
	}
}

// buildEPUB assembles a minimal valid EPUB: container, OPF metadata and one
// XHTML spine chapter.
func buildEPUB(t *testing.T, title, creator string, body string) []byte {
	t.Helper()
	container := `<?xml version="1.0"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles>
</container>`
	opf := `<?xml version="1.0"?>
<package version="3.0" xmlns="http://www.idpf.org/ops/opf/3_0">
  <metadata>
    <dc:title xmlns:dc="http://purl.org/dc/elements/1.1/">` + title + `</dc:title>
    <dc:creator xmlns:dc="http://purl.org/dc/elements/1.1/">` + creator + `</dc:creator>
    <dc:language xmlns:dc="http://purl.org/dc/elements/1.1/">ja</dc:language>
  </metadata>
  <manifest>
    <item id="ch1" href="chapter1.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="ch1"/></spine>
</package>`
	chapter := `<?xml version="1.0"?>
<html xmlns="http://www.w3.org/1999/xhtml"><head><title>c</title></head>
<body><style>body { color: red }</style><script>var x = 1;</script>
<p>Первая глава текста.</p><p>Вторая строка &amp; третья.</p></body></html>`
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", container)
	add("OEBPS/content.opf", opf)
	add("OEBPS/chapter1.xhtml", chapter)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImportSingleTxtFile(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeInboxFile(t, root, "story.txt", []byte("просто текст главы\n"))
	req := InboxImportRequest{Name: "story.txt", Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "Просто"}
	res, err := st.ImportInbox(context.Background(), req)
	if err != nil || res.Status != "imported" || res.Chapters != 1 || res.RevisionID == "" {
		t.Fatalf("result = %+v, err = %v", res, err)
	}
	// Replay publishes the same immutable revision.
	again, err := st.ImportInbox(context.Background(), req)
	if err != nil || again.RevisionID != res.RevisionID {
		t.Fatalf("replay = %+v, err = %v", again, err)
	}
	// The staged file stays intact for replay, like directory mode.
	if _, err := os.Stat(filepath.Join(root, "inbox", "story.txt")); err != nil {
		t.Fatalf("staged file must survive import: %v", err)
	}
}

func TestImportSingleEPUBFileExtractsMetadata(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeInboxFile(t, root, "book.epub", buildEPUB(t, "Издание", "Автор", "body"))
	preview, err := st.PreviewInboxImport(context.Background(), "book.epub")
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Format != "epub" || preview.Title != "Издание" || preview.Creator != "Автор" ||
		preview.Language != "ja" || preview.Chapters != 1 {
		t.Fatalf("preview = %+v", preview)
	}
	req := InboxImportRequest{Name: "book.epub", Provider: "narou", SourceID: "n9000ab", Language: "ja"}
	res, err := st.ImportInbox(context.Background(), req)
	if err != nil || res.Status != "imported" || res.Chapters != 1 {
		t.Fatalf("result = %+v, err = %v", res, err)
	}
}

func TestImportSingleFileDryRunDoesNotPublish(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeInboxFile(t, root, "draft.txt", []byte("body"))
	req := InboxImportRequest{Name: "draft.txt", Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "D", DryRun: true}
	res, err := st.ImportInbox(context.Background(), req)
	if err != nil || res.Status != "validated" || res.Chapters != 1 || res.RevisionID != "" {
		t.Fatalf("dry run = %+v, err = %v", res, err)
	}
	src, err := st.Source(context.Background(), "narou", "n9000ab")
	if err != nil {
		t.Fatalf("source: %v", err)
	}
	if src.CurrentRevision != "" {
		t.Fatalf("dry run published revision %q", src.CurrentRevision)
	}
}

func TestImportSingleFileQuarantinesUnparseable(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeInboxFile(t, root, "broken.epub", []byte("not a zip at all"))
	res, err := st.ImportInbox(context.Background(), InboxImportRequest{
		Name: "broken.epub", Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "B",
	})
	if err == nil {
		t.Fatal("unparseable EPUB must fail")
	}
	if res.Status != "quarantined" || res.Quarantine == "" || !strings.Contains(res.Reason, "zip") {
		t.Fatalf("quarantine result = %+v", res)
	}
	reason, err := os.ReadFile(filepath.Join(res.Quarantine, "reason.txt"))
	if err != nil || !strings.Contains(string(reason), "EPUB container") {
		t.Fatalf("reason = %q, err = %v", reason, err)
	}
	if _, err := os.Stat(filepath.Join(root, "inbox", "broken.epub")); !os.IsNotExist(err) {
		t.Fatal("quarantined file must leave the inbox")
	}
}

func TestImportSingleFileRejectsUnsupportedExtension(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeInboxFile(t, root, "payload.exe", []byte("MZ..."))
	res, err := st.ImportInbox(context.Background(), InboxImportRequest{
		Name: "payload.exe", Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "X",
	})
	if err == nil || res.Status != "quarantined" || !strings.Contains(res.Reason, "unsupported") {
		t.Fatalf("result = %+v, err = %v", res, err)
	}
}

func TestImportSingleFileDuplicateDetectionAndOverride(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "n9000ab", "e1", "ja", "Existing Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	// Seed a library work whose normalized title matches the staged file.
	now := nowUTC()
	// Ordered seed: the parent works row must exist before its title row
	// (a map iteration would insert them in random order and trip the
	// foreign key).
	for _, seed := range []struct {
		stmt string
		args []any
	}{
		{`INSERT INTO works (id, revision, created_at, updated_at) VALUES ('w-dup', 0, ?, ?)`, []any{now, now}},
		{`INSERT INTO work_titles (id, work_id, seq, text, search_key, kind, preferred, provenance, created_at)
		 VALUES ('wt-dup', 'w-dup', 1, 'same title body', ?, 'original', 1, 'test', ?)`, []any{domain.SearchKey("same title body"), now}},
	} {
		if _, err := st.db.ExecContext(ctx, seed.stmt, seed.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	writeInboxFile(t, root, "dup.txt", []byte("same title body\n"))
	preview, err := st.PreviewInboxImport(ctx, "dup.txt")
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	found := false
	for _, d := range preview.Duplicates {
		if d.Where == "library" && d.WorkID == "w-dup" {
			found = true
		}
	}
	if !found {
		t.Fatalf("preview duplicates = %+v, want the seeded library collision", preview.Duplicates)
	}
	// Without override the import quarantines instead of publishing.
	res, err := st.ImportInbox(ctx, InboxImportRequest{
		Name: "dup.txt", Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "same title body",
	})
	if err == nil || res.Status != "quarantined" || !strings.Contains(res.Reason, "duplicate") {
		t.Fatalf("duplicate result = %+v, err = %v", res, err)
	}
	// With override the import publishes.
	writeInboxFile(t, root, "dup.txt", []byte("same title body, revised\n"))
	res2, err := st.ImportInbox(ctx, InboxImportRequest{
		Name: "dup.txt", Provider: "narou", SourceID: "n9000ab", Language: "ja",
		Title: "same title body", OverrideDuplicates: true,
	})
	if err != nil || res2.Status != "imported" {
		t.Fatalf("override result = %+v, err = %v", res2, err)
	}
}

func TestImportExternalTranslationBindsConfirmedRevisionOnly(t *testing.T) {
	st, _, _ := newTestStore(t)
	ctx := context.Background()
	src, err := st.BindSource(ctx, "narou", "ntr01ab", "e1", "ja", "Текст")
	if err != nil {
		t.Fatalf("bind: %v", err)
	}
	// A translation cannot bind to a revision that does not exist.
	_, err = st.ImportExternalTranslation(ctx, ImportExternalTranslationRequest{
		EditionID: "e1", Provider: "narou", SourceID: "ntr01ab",
		SourceRevision: strings.Repeat("a", 64), Language: "ru",
		Chapters: []InputChapter{{Number: 1, Text: []byte("перевод")}},
	})
	if err == nil {
		t.Fatal("binding a non-existent revision must fail")
	}
	// Publish a real revision, then bind the imported translation to it.
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "ntr01ab", Language: "ja", Title: "Текст",
		Chapters: []InputChapter{{Number: 1, Text: []byte("orig")}, {Number: 2, Text: []byte("orig2")}},
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	v, err := st.ImportExternalTranslation(ctx, ImportExternalTranslationRequest{
		EditionID: "e1", Provider: "narou", SourceID: "ntr01ab",
		SourceRevision: pub.RevisionID, Language: "ru",
		Chapters: []InputChapter{{Number: 1, Text: []byte("первая")}, {Number: 2, Text: []byte("вторая")}},
	})
	if err != nil {
		t.Fatalf("import translation: %v", err)
	}
	if v.Origin != "imported" || v.Status != "draft" {
		t.Fatalf("version = %+v", v)
	}
	// Idempotent: a repeated identical import returns the same version.
	again, err := st.ImportExternalTranslation(ctx, ImportExternalTranslationRequest{
		EditionID: "e1", Provider: "narou", SourceID: "ntr01ab",
		SourceRevision: pub.RevisionID, Language: "ru",
		Chapters: []InputChapter{{Number: 1, Text: []byte("первая")}, {Number: 2, Text: []byte("вторая")}},
	})
	if err != nil || again.ID != v.ID {
		t.Fatalf("repeat = %+v, err = %v", again, err)
	}
	// The imported chapters carry the explicit no-alignment empty hash.
	rows, err := st.translationChapterRows(ctx, v.ID)
	if err != nil {
		t.Fatalf("chapters: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("chapters = %+v", rows)
	}
	for _, c := range rows {
		if c.SourceSHA256 != "" {
			t.Fatalf("imported chapter %d claims source alignment %q", c.Number, c.SourceSHA256)
		}
	}
	// A machine version on the same revision coexists without masking.
	machine, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{
		EditionID: "e1", Language: "ru", SourceID: src.SourceID, SourceRevision: pub.RevisionID,
	})
	if err != nil {
		t.Fatalf("machine version: %v", err)
	}
	if machine.Origin != "machine" {
		t.Fatalf("machine origin = %q", machine.Origin)
	}
	if machine.ID == v.ID {
		t.Fatal("machine and imported versions must stay distinct")
	}
}

func TestPreviewInboxDirectoryMode(t *testing.T) {
	st, _, root := newTestStore(t)
	writeEntry(t, root, "book", map[string]string{"0001.txt": "first\n", "0002.txt": "second\n"})
	preview, err := st.PreviewInboxImport(context.Background(), "book")
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if preview.Format != "chapters" || preview.Chapters != 2 {
		t.Fatalf("preview = %+v", preview)
	}
}

func TestSingleFileFormat(t *testing.T) {
	for name, want := range map[string]bool{"a.txt": true, "a.epub": true, "a.pdf": true, "a.TXT": true, "a.exe": false, "a": false, "a.txt.zip": false} {
		_, ok := singleFileFormat(name)
		if ok != want {
			t.Fatalf("singleFileFormat(%q) ok = %v, want %v", name, ok, want)
		}
	}
}

func TestSafeEPUBHref(t *testing.T) {
	for href, want := range map[string]bool{
		"chapter1.xhtml":    true,
		"text/ch1.xhtml":    true,
		"/absolute.xhtml":   false,
		"../escape.xhtml":   false,
		"text/../../x":      false,
		`back\slash.xhtml`:  false,
		"":                  false,
	} {
		if got := safeEPUBHref(href); got != want {
			t.Fatalf("safeEPUBHref(%q) = %v, want %v", href, got, want)
		}
	}
}

func TestExternalImportOnlyAcknowledgesExactReplay(t *testing.T) {
	st, _, root := newTestStore(t)
	ctx := context.Background()
	if _, err := st.BindSource(ctx, "narou", "nrepeat", "e1", "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	pub, err := st.PublishRevision(ctx, PublishRequest{
		Provider: "narou", SourceID: "nrepeat", Language: "ja", Title: "Book",
		Chapters: []InputChapter{{Number: 1, Text: []byte("一")}, {Number: 2, Text: []byte("二")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	req := ImportExternalTranslationRequest{
		EditionID: "e1", Provider: "narou", SourceID: "nrepeat",
		SourceRevision: pub.RevisionID, Language: "ru",
	}
	importText := func(chapters ...InputChapter) (TranslationVersion, error) {
		req.Chapters = chapters
		return st.ImportExternalTranslation(ctx, req)
	}
	one := InputChapter{Number: 1, Text: []byte("первая")}
	two := InputChapter{Number: 2, Text: []byte("вторая")}
	implicit := InputChapter{Text: one.Text}
	before := countBlobs(t, root)
	if _, err := importText(implicit, one); !errors.Is(err, ErrTranslationConflict) {
		t.Fatalf("implicit number collided with explicit number: %v", err)
	}
	if countBlobs(t, root) != before {
		t.Fatal("duplicate numbers wrote content")
	}
	original, err := importText(implicit, two)
	if err != nil {
		t.Fatal(err)
	}
	before = countBlobs(t, root)
	for name, chapters := range map[string][]InputChapter{
		"changed":   {one, {Number: 2, Text: []byte("вторая ")}},
		"swapped":   {{Number: 1, Text: two.Text}, {Number: 2, Text: one.Text}},
		"moved":     {one, {Number: 3, Text: two.Text}},
		"missing":   {one},
		"extra":     {one, two, {Number: 3, Text: []byte("три")}},
		"duplicate": {one, one},
	} {
		if _, err := importText(chapters...); !errors.Is(err, ErrTranslationConflict) {
			t.Errorf("%s: expected a conflict, got %v", name, err)
		}
	}
	again, err := importText(two, one)
	if err != nil || again.ID != original.ID || countBlobs(t, root) != before {
		t.Fatalf("reordered replay = %+v, err = %v", again, err)
	}
	req.Language = "uk"
	other, err := importText(one, two)
	if err != nil || other.ID == original.ID {
		t.Fatalf("language isolation = %+v, err = %v", other, err)
	}

	// Two first submissions occupy one identity. Equal submissions replay
	// the winner and different submissions never report a successful save.
	for _, same := range []bool{true, false} {
		req.Language = "de"
		second := one
		if !same {
			req.Language = "fr"
			second.Text = []byte("different")
		}
		start := make(chan struct{})
		results := make(chan error, 2)
		for _, chapter := range []InputChapter{one, second} {
			input := req
			input.Chapters = []InputChapter{chapter}
			go func() {
				<-start
				_, err := st.ImportExternalTranslation(ctx, input)
				results <- err
			}()
		}
		close(start)
		a, b := <-results, <-results
		if a != nil {
			a, b = b, a
		}
		if a != nil || same && b != nil || !same && !errors.Is(b, ErrTranslationConflict) {
			t.Fatalf("same=%v, first imports = %v and %v", same, a, b)
		}
	}
	req.Language = "ru"
	path, err := st.layout.blobPath(SHA256(one.Text))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := importText(one, two); err == nil {
		t.Fatal("a missing stored chapter was acknowledged")
	}
}
