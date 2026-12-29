//go:build linux

package acceptance

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/cli"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/mcp"
	"github.com/HaidaDaniel/media-core/internal/store"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// pairedWindowFixture is one disposable library state with selected cover
// bytes, two source languages on one edition, an updated chapter retaining
// its prior revision, an edited translation, and an empty library directory.
type pairedWindowFixture struct {
	state  string
	root   string
	ids    fixtureIDs
	schema int

	coverRef   string
	coverBytes []byte
	coverID    string

	editionID        string
	oldRevision      string
	currentRevision  string
	englishRevision  string
	translationID    string
	oldText          string
	newText          string
	englishText      string
	translationDraft string
	translationFinal string

	rows       map[string]int64
	signatures map[string][]string
}

func pairedWindowSeed(t *testing.T) pairedWindowFixture {
	t.Helper()
	ctx := t.Context()
	state, svc, db := openFreshService(t)
	ids := seedScenarioF(t, svc)
	root := t.TempDir()
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatalf("library.New: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "inbox", "empty-window"), 0o700); err != nil {
		t.Fatalf("empty library directory: %v", err)
	}

	// One active, user-selected cover. Its bytes live in the state-dir
	// artwork cache, not in the library tree.
	cache, err := artwork.NewCache(state, artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
	if err != nil {
		t.Fatalf("artwork cache: %v", err)
	}
	coverBytes := artworkJPEG(t)
	coverRef := artwork.Ref("kitsu", "https://kitsu.io/manga/1")
	if _, err := cache.Put(coverRef, coverBytes, "image/jpeg", nil); err != nil {
		t.Fatalf("cache cover: %v", err)
	}
	cover, err := db.SaveArtwork(ctx, store.ArtworkInput{
		WorkID: ids.w1, Provider: "kitsu", ExternalID: "1", Title: "Cover Fixture",
		SourceURL: "https://kitsu.io/manga/1", AttributionURL: "https://kitsu.io/",
		Kind: "manga", LocalRef: coverRef, MIMEType: "image/jpeg", ByteSize: int64(len(coverBytes)),
		Provenance: "artwork-search:kitsu",
	}, time.Now().UTC(), false)
	if err != nil {
		t.Fatalf("save cover: %v", err)
	}

	jaSource, err := lib.BindSource(ctx, "narou", "n1234a", ids.e3, "ja", "Example")
	if err != nil {
		t.Fatalf("bind Japanese source: %v", err)
	}
	if _, err := lib.BindSource(ctx, "local", "en5678b", ids.e3, "en", "Example EN"); err != nil {
		t.Fatalf("bind English source: %v", err)
	}
	publish := func(provider, sourceID, language, title, text string) string {
		t.Helper()
		res, err := lib.PublishRevision(ctx, library.PublishRequest{
			Provider: provider, SourceID: sourceID, Language: language, Title: title,
			Chapters: []library.InputChapter{{Number: 1, Text: []byte(text)}},
		})
		if err != nil {
			t.Fatalf("publish %s/%s: %v", provider, sourceID, err)
		}
		return res.RevisionID
	}
	fix := pairedWindowFixture{
		state: state, root: root, ids: ids, coverRef: coverRef, coverBytes: coverBytes, coverID: cover.ID,
		editionID: ids.e3, oldText: "old chapter\n", newText: "updated chapter\n", englishText: "english chapter\n",
		translationDraft: "черновик\n", translationFinal: "исправленный перевод\n",
	}
	fix.oldRevision = publish("narou", "n1234a", "ja", "Example", fix.oldText)
	fix.currentRevision = publish("narou", "n1234a", "ja", "Example", fix.newText)
	fix.englishRevision = publish("local", "en5678b", "en", "Example EN", fix.englishText)
	translation, err := lib.CreateTranslationVersion(ctx, library.CreateTranslationRequest{
		EditionID: ids.e3, SourceID: jaSource.SourceID, Language: "ru", SourceRevision: fix.currentRevision,
	})
	if err != nil {
		t.Fatalf("create translation: %v", err)
	}
	fix.translationID = translation.ID
	sourceHash := library.SHA256([]byte(fix.newText))
	for _, body := range []string{fix.translationDraft, fix.translationFinal} {
		if _, err := lib.PutTranslationChapter(ctx, translation.ID, 1, []byte(body), sourceHash); err != nil {
			t.Fatalf("put translation chapter: %v", err)
		}
	}

	if err := db.DB().QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&fix.schema); err != nil {
		t.Fatalf("read schema ledger: %v", err)
	}
	fix.rows = map[string]int64{}
	for _, table := range []string{"content_sources", "content_revisions", "content_chapters", "translation_versions", "translation_chapters"} {
		var n int64
		if err := db.DB().QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		fix.rows[table] = n
	}
	if fix.rows["content_sources"] != 2 || fix.rows["content_revisions"] != 3 || fix.rows["translation_versions"] != 1 || fix.rows["translation_chapters"] != 1 {
		t.Fatalf("unexpected fixture row counts: %+v", fix.rows)
	}
	fix.signatures = pairedWindowDBSignatures(t, db.DB())
	if err := db.Close(); err != nil {
		t.Fatalf("close seed handle: %v", err)
	}
	return fix
}

