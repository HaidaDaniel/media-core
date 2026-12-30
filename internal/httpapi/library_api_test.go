package httpapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func startLibraryServer(t *testing.T) (*Server, *app.Service, *store.Database) {
	t.Helper()
	srv, svc, db, _ := startLibraryServerMode(t, false)
	return srv, svc, db
}

// startLibraryServerMode is startLibraryServer with an explicit assets
// choice, so one test matrix can pin both production shapes: the
// asset-less table and the production table with the SPA attached. It
// also returns the owner secret for browser-session logins.
func startLibraryServerMode(t *testing.T, withAssets bool) (*Server, *app.Service, *store.Database, string) {
	t.Helper()
	base := t.TempDir()
	state := filepath.Join(base, "state")
	root := filepath.Join(base, "library")
	if err := os.MkdirAll(state, 0o700); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	secret, err := GenerateOwnerSecret(state)
	if err != nil {
		t.Fatalf("generate owner secret: %v", err)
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
	t.Cleanup(func() { _ = db.Close() })
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatalf("library.New: %v", err)
	}
	engine := acquisition.New(lib, acquisition.Config{})
	svc := app.NewService(db, app.WithLibraryRoot(root), app.WithAcquisitionEngine(engine))
	srv, err := New(&config.Config{StateDir: state, ListenAddr: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv.WithCatalog(svc)
	if withAssets {
		srv.WithAssets(synthAssets)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	var addr net.Addr
	for addr == nil {
		select {
		case err := <-done:
			t.Fatalf("Serve exited early: %v", err)
		case <-time.After(5 * time.Millisecond):
			addr = srv.Addr()
		}
	}
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return srv, svc, db, secret
}

func createKey(t *testing.T, svc *app.Service, scopes ...string) string {
	t.Helper()
	secret, err := svc.CreateAPIKey(context.Background(), "test-"+strings.Join(scopes, "-"), scopes)
	if err != nil {
		t.Fatalf("create api key: %v", err)
	}
	return secret.Key
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func seedContent(t *testing.T, svc *app.Service, requestID, sourceID string, chapters map[int]string) (workID, editionID string, revisionID string) {
	t.Helper()
	workID, editionPtr := seedWork(t, svc, requestID, []store.TitleInput{titleInput("Content "+requestID, domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	if editionPtr == nil {
		t.Fatal("seed content: no edition")
	}
	editionID = *editionPtr
	if _, err := svc.BindLibrarySource(context.Background(), app.BindSourceRequest{
		Provider: "narou", SourceID: sourceID, EditionID: editionID, Language: "ja", Title: "作品",
	}); err != nil {
		t.Fatalf("bind source: %v", err)
	}
	res, err := svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{
		Provider: "narou", SourceID: sourceID, Language: "ja", Title: "作品",
		Chapters: publishChapters(chapters),
	})
	if err != nil {
		t.Fatalf("publish revision: %v", err)
	}
	return workID, editionID, res.RevisionID
}

func publishChapters(chapters map[int]string) []app.PublishChapter {
	out := make([]app.PublishChapter, 0, len(chapters))
	for number, text := range chapters {
		out = append(out, app.PublishChapter{
			Number: number, Filename: library.CanonicalFileName(number),
			SourceSHA256: library.SHA256([]byte(text)), Text: text,
		})
	}
	return out
}

func rawLibraryGet(t *testing.T, srv *Server, path, token string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://"+srv.Addr().String()+path, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

func TestLibraryAPIAuthMatrix(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	workID, _, _ := seedContent(t, svc, "auth", "nauth", map[int]string{1: "a\n"})
	readKey := createKey(t, svc, store.ScopeLibraryRead)
	writeKey := createKey(t, svc, store.ScopeLibraryWrite)
	downloadKey := createKey(t, svc, store.ScopeDownloaderWrite)
	revokedSecret, err := svc.CreateAPIKey(context.Background(), "revoked", []string{store.ScopeLibraryRead})
	if err != nil {
		t.Fatalf("create revoked key: %v", err)
	}
	if _, err := svc.RevokeAPIKey(context.Background(), revokedSecret.ID); err != nil {
		t.Fatalf("revoke key: %v", err)
	}

	readPath := "/api/v1/library/works/" + workID
	for name, token := range map[string]string{
		"missing": "",
		"invalid": "mc_not-a-real-key",
		"revoked": revokedSecret.Key,
	} {
		resp, raw := doJSON(t, srv, http.MethodGet, readPath, bearer(token), nil)
		expectFailure(t, resp, raw, http.StatusUnauthorized, string(app.ErrUnauthorized))
		_ = name
	}
	// Wrong scope is forbidden, not unauthorized.
	resp, raw := doJSON(t, srv, http.MethodGet, readPath, bearer(writeKey), nil)
	expectFailure(t, resp, raw, http.StatusForbidden, string(app.ErrForbidden))
	resp, raw = doJSON(t, srv, http.MethodGet, readPath, bearer(downloadKey), nil)
	expectFailure(t, resp, raw, http.StatusForbidden, string(app.ErrForbidden))

	// A read key cannot bind a source.
	bindBody := app.BindSourceRequest{Provider: "narou", SourceID: "nauth2", EditionID: workID, Language: "ja", Title: "t"}
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/sources", bearer(readKey), bindBody)
	expectFailure(t, resp, raw, http.StatusForbidden, string(app.ErrForbidden))

	// The matching scopes succeed.
	resp, raw = doJSON(t, srv, http.MethodGet, readPath, bearer(readKey), nil)
	expectSuccess(t, resp, raw)

	var audits int
	if err := db.DB().QueryRow(`SELECT COUNT(*) FROM api_audit`).Scan(&audits); err != nil {
		t.Fatalf("count audits: %v", err)
	}
	if audits < 6 {
		t.Fatalf("audit rows = %d, want at least 6", audits)
	}
}

func TestLibraryAPIRevisionPublishReadAndCAS(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	readKey := createKey(t, svc, store.ScopeLibraryRead)
	workID, editionID, _ := seedContent(t, svc, "rev", "nrev", map[int]string{1: "one\n", 2: "two\n"})
	_ = workID

	// Read the source summary and the chapter bytes with the content hash.
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library/sources/narou/nrev", bearer(readKey), nil)
	data := expectSuccess(t, resp, raw)
	if data["current_inventory"] == nil {
		t.Fatalf("source summary missing inventory: %v", data)
	}
	rev, rawRev := doJSON(t, srv, http.MethodGet, "/api/v1/library/sources/narou/nrev/revisions", bearer(readKey), nil)
	revData := expectSuccess(t, rev, rawRev)
	if got := len(revData["revisions"].([]any)); got != 1 {
		t.Fatalf("revision count = %d, want 1", got)
	}
	revisionID := revData["revisions"].([]any)[0].(map[string]any)["revision_id"].(string)
	resp, raw = rawLibraryGet(t, srv, "/api/v1/library/sources/narou/nrev/revisions/"+revisionID+"/chapters/2", readKey)
	if resp.StatusCode != http.StatusOK || string(raw) != "two\n" {
		t.Fatalf("chapter = %d %q, want 200 %q", resp.StatusCode, raw, "two\n")
	}
	if got := resp.Header.Get("X-Content-SHA256"); got != library.SHA256([]byte("two\n")) {
		t.Fatalf("X-Content-SHA256 = %q", got)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("chapter content type = %q", ct)
	}

	// Duplicate publication is idempotent.
	dup, err := svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nrev", Language: "ja", Title: "作品",
		Chapters: publishChapters(map[int]string{1: "one\n", 2: "two\n"}),
	})
	if err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	if dup.Status != "already_present" {
		t.Fatalf("duplicate status = %q, want already_present", dup.Status)
	}

	// Advance the source with a matching compare-and-swap base, then retry
	// the old base: only the first publication may win.
	advanced := revisionID
	next, err := svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nrev", Language: "ja", Title: "作品",
		ExpectedCurrentRevision: &advanced,
		Chapters:                publishChapters(map[int]string{1: "one\n", 2: "two\n", 4: "four\n"}),
	})
	if err != nil {
		t.Fatalf("advance revision: %v", err)
	}
	_, err = svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nrev", Language: "ja", Title: "作品",
		ExpectedCurrentRevision: &advanced,
		Chapters:                publishChapters(map[int]string{1: "one\n", 2: "two\n", 5: "five\n"}),
	})
	if err == nil {
		t.Fatalf("stale base did not conflict (current=%s)", next.RevisionID)
	}
	var appErr *app.AppError
	if !errors.As(err, &appErr) || appErr.Code != app.ErrRevisionConflict {
		t.Fatalf("stale base error = %v, want revision_conflict", err)
	}
	_ = editionID
}

func TestLibraryAPITranslationLifecycleAndStaleSource(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	writeKey := createKey(t, svc, store.ScopeLibraryWrite, store.ScopeLibraryRead)
	readKey := createKey(t, svc, store.ScopeLibraryRead)
	_, editionID, revisionID := seedContent(t, svc, "tr", "ntr", map[int]string{1: "源1\n", 2: "源2\n"})

	// Create is idempotent.
	createBody := app.CreateTranslationRequest{Language: "ru", SourceID: "", SourceRevision: revisionID, TranslatorRunID: "run-1"}
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations", bearer(writeKey), createBody)
	data := expectSuccess(t, resp, raw)
	versionID := data["id"].(string)
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations", bearer(writeKey), createBody)
	data = expectSuccess(t, resp, raw)
	if data["id"].(string) != versionID {
		t.Fatalf("duplicate create returned a different version")
	}

	put := func(number int, text, sha string) {
		t.Helper()
		body := app.PutTranslationChapterRequest{SourceSHA256: sha, Text: text}
		resp, raw := doJSON(t, srv, http.MethodPut, "/api/v1/library/editions/"+editionID+"/translations/"+versionID+"/chapters/"+strconv.Itoa(number), bearer(writeKey), body)
		expectSuccess(t, resp, raw)
	}
	put(1, "перевод 1\n", library.SHA256([]byte("源1\n")))
	put(2, "перевод 2\n", library.SHA256([]byte("源2\n")))

	resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library/editions/"+editionID+"/translation-progress", bearer(readKey), nil)
	progress := expectSuccess(t, resp, raw)
	if progress["translated"].(float64) != 2 || progress["total"].(float64) != 2 {
		t.Fatalf("progress = %v, want 2/2", progress)
	}

	// Finalize is idempotent.
	for i := 0; i < 2; i++ {
		resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations/"+versionID+"/finalize", bearer(writeKey), nil)
		data = expectSuccess(t, resp, raw)
		if data["status"].(string) != "approved" {
			t.Fatalf("finalize status = %v", data["status"])
		}
	}

	// A late writer must not replace the bytes exposed by approval.
	resp, raw = doJSON(t, srv, http.MethodPut, "/api/v1/library/editions/"+editionID+"/translations/"+versionID+"/chapters/1", bearer(writeKey), app.PutTranslationChapterRequest{Text: "late"})
	expectFailure(t, resp, raw, http.StatusConflict, string(app.ErrConflict))

	// Read translated chapter bytes.
	resp, raw = rawLibraryGet(t, srv, "/api/v1/library/editions/"+editionID+"/translations/"+versionID+"/chapters/1", readKey)
	if resp.StatusCode != http.StatusOK || string(raw) != "перевод 1\n" {
		t.Fatalf("translated chapter = %d %q", resp.StatusCode, raw)
	}

	// A source advance makes an old translation write stale.
	base := revisionID
	_, err := svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{
		Provider: "narou", SourceID: "ntr", Language: "ja", Title: "作品",
		ExpectedCurrentRevision: &base,
		Chapters:                publishChapters(map[int]string{1: "源1 改\n", 2: "源2\n"}),
	})
	if err != nil {
		t.Fatalf("advance source: %v", err)
	}
	secondBody := app.CreateTranslationRequest{Language: "ru", SourceRevision: revisionID, TranslatorRunID: "run-2"}
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations", bearer(writeKey), secondBody)
	data = expectSuccess(t, resp, raw)
	staleVersion := data["id"].(string)
	body := app.PutTranslationChapterRequest{SourceSHA256: library.SHA256([]byte("源1\n")), Text: "старый\n"}
	resp, raw = doJSON(t, srv, http.MethodPut, "/api/v1/library/editions/"+editionID+"/translations/"+staleVersion+"/chapters/1", bearer(writeKey), body)
	expectFailure(t, resp, raw, http.StatusConflict, string(app.ErrRevisionConflict))
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations/"+staleVersion+"/finalize", bearer(writeKey), nil)
	expectFailure(t, resp, raw, http.StatusConflict, string(app.ErrRevisionConflict))
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/editions/"+editionID+"/translations/"+versionID+"/finalize", bearer(writeKey), nil)
	if expectSuccess(t, resp, raw)["status"] != "approved" {
		t.Fatal("approval replay changed")
	}
}