func pairedWindowBlobRel(body string) string {
	h := library.SHA256([]byte(body))
	return filepath.Join("blobs", h[:2], h)
}

func pairedWindowHashFile(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		t.Fatalf("hash %s: %v", path, err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func pairedWindowDBSignatures(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	queries := map[string]string{
		"works":                `SELECT id || '|' || revision FROM works ORDER BY id`,
		"editions":             `SELECT id || '|' || work_id || '|' || kind || '|' || revision FROM editions ORDER BY id`,
		"content_sources":      `SELECT id || '|' || provider || '|' || external_id || '|' || edition_id || '|' || language || '|' || title || '|' || COALESCE(current_revision, '') FROM content_sources ORDER BY id`,
		"content_revisions":    `SELECT source_id || '|' || revision_id || '|' || inventory_sha256 || '|' || chapter_count FROM content_revisions ORDER BY source_id, revision_id`,
		"content_chapters":     `SELECT source_id || '|' || revision_id || '|' || number || '|' || filename || '|' || source_sha256 || '|' || COALESCE(title, '') FROM content_chapters ORDER BY source_id, revision_id, number`,
		"translation_versions": `SELECT id || '|' || edition_id || '|' || language || '|' || source_id || '|' || source_revision || '|' || status FROM translation_versions ORDER BY id`,
		"translation_chapters": `SELECT version_id || '|' || number || '|' || source_sha256 || '|' || blob_sha256 || '|' || status FROM translation_chapters ORDER BY version_id, number`,
		"work_artwork":         `SELECT id || '|' || work_id || '|' || provider || '|' || external_id || '|' || local_ref || '|' || mime_type || '|' || byte_size || '|' || selected_by_user || '|' || COALESCE(retired_at, '') FROM work_artwork ORDER BY id`,
	}
	out := map[string][]string{}
	for name, query := range queries {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatalf("query %s: %v", name, err)
		}
		var values []string
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				rows.Close()
				t.Fatalf("scan %s: %v", name, err)
			}
			values = append(values, value)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatalf("rows %s: %v", name, err)
		}
		rows.Close()
		out[name] = values
	}
	return out
}

func pairedWindowTreeDigest(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if entry.IsDir() {
			entries = append(entries, rel+"|dir|"+info.Mode().String())
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected entry %s", rel)
		}
		entries = append(entries, fmt.Sprintf("%s|file|%s|%d|%s", rel, info.Mode().String(), info.Size(), pairedWindowHashFile(t, path)))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	sort.Strings(entries)
	h := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	return hex.EncodeToString(h[:])
}

func pairedWindowCopyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected entry %s", rel)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o600)
	})
	if err != nil {
		t.Fatalf("copy %s to %s: %v", src, dst, err)
	}
}

type pairedWindowEnvelope struct {
	SchemaVersion string          `json:"schema_version"`
	OK            bool            `json:"ok"`
	Data          json.RawMessage `json:"data"`
	Error         *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type pairedWindowBackupData struct {
	Archive string `json:"archive"`
	Format  string `json:"format"`
	Schema  int    `json:"schema"`
	DB      struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"db"`
}

type pairedWindowStageData struct {
	StateDir        string `json:"state_dir"`
	LibraryRoot     string `json:"library_root"`
	Status          string `json:"status"`
	DispatchStarted *bool  `json:"dispatch_started"`
	Schema          int    `json:"schema"`
	DB              struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"db"`
}

func pairedWindowCLI(t *testing.T, args ...string) (int, pairedWindowEnvelope, string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	code := cli.Run(args, &out, &errBuf)
	var env pairedWindowEnvelope
	raw := strings.TrimSpace(out.String())
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			t.Fatalf("%v: stdout is not one JSON envelope: %v\n%s", args, err, raw)
		}
	}
	return code, env, errBuf.String()
}