func TestLibraryAPIPathContainment(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	readKey := createKey(t, svc, store.ScopeLibraryRead)
	for _, path := range []string{
		"/api/v1/library/sources/%2e%2e/n/etc",
		"/api/v1/library/sources/narou/%2e%2e",
		"/api/v1/library/sources/narou/n/chapters/0",
	} {
		resp, raw := doJSON(t, srv, http.MethodGet, path, bearer(readKey), nil)
		if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s: status = %d, want 400 or 404 (body %s)", path, resp.StatusCode, raw)
		}
		env := decodeEnvelope(t, raw)
		if env.OK {
			t.Fatalf("%s: unexpected success", path)
		}
	}
	// The unsafe identity surfaces the dedicated unsafe_path code.
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library/sources/%2e%2e/n", bearer(readKey), nil)
	expectFailure(t, resp, raw, http.StatusBadRequest, string(app.ErrUnsafePath))
}

func TestLibraryAPIDownloadJobs(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	downloadKey := createKey(t, svc, store.ScopeDownloaderWrite)
	_, _, _ = seedContent(t, svc, "job", "njob", map[int]string{1: "one\n", 2: "two\n"})

	create := app.CreateDownloadJobRequest{Provider: "narou", SourceID: "njob", MissingChapters: []int{2, 1, 2}}
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs", bearer(downloadKey), create)
	job := expectSuccess(t, resp, raw)
	jobID := job["id"].(string)
	if got := job["missing_chapters"].([]any); len(got) != 2 {
		t.Fatalf("missing chapters = %v, want two unique", got)
	}
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs", bearer(downloadKey), create)
	again := expectSuccess(t, resp, raw)
	if again["id"].(string) != jobID {
		t.Fatalf("duplicate job create returned a different id")
	}

	// Arbitrary command fields are rejected by the strict decoder.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs", bearer(downloadKey), map[string]any{
		"provider": "narou", "source_id": "njob", "missing_chapters": []int{2}, "command": "rm -rf /",
	})
	expectFailure(t, resp, raw, http.StatusBadRequest, string(app.ErrInvalidArgument))

	result := app.SubmitDownloadResultRequest{
		Status: "completed",
		Chapters: []app.DownloadChapterInput{
			{Number: 1, Text: "one\n"},
			{Number: 2, Text: "two\n"},
		},
	}
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs/"+jobID+"/result", bearer(downloadKey), result)
	done := expectSuccess(t, resp, raw)
	if done["status"].(string) != "completed" {
		t.Fatalf("job status = %v, want completed", done["status"])
	}
	// Identical result replay is idempotent; a different one conflicts.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs/"+jobID+"/result", bearer(downloadKey), result)
	expectSuccess(t, resp, raw)
	result.Chapters[0].Text = "different\n"
	result.Chapters[0].SourceSHA256 = library.SHA256([]byte("different\n"))
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs/"+jobID+"/result", bearer(downloadKey), result)
	expectFailure(t, resp, raw, http.StatusConflict, string(app.ErrConflict))
}

func TestLibraryAPIRejectsMalformedAndOversizedBodies(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	key := createKey(t, svc, store.ScopeLibraryWrite)
	post := func(body string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, "http://"+srv.Addr().String()+"/api/v1/library/sources", strings.NewReader(body))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://"+srv.Addr().String())
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		return resp, raw
	}

	resp, raw := post("{")
	expectFailure(t, resp, raw, http.StatusBadRequest, string(app.ErrInvalidArgument))

	resp, raw = post(strings.Repeat("x", MaxLibraryRequestBody+1))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversized status = %d, want 400 (body %.120s)", resp.StatusCode, raw)
	}
	env := decodeEnvelope(t, raw)
	if env.OK || env.Error == nil || env.Error.Code != string(app.ErrInvalidArgument) {
		t.Fatalf("oversized envelope = %+v", env)
	}
}

func TestLibraryAPIWritesDoNotRequireBrowserOrigin(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	_, editionID, _ := seedContent(t, svc, "origin", "norig", map[int]string{1: "a\n"})
	key := createKey(t, svc, store.ScopeLibraryWrite)
	body := `{"provider":"narou","source_id":"norigin","edition_id":"` + editionID + `","language":"ja","title":"t"}`

	post := func(token string) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, "http://"+srv.Addr().String()+"/api/v1/library/sources", strings.NewReader(body))
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		return resp, raw
	}

	resp, raw := post("")
	expectFailure(t, resp, raw, http.StatusUnauthorized, string(app.ErrUnauthorized))
	resp, raw = post(key)
	expectSuccess(t, resp, raw)
}