func pairedWindowDecode[T any](t *testing.T, env pairedWindowEnvelope) T {
	t.Helper()
	var out T
	if !env.OK || env.Error != nil || len(env.Data) == 0 {
		t.Fatalf("expected success envelope with data, got %+v", env)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode envelope data: %v\n%s", err, env.Data)
	}
	return out
}

type pairedWindowMCP struct {
	session *mcpsdk.ClientSession
	cancel  context.CancelFunc
	done    chan error
	db      *store.Database
	closed  bool
}

// pairedWindowOpenMCP keeps an MCP server and its own shared-lock database
// handle open without any service manager. It stands in for a live serve/MCP
// process that the exclusive paired-backup lock must refuse.
func pairedWindowOpenMCP(t *testing.T, stateDir string) *pairedWindowMCP {
	t.Helper()
	db, err := store.Open(stateDir)
	if err != nil {
		t.Fatalf("open MCP state handle: %v", err)
	}
	srv := mcp.New(app.NewService(db), slog.New(slog.NewTextHandler(io.Discard, nil)))
	srvT, cliT := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, srvT) }()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "paired-window-acceptance", Version: "0"}, nil)
	session, err := client.Connect(ctx, cliT, nil)
	if err != nil {
		cancel()
		<-done
		_ = db.Close()
		t.Fatalf("connect MCP client: %v", err)
	}
	m := &pairedWindowMCP{session: session, cancel: cancel, done: done, db: db}
	t.Cleanup(m.close)
	return m
}

func (m *pairedWindowMCP) close() {
	if m.closed {
		return
	}
	m.closed = true
	m.cancel()
	<-m.done
	_ = m.db.Close()
}

func (m *pairedWindowMCP) searchLibraryOK(t *testing.T) {
	t.Helper()
	res, err := m.session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name: "search_library", Arguments: map[string]any{"limit": 1},
	})
	if err != nil || res.IsError || len(res.Content) == 0 {
		t.Fatalf("MCP handle is not live: result=%+v err=%v", res, err)
	}
}

func pairedWindowNoVerifiedMarker(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".verified") {
			t.Fatalf("unexpected verified marker %q in %s", entry.Name(), dir)
		}
	}
}

func pairedWindowManifest(t *testing.T, archive string) backup.Manifest {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(archive, backup.ManifestFileName))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest backup.Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	return manifest
}

func pairedWindowArchiveEntries(t *testing.T, archive string) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(archive)
	if err != nil {
		t.Fatalf("read archive: %v", err)
	}
	out := map[string]bool{}
	for _, entry := range entries {
		out[entry.Name()] = true
	}
	return out
}