func TestLibraryAPIAuditRecordsHandlerFailureOutcome(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	key := createKey(t, svc, store.ScopeLibraryRead)
	resp, raw := doJSON(t, srv, http.MethodGet, "/api/v1/library/works/missing-work", bearer(key), nil)
	expectFailure(t, resp, raw, http.StatusNotFound, string(app.ErrNotFound))
	var outcome string
	if err := db.DB().QueryRow(`SELECT outcome FROM api_audit WHERE path = '/api/v1/library/works/missing-work' ORDER BY recorded_at DESC LIMIT 1`).Scan(&outcome); err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if outcome != "error" {
		t.Fatalf("audit outcome = %q, want error", outcome)
	}
}

func TestLibraryBodyLimitSelection(t *testing.T) {
	cases := []struct {
		method, path string
		want         int64
	}{
		{http.MethodPost, "/api/v1/library/sources", MaxRequestBody},
		{http.MethodPost, "/api/v1/library/sources/narou/n1/revisions", MaxLibraryRequestBody},
		{http.MethodPut, "/api/v1/library/editions/e/translations/v/chapters/1", MaxLibraryRequestBody},
		{http.MethodPost, "/api/v1/library/download-jobs", MaxRequestBody},
		{http.MethodGet, "/api/v1/library/works/w", MaxRequestBody},
		{http.MethodPost, "/api/v1/works", MaxRequestBody},
	}
	for _, c := range cases {
		if got := libraryBodyLimit(c.method, c.path); got != c.want {
			t.Fatalf("libraryBodyLimit(%s %s) = %d, want %d", c.method, c.path, got, c.want)
		}
	}
}