// TestPairedWindowBusySourceAndFreshStage proves the v3 capture and offline
// staging contract on a disposable fixture: a live MCP handle lets v2 catalog
// capture proceed while v3 refuses the shared maintenance lock with no final
// archive or verified marker; an inconsistent source also yields no marker;
// after closing the handle a fresh complete v3 archive is captured and staged
// after the original roots are renamed away, preserving manifest metadata,
// database rows, the complete inventory, selected chapter hashes, the active
// cover and the prior source revision.
func TestPairedWindowBusySourceAndFreshStage(t *testing.T) {
	ctx := t.Context()
	fix := pairedWindowSeed(t)
	t.Setenv("MEDIA_CORE_LIBRARY_ROOT", fix.root)

	mcpHandle := pairedWindowOpenMCP(t, fix.state)
	mcpHandle.searchLibraryOK(t)

	// v2 stays a catalog-only format even when a library root is configured,
	// and its shared lock succeeds while the MCP handle is open.
	v2Dest := filepath.Join(t.TempDir(), "v2-backups")
	code, env, stderr := pairedWindowCLI(t,
		"backup", "create", "--state-dir", fix.state, "--dest", v2Dest, "--name", "catalog")
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("v2 backup under open handle: exit=%d env=%+v stderr=%q", code, env, stderr)
	}
	v2Data := pairedWindowDecode[pairedWindowBackupData](t, env)
	v2Archive := filepath.Join(v2Dest, "catalog")
	if v2Data.Archive != v2Archive || v2Data.Format != backup.ArchiveFormatName || v2Data.Schema != fix.schema {
		t.Fatalf("v2 backup data = %+v, want %s archive at %s", v2Data, backup.ArchiveFormatName, v2Archive)
	}
	v2Entries := pairedWindowArchiveEntries(t, v2Archive)
	if len(v2Entries) != 3 || !v2Entries[backup.DBFileName] || !v2Entries[backup.ManifestFileName] || !v2Entries[backup.ArtworkDirName] || v2Entries["library"] {
		t.Fatalf("v2 entries = %+v, want db, manifest and artwork-cache only", v2Entries)
	}
	v2Manifest := pairedWindowManifest(t, v2Archive)
	if v2Manifest.Format != backup.ArchiveFormatName || v2Manifest.Library != nil {
		t.Fatalf("v2 manifest = %+v, want catalog-only without library", v2Manifest)
	}
	if v2Manifest.Artwork == nil || len(v2Manifest.Artwork.Files) != 1 || v2Manifest.Artwork.Files[0].Name != fix.coverRef {
		t.Fatalf("v2 artwork manifest = %+v, want selected cover %s", v2Manifest.Artwork, fix.coverRef)
	}
	pairedWindowNoVerifiedMarker(t, v2Dest)

	// v3 must refuse a shared-lock holder and publish no archive or marker.
	busyDest := filepath.Join(t.TempDir(), "busy-backups")
	code, env, stderr = pairedWindowCLI(t,
		"backup", "create", "--state-dir", fix.state, "--library-root", fix.root, "--with-library",
		"--dest", busyDest, "--name", "window")
	if code != cli.ExitLocked || env.OK || env.Error == nil || env.Error.Code != string(app.ErrLocked) {
		t.Fatalf("v3 backup under open MCP handle: exit=%d env=%+v stderr=%q, want locked", code, env, stderr)
	}
	if _, err := os.Lstat(filepath.Join(busyDest, "window")); !os.IsNotExist(err) {
		t.Fatalf("busy source published a final archive: %v", err)
	}
	pairedWindowNoVerifiedMarker(t, busyDest)
	if entries, err := os.ReadDir(busyDest); err == nil && len(entries) != 0 {
		t.Fatalf("busy source left archive artifacts: %v", entries)
	} else if err != nil && !os.IsNotExist(err) {
		t.Fatalf("read busy destination: %v", err)
	}

	// Close the MCP process before the paired capture window.
	mcpHandle.close()

	// An inconsistent source (one referenced chapter blob missing) fails
	// capture and gets neither a final archive nor a verified marker. Put the
	// exact bytes back so the subsequent fresh capture is valid.
	brokenDest := filepath.Join(t.TempDir(), "broken-backups")
	oldBlob := filepath.Join(fix.root, pairedWindowBlobRel(fix.oldText))
	oldBytes, err := os.ReadFile(oldBlob)
	if err != nil {
		t.Fatalf("read prior revision blob: %v", err)
	}
	if err := os.Remove(oldBlob); err != nil {
		t.Fatalf("remove prior revision blob: %v", err)
	}
	code, env, stderr = pairedWindowCLI(t,
		"backup", "create", "--state-dir", fix.state, "--library-root", fix.root, "--with-library",
		"--dest", brokenDest, "--name", "window")
	if code == cli.ExitOK || env.OK || env.Error == nil {
		t.Fatalf("inconsistent source backup: exit=%d env=%+v stderr=%q, want failure", code, env, stderr)
	}
	if _, err := os.Lstat(filepath.Join(brokenDest, "window")); !os.IsNotExist(err) {
		t.Fatalf("inconsistent source published a final archive: %v", err)
	}
	pairedWindowNoVerifiedMarker(t, brokenDest)
	if entries, err := os.ReadDir(brokenDest); err == nil {
		for _, entry := range entries {
			if entry.Name() != ".media-core-archive.lock" {
				t.Fatalf("inconsistent source left archive or staging artifact %q", entry.Name())
			}
		}
	} else if !os.IsNotExist(err) {
		t.Fatalf("read broken destination: %v", err)
	}
	if err := os.WriteFile(oldBlob, oldBytes, 0o600); err != nil {
		t.Fatalf("restore prior revision blob: %v", err)
	}

	// Fresh complete v3 capture after the shared handle is closed.
	dest := filepath.Join(t.TempDir(), "backups")
	code, env, stderr = pairedWindowCLI(t,
		"backup", "create", "--state-dir", fix.state, "--library-root", fix.root, "--with-library",
		"--dest", dest, "--name", "window")
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("fresh v3 backup: exit=%d env=%+v stderr=%q", code, env, stderr)
	}
	data := pairedWindowDecode[pairedWindowBackupData](t, env)
	archive := filepath.Join(dest, "window")
	if data.Archive != archive || data.Format != backup.PairedFormatName || data.Schema != fix.schema || data.DB.Name != backup.DBFileName {
		t.Fatalf("v3 backup data = %+v, want %s at %s", data, backup.PairedFormatName, archive)
	}
	manifest := pairedWindowManifest(t, archive)
	if manifest.Format != backup.PairedFormatName || manifest.Schema != fix.schema || manifest.Library == nil || manifest.Artwork == nil {
		t.Fatalf("v3 manifest = %+v, want complete paired format", manifest)
	}
	dbHash := pairedWindowHashFile(t, filepath.Join(archive, backup.DBFileName))
	if manifest.DB.SHA256 != dbHash || data.DB.SHA256 != dbHash {
		t.Fatalf("db digest manifest=%s data=%s file=%s", manifest.DB.SHA256, data.DB.SHA256, dbHash)
	}
	dbInfo, err := os.Stat(filepath.Join(archive, backup.DBFileName))
	if err != nil || manifest.DB.Size != dbInfo.Size() || data.DB.Size != dbInfo.Size() {
		t.Fatalf("db size manifest=%d data=%d stat=%v err=%v", manifest.DB.Size, data.DB.Size, dbInfo, err)
	}
	entries := pairedWindowArchiveEntries(t, archive)
	if len(entries) != 4 || !entries[backup.DBFileName] || !entries[backup.ManifestFileName] ||
		!entries[backup.ArtworkDirName] || !entries["library"] {
		t.Fatalf("v3 entries = %+v, want db, manifest, artwork-cache and library", entries)
	}
	if entries["private.env"] {
		t.Fatal("v3 archive leaked a state file")
	}

	// Manifest row counts match the source database tables bound by its digest.
	for table, want := range fix.rows {
		if got := manifest.Library.Rows[table]; got != want {
			t.Fatalf("manifest library rows[%s] = %d, want %d", table, got, want)
		}
	}

	// Every manifest library file matches staged bytes, size and hash.
	manifestFiles := map[string]backup.ContentFile{}
	for _, file := range manifest.Library.Files {
		if _, dup := manifestFiles[file.Name]; dup {
			t.Fatalf("duplicate manifest library file %q", file.Name)
		}
		path := filepath.Join(archive, "library", file.Name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() != file.Size {
			t.Fatalf("manifest library file %q: info=%v err=%v", file.Name, info, err)
		}
		if digest := pairedWindowHashFile(t, path); digest != file.SHA256 {
			t.Fatalf("manifest library file %q digest=%s, want %s", file.Name, digest, file.SHA256)
		}
		manifestFiles[file.Name] = file
	}
	dirs := map[string]bool{}
	for _, dir := range manifest.Library.Directories {
		dirs[dir] = true
	}
	for _, wantDir := range []string{"sources", "translations", "blobs", "inbox", "inbox/empty-window"} {
		if !dirs[wantDir] {
			t.Fatalf("manifest library directories missing %q in %v", wantDir, manifest.Library.Directories)
		}
	}

	// Selected chapter/translation hashes are content-addressed and their
	// archive bytes match the synthetic fixture texts exactly.
	for label, body := range map[string]string{
		"prior": fix.oldText, "current": fix.newText, "english": fix.englishText,
		"translation-draft": fix.translationDraft, "translation-final": fix.translationFinal,
	} {
		rel := pairedWindowBlobRel(body)
		file, ok := manifestFiles[rel]
		if !ok {
			t.Fatalf("manifest missing %s blob %s", label, rel)
		}
		if file.SHA256 != library.SHA256([]byte(body)) || file.Size != int64(len(body)) {
			t.Fatalf("manifest %s blob = %+v, want digest %s size %d", label, file, library.SHA256([]byte(body)), len(body))
		}
		raw, err := os.ReadFile(filepath.Join(archive, "library", rel))
		if err != nil || string(raw) != body {
			t.Fatalf("archive %s blob bytes = %q err=%v, want %q", label, raw, err, body)
		}
	}
	for _, rel := range []string{
		"sources/narou/n1234a/current",
		"sources/narou/n1234a/revisions/" + fix.oldRevision + "/inventory.json",
		"sources/narou/n1234a/revisions/" + fix.currentRevision + "/inventory.json",
		"sources/local/en5678b/current",
		"sources/local/en5678b/revisions/" + fix.englishRevision + "/inventory.json",
		"translations/" + fix.editionID + "/" + fix.translationID + "/translation.json",
	} {
		if _, ok := manifestFiles[rel]; !ok {
			t.Fatalf("manifest missing source/translation inventory %s", rel)
		}
	}

	// Active cover provenance and bytes travel in the v3 archive.
	if len(manifest.Artwork.Files) != 1 || manifest.Artwork.Files[0].Name != fix.coverRef ||
		manifest.Artwork.Files[0].Size != int64(len(fix.coverBytes)) ||
		manifest.Artwork.Files[0].SHA256 != library.SHA256(fix.coverBytes) {
		t.Fatalf("v3 artwork manifest = %+v, want cover %s", manifest.Artwork, fix.coverRef)
	}
	archivedCover, err := os.ReadFile(filepath.Join(archive, backup.ArtworkDirName, fix.coverRef))
	if err != nil || !bytes.Equal(archivedCover, fix.coverBytes) {
		t.Fatalf("archived cover bytes differ: err=%v", err)
	}

	// Move the original roots offline: staging must use only the archive and
	// publish a new independent destination.
	for _, name := range []string{fix.state, fix.root} {
		if err := os.Rename(name, name+".offline"); err != nil {
			t.Fatalf("move original root %s offline: %v", name, err)
		}
	}
	stageParent := t.TempDir()
	target := filepath.Join(stageParent, "recovery")
	code, env, stderr = pairedWindowCLI(t, "restore", archive, "--stage-pair", target)
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("stage pair: exit=%d env=%+v stderr=%q", code, env, stderr)
	}
	staged := pairedWindowDecode[pairedWindowStageData](t, env)
	if staged.Status != "staged" || staged.DispatchStarted == nil || *staged.DispatchStarted ||
		staged.StateDir != filepath.Join(target, "state") || staged.LibraryRoot != filepath.Join(target, "library") ||
		staged.Schema != fix.schema || staged.DB.SHA256 != manifest.DB.SHA256 || staged.DB.Size != manifest.DB.Size {
		t.Fatalf("stage pair response = %+v, want offline staged pair with matching DB", staged)
	}
	if parentEntries, err := os.ReadDir(stageParent); err != nil || len(parentEntries) != 1 || parentEntries[0].Name() != "recovery" {
		t.Fatalf("staging debris in parent: %v err=%v", parentEntries, err)
	}

	if got := pairedWindowHashFile(t, filepath.Join(staged.StateDir, backup.DBFileName)); got != manifest.DB.SHA256 {
		t.Fatalf("staged DB digest = %s, want %s", got, manifest.DB.SHA256)
	}
	destDB, err := store.Open(staged.StateDir)
	if err != nil {
		t.Fatalf("open staged state: %v", err)
	}
	defer destDB.Close()
	if got := pairedWindowDBSignatures(t, destDB.DB()); !reflect.DeepEqual(got, fix.signatures) {
		t.Fatalf("restored database rows differ from fixture:\ngot:  %+v\nwant: %+v", got, fix.signatures)
	}
	assertRestoredFixture(t, app.NewService(destDB), fix.ids, 5)

	restoredCover, err := destDB.ArtworkByID(ctx, fix.coverID)
	if err != nil || restoredCover.LocalRef != fix.coverRef || !restoredCover.SelectedByUser ||
		restoredCover.Provider != "kitsu" || restoredCover.ExternalID != "1" || restoredCover.WorkID != fix.ids.w1 {
		t.Fatalf("restored cover row = %+v err=%v", restoredCover, err)
	}
	restoredCoverBytes, err := os.ReadFile(filepath.Join(staged.StateDir, backup.ArtworkDirName, fix.coverRef))
	if err != nil || !bytes.Equal(restoredCoverBytes, fix.coverBytes) {
		t.Fatalf("restored cover bytes differ: err=%v", err)
	}

	restoredLibrary, err := library.New(destDB.DB(), staged.LibraryRoot)
	if err != nil {
		t.Fatalf("open restored library: %v", err)
	}
	jaSource, err := restoredLibrary.Source(ctx, "narou", "n1234a")
	if err != nil || jaSource.CurrentRevision != fix.currentRevision || jaSource.Language != "ja" {
		t.Fatalf("restored Japanese source = %+v err=%v, want current %s", jaSource, err, fix.currentRevision)
	}
	enSource, err := restoredLibrary.Source(ctx, "local", "en5678b")
	if err != nil || enSource.CurrentRevision != fix.englishRevision || enSource.Language != "en" {
		t.Fatalf("restored English source = %+v err=%v, want current %s", enSource, err, fix.englishRevision)
	}
	for revision, want := range map[string]string{
		fix.oldRevision: fix.oldText, fix.currentRevision: fix.newText,
	} {
		raw, _, err := restoredLibrary.ReadChapter(ctx, "narou", "n1234a", revision, 1)
		if err != nil || string(raw) != want {
			t.Fatalf("restored revision %s = %q err=%v, want %q", revision, raw, err, want)
		}
	}
	if raw, _, err := restoredLibrary.ReadChapter(ctx, "local", "en5678b", fix.englishRevision, 1); err != nil || string(raw) != fix.englishText {
		t.Fatalf("restored English chapter = %q err=%v", raw, err)
	}
	translated, chapter, err := restoredLibrary.ReadTranslationChapter(ctx, fix.editionID, fix.translationID, 1)
	if err != nil || string(translated) != fix.translationFinal || chapter.SourceSHA256 != library.SHA256([]byte(fix.newText)) {
		t.Fatalf("restored edited translation = %q %+v err=%v", translated, chapter, err)
	}
	emptyDir := filepath.Join(staged.LibraryRoot, "inbox", "empty-window")
	if entries, err := os.ReadDir(emptyDir); err != nil || len(entries) != 0 {
		t.Fatalf("restored empty directory %s: entries=%v err=%v", emptyDir, entries, err)
	}
	for _, name := range []string{fix.state, fix.root} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("staging recreated original path %s: %v", name, err)
		}
	}
}

// TestPairedWindowCorruptArchiveAndOccupiedTarget exercises the failure
// boundaries while one MCP process stays open: a corrupted blob in a scratch
// archive cannot be staged, a pre-existing destination is refused, and every
// input (original archive, source state, occupied target and live MCP handle)
// stays preserved.
func TestPairedWindowCorruptArchiveAndOccupiedTarget(t *testing.T) {
	fix := pairedWindowSeed(t)

	dest := filepath.Join(t.TempDir(), "backups")
	code, env, stderr := pairedWindowCLI(t,
		"backup", "create", "--state-dir", fix.state, "--library-root", fix.root, "--with-library",
		"--dest", dest, "--name", "window")
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("fresh v3 backup: exit=%d env=%+v stderr=%q", code, env, stderr)
	}
	archive := filepath.Join(dest, "window")
	archiveBefore := pairedWindowTreeDigest(t, archive)

	// Keep one MCP process open throughout the failure attempts. The source
	// library tree and database file are inputs that must stay untouched.
	mcpHandle := pairedWindowOpenMCP(t, fix.state)
	mcpHandle.searchLibraryOK(t)
	rootBefore := pairedWindowTreeDigest(t, fix.root)
	sourceDBBefore := pairedWindowHashFile(t, filepath.Join(fix.state, store.DBFileName))

	// Scratch copy with one selected chapter blob corrupted at the same size.
	scratchParent := t.TempDir()
	scratch := filepath.Join(scratchParent, "scratch-archive")
	pairedWindowCopyTree(t, archive, scratch)
	blobRel := pairedWindowBlobRel(fix.newText)
	blobPath := filepath.Join(scratch, "library", blobRel)
	corrupt, err := os.ReadFile(blobPath)
	if err != nil {
		t.Fatalf("read scratch blob: %v", err)
	}
	corrupt[len(corrupt)/2] ^= 0xff
	if err := os.WriteFile(blobPath, corrupt, 0o600); err != nil {
		t.Fatalf("corrupt scratch blob: %v", err)
	}

	// Corrupt archive to an absent destination fails validation, leaves no
	// destination or staging debris, and preserves the original archive.
	corruptParent := t.TempDir()
	corruptTarget := filepath.Join(corruptParent, "corrupt-target")
	code, env, stderr = pairedWindowCLI(t, "restore", scratch, "--stage-pair", corruptTarget)
	if code != cli.ExitUsage || env.OK || env.Error == nil || env.Error.Code != string(app.ErrInvalidArgument) {
		t.Fatalf("corrupt stage pair: exit=%d env=%+v stderr=%q, want invalid_argument", code, env, stderr)
	}
	if _, err := os.Lstat(corruptTarget); !os.IsNotExist(err) {
		t.Fatalf("corrupt archive published a target: %v", err)
	}
	if entries, err := os.ReadDir(corruptParent); err != nil || len(entries) != 0 {
		t.Fatalf("corrupt stage left debris: %v err=%v", entries, err)
	}
	if got := pairedWindowTreeDigest(t, archive); got != archiveBefore {
		t.Fatalf("original archive changed after corrupt failure: %s != %s", got, archiveBefore)
	}
	if got := pairedWindowTreeDigest(t, fix.root); got != rootBefore {
		t.Fatalf("source library changed after corrupt failure: %s != %s", got, rootBefore)
	}
	if got := pairedWindowHashFile(t, filepath.Join(fix.state, store.DBFileName)); got != sourceDBBefore {
		t.Fatalf("source database changed after corrupt failure: %s != %s", got, sourceDBBefore)
	}
	mcpHandle.searchLibraryOK(t)

	// Stage the corrupt scratch archive onto an already present directory:
	// conflict without touching the existing occupant.
	occupied := filepath.Join(t.TempDir(), "occupied")
	if err := os.MkdirAll(occupied, 0o700); err != nil {
		t.Fatalf("create occupied target: %v", err)
	}
	sentinel := filepath.Join(occupied, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("preserve me\n"), 0o600); err != nil {
		t.Fatalf("write occupied sentinel: %v", err)
	}
	occupiedBefore := pairedWindowTreeDigest(t, occupied)
	code, env, stderr = pairedWindowCLI(t, "restore", scratch, "--stage-pair", occupied)
	if code != 2 || env.OK || env.Error == nil || env.Error.Code != string(app.ErrConflict) {
		t.Fatalf("corrupt stage onto occupied: exit=%d env=%+v stderr=%q, want conflict", code, env, stderr)
	}
	if got := pairedWindowTreeDigest(t, occupied); got != occupiedBefore {
		t.Fatalf("occupied target changed after corrupt staging refusal: %s != %s", got, occupiedBefore)
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("occupied sentinel disappeared: %v", err)
	}
	mcpHandle.searchLibraryOK(t)

	// A valid archive is also refused on an already present destination and
	// leaves the occupant and original archive byte-identical.
	code, env, stderr = pairedWindowCLI(t, "restore", archive, "--stage-pair", occupied)
	if code != 2 || env.OK || env.Error == nil || env.Error.Code != string(app.ErrConflict) {
		t.Fatalf("valid stage onto occupied: exit=%d env=%+v stderr=%q, want conflict", code, env, stderr)
	}
	if got := pairedWindowTreeDigest(t, occupied); got != occupiedBefore {
		t.Fatalf("occupied target changed after second refusal: %s != %s", got, occupiedBefore)
	}
	if got := pairedWindowTreeDigest(t, archive); got != archiveBefore {
		t.Fatalf("original archive changed after occupied refusals: %s != %s", got, archiveBefore)
	}
	if got := pairedWindowTreeDigest(t, fix.root); got != rootBefore {
		t.Fatalf("source library changed after occupied refusals: %s != %s", got, rootBefore)
	}
	if got := pairedWindowHashFile(t, filepath.Join(fix.state, store.DBFileName)); got != sourceDBBefore {
		t.Fatalf("source database changed after occupied refusals: %s != %s", got, sourceDBBefore)
	}
	mcpHandle.searchLibraryOK(t)

	// Closing the MCP handle and staging the untouched original to a fresh
	// destination proves the failures did not damage the valid archive.
	mcpHandle.close()
	freshParent := t.TempDir()
	fresh := filepath.Join(freshParent, "fresh")
	code, env, stderr = pairedWindowCLI(t, "restore", archive, "--stage-pair", fresh)
	if code != cli.ExitOK || !env.OK || env.Error != nil {
		t.Fatalf("stage untouched archive after failures: exit=%d env=%+v stderr=%q", code, env, stderr)
	}
	staged := pairedWindowDecode[pairedWindowStageData](t, env)
	if staged.Status != "staged" || staged.LibraryRoot != filepath.Join(fresh, "library") {
		t.Fatalf("fresh staged response = %+v", staged)
	}
	if got := pairedWindowTreeDigest(t, archive); got != archiveBefore {
		t.Fatalf("original archive changed after successful staging: %s != %s", got, archiveBefore)
	}
	if got := pairedWindowTreeDigest(t, fix.root); got != rootBefore {
		t.Fatalf("source library changed after successful staging: %s != %s", got, rootBefore)
	}
	if got := pairedWindowHashFile(t, filepath.Join(fix.state, store.DBFileName)); got != sourceDBBefore {
		t.Fatalf("source database changed after successful staging: %s != %s", got, sourceDBBefore)
	}
	if entries, err := os.ReadDir(freshParent); err != nil || len(entries) != 1 || entries[0].Name() != "fresh" {
		t.Fatalf("fresh stage parent debris: %v err=%v", entries, err)
	}
}