func TestLibraryAPIAcquisitionPolicyAndBoundedUpload(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	writeKey := createKey(t, svc, store.ScopeLibraryWrite, store.ScopeLibraryRead, store.ScopeDownloaderWrite)
	_, _, _ = seedContent(t, svc, "acq", "nacq", map[int]string{1: "one\n"})

	// Per-source policy is explicit and readable.
	resp, raw := doJSON(t, srv, http.MethodPost, "/api/v1/library/acquisition/policies", bearer(writeKey), app.AcquisitionPolicyRequest{
		Provider: "narou", SourceID: "nacq", Mode: "automatic",
	})
	policy := expectSuccess(t, resp, raw)
	if policy["mode"].(string) != "automatic" {
		t.Fatalf("policy = %v", policy)
	}
	resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library/acquisition/policies/narou/nacq", bearer(writeKey), nil)
	expectSuccess(t, resp, raw)

	// Create a missing-only job, upload the bounded chapter, then complete.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs", bearer(writeKey), app.CreateDownloadJobRequest{
		Provider: "narou", SourceID: "nacq", MissingChapters: []int{2}, Trigger: "manual",
	})
	job := expectSuccess(t, resp, raw)
	jobID := job["id"].(string)
	requestHash := job["request_sha256"].(string)
	// A disabled adapter may not take an attempt or lock out the local path.
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs/"+jobID+"/run", bearer(writeKey), nil)
	expectFailure(t, resp, raw, http.StatusConflict, string(app.ErrNotReady))
	if !strings.Contains(string(raw), "downloader is not configured") {
		t.Fatal(string(raw))
	}
	if j, err := svc.LibraryDownloadJob(t.Context(), jobID); err != nil || j.Attempts != 0 || j.Status != "queued" {
		t.Fatal(j, err)
	}
	text := "two\n"
	hash := library.SHA256([]byte(text))

	req, err := http.NewRequest(http.MethodPut, "http://"+srv.Addr().String()+"/api/v1/library/download-jobs/"+jobID+"/chapters/2", strings.NewReader(text))
	if err != nil {
		t.Fatalf("upload request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+writeKey)
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("X-Content-SHA256", hash)
	resp2, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer resp2.Body.Close()
	raw2, _ := io.ReadAll(resp2.Body)
	upload := expectSuccess(t, resp2, raw2)
	if upload["sha256"].(string) != hash {
		t.Fatalf("upload hash = %v", upload)
	}

	manifest := map[string]any{
		"version": 1, "request_sha256": requestHash, "status": "complete",
		"source":     map[string]any{"provider": "narou", "id": "nacq", "url": "https://ncode.syosetu.com/nacq/1/"},
		"output_dir": "", "expected_chapters": []int{2}, "diagnostics": []string{},
		"chapters": []map[string]any{{"number": 2, "filename": "0002.txt", "sha256": hash}},
	}
	resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library/download-jobs/"+jobID+"/complete", bearer(writeKey), manifest)
	done := expectSuccess(t, resp, raw)
	if done["revision"] == "" {
		t.Fatalf("completion result = %v", done)
	}
	results, err := svc.LibrarySource(context.Background(), "narou", "nacq")
	if err != nil || results.Source.CurrentRevision == "" {
		t.Fatalf("source after upload = %+v %v", results, err)
	}
}

// TestLibraryAPIRegisteredWithAndWithoutAssets pins the corrective fix
// for the production route table (task 0103): the machine Library API is
// registered whenever the Library is enabled, whether or not Web UI
// assets are attached, and the browser-session/CSRF boundary stays
// separate from machine bearer authentication in both shapes. In assets
// mode the pre-fix table returned 404 for every machine route.
func TestLibraryAPIRegisteredWithAndWithoutAssets(t *testing.T) {
	for _, mode := range []struct {
		name       string
		withAssets bool
	}{
		{"without-assets", false},
		{"with-assets", true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			srv, svc, _, secret := startLibraryServerMode(t, mode.withAssets)
			workID, _, _ := seedContent(t, svc, "mode-"+mode.name, "nmode", map[int]string{1: "one\n", 2: "two\n"})
			readKey := createKey(t, svc, store.ScopeLibraryRead)
			writeKey := createKey(t, svc, store.ScopeLibraryWrite)
			cookie, csrf := login(t, srv, secret)

			machinePath := "/api/v1/library/works/" + workID

			// Machine bearer read succeeds in both modes (the regression).
			resp, raw := doJSON(t, srv, http.MethodGet, machinePath, bearer(readKey), nil)
			expectSuccess(t, resp, raw)

			// A valid key with the wrong scope is forbidden, not
			// unauthorized and never a 404, in both modes.
			resp, raw = doJSON(t, srv, http.MethodGet, machinePath, bearer(writeKey), nil)
			expectFailure(t, resp, raw, http.StatusForbidden, string(app.ErrForbidden))

			// No credential at all is unauthorized, never a 404.
			resp, raw = doJSON(t, srv, http.MethodGet, machinePath, nil, nil)
			expectFailure(t, resp, raw, http.StatusUnauthorized, string(app.ErrUnauthorized))

			// A browser session cookie alone does not authenticate the
			// machine namespace.
			resp, raw = doJSON(t, srv, http.MethodGet, machinePath, map[string]string{"Cookie": cookie.String()}, nil)
			expectFailure(t, resp, raw, http.StatusUnauthorized, string(app.ErrUnauthorized))

			// The browser read route works over the live session and
			// reports the configured library.
			resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/status", map[string]string{"Cookie": cookie.String()}, nil)
			status := expectSuccess(t, resp, raw)
			if status["configured"] != true {
				t.Fatalf("browser library status = %v, want configured", status)
			}

			// A bearer key alone does not authenticate the browser
			// namespace.
			resp, raw = doJSON(t, srv, http.MethodGet, "/api/v1/library-browser/status", bearer(readKey), nil)
			expectFailure(t, resp, raw, http.StatusUnauthorized, string(app.ErrUnauthorized))

			// A browser mutation requires the per-session CSRF token:
			// cookie only is forbidden, cookie + CSRF succeeds.
			jobBody := app.CreateDownloadJobRequest{Provider: "narou", SourceID: "nmode", MissingChapters: []int{2}}
			resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/download-jobs", map[string]string{"Cookie": cookie.String()}, jobBody)
			expectFailure(t, resp, raw, http.StatusForbidden, string(app.ErrForbidden))
			resp, raw = doJSON(t, srv, http.MethodPost, "/api/v1/library-browser/download-jobs", map[string]string{"Cookie": cookie.String(), CSRFHeader: csrf}, jobBody)
			expectSuccess(t, resp, raw)

			// The catch-all differs by mode, the API contract does not:
			// assets serve the shell at /, no-assets keeps the JSON 404.
			if mode.withAssets {
				shellResp, body := getAsset(t, srv, "/")
				if shellResp.StatusCode != http.StatusOK || !strings.Contains(string(body), "synth") {
					t.Fatalf("GET / with assets: status=%d body=%q, want the shell", shellResp.StatusCode, body)
				}
			} else {
				resp, raw = doJSON(t, srv, http.MethodGet, "/", nil, nil)
				expectFailure(t, resp, raw, http.StatusNotFound, string(app.ErrNotFound))
			}
		})
	}
}
