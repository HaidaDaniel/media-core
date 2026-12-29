package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeArtworkProvider struct {
	mu         sync.Mutex
	candidates []artwork.Candidate
	searchHits int
}

func (p *fakeArtworkProvider) ID() string             { return "kitsu" }
func (p *fakeArtworkProvider) Label() string          { return "Fake Kitsu" }
func (p *fakeArtworkProvider) AttributionURL() string { return "https://kitsu.io/" }
func (p *fakeArtworkProvider) Kinds() []artwork.Kind  { return []artwork.Kind{artwork.KindManga} }
func (p *fakeArtworkProvider) Search(_ context.Context, _ string, kind artwork.Kind, _ int) ([]artwork.Candidate, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.searchHits++
	if kind != artwork.KindManga {
		return nil, nil
	}
	out := make([]artwork.Candidate, 0, len(p.candidates))
	for _, candidate := range p.candidates {
		out = append(out, candidate)
	}
	return out, nil
}
func (p *fakeArtworkProvider) setCandidates(candidates ...artwork.Candidate) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.candidates = candidates
}
func (p *fakeArtworkProvider) hits() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.searchHits
}

type fakeArtworkFetcher struct {
	mu    sync.Mutex
	calls int
	urls  []string
	data  []byte
	mime  string
	err   error
}

func (f *fakeArtworkFetcher) Fetch(_ context.Context, _ string, rawURL string, allowed map[string]bool, _ int64, _ string) ([]byte, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.urls = append(f.urls, rawURL)
	if f.err != nil {
		return nil, "", f.err
	}
	return append([]byte(nil), f.data...), f.mime, nil
}
func (f *fakeArtworkFetcher) setResult(data []byte, mime string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data, f.mime, f.err = append([]byte(nil), data...), mime, err
}
func (f *fakeArtworkFetcher) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type fakeArtworkClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeArtworkClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}
func (c *fakeArtworkClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func artworkTestJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 40, G: 80, B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type artworkTestEnv struct {
	t        *testing.T
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan error
	stateDir string
	root     string
	db       *store.Database
	svc      *app.Service
	art      *artwork.Service
	srv      *Server
	session  *mcpsdk.ClientSession
	provider *fakeArtworkProvider
	fetcher  *fakeArtworkFetcher
	clock    *fakeArtworkClock
	closed   bool
}

func newArtworkTestEnv(t *testing.T, enabled bool) *artworkTestEnv {
	t.Helper()
	base := t.TempDir()
	stateDir := base + "/state"
	root := base + "/library"
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatalf("mkdir state: %v", err)
	}
	maint, err := store.OpenForMaintenance(stateDir)
	if err != nil {
		t.Fatalf("open maintenance: %v", err)
	}
	if _, err := store.RunMigrations(maint.DB()); err != nil {
		maint.Close()
		t.Fatalf("migrations: %v", err)
	}
	if err := maint.Close(); err != nil {
		t.Fatalf("close maintenance: %v", err)
	}
	db, err := store.Open(stateDir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	provider := &fakeArtworkProvider{candidates: []artwork.Candidate{{
		Provider: "kitsu", ExternalID: "cand-1", Title: "English Alias",
		Kind: artwork.KindManga, SourceURL: "https://kitsu.io/manga/cand-1",
		AttributionURL: "https://kitsu.io/",
		ImageURL:       "https://media.kitsu.app/manga/poster_images/1/medium.jpg",
	}}}
	fetcher := &fakeArtworkFetcher{data: artworkTestJPEG(t), mime: "image/jpeg"}
	clock := &fakeArtworkClock{now: time.Date(2026, 12, 29, 6, 0, 0, 0, time.UTC)}
	var artSvc *artwork.Service
	if enabled {
		cache, err := artwork.NewCache(stateDir, 1<<20, 1<<20)
		if err != nil {
			t.Fatalf("artwork cache: %v", err)
		}
		_, client := artwork.NewDefault()
		artSvc = artwork.NewService(db, artwork.NewRegistry(provider), client, cache,
			artwork.WithImageFetcher(fetcher.Fetch), artwork.WithClock(clock.Now))
	}
	svc := app.NewService(db, app.WithArtworkServing(enabled), app.WithLibraryRoot(root))
	srv := NewWithRuntime(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), RuntimeConfig{}).WithArtwork(artSvc, enabled)
	srvT, cliT := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, srvT) }()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "artwork-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, cliT, nil)
	if err != nil {
		cancel()
		<-done
		db.Close()
		t.Fatalf("connect: %v", err)
	}
	env := &artworkTestEnv{
		t: t, ctx: ctx, cancel: cancel, done: done, stateDir: stateDir, root: root,
		db: db, svc: svc, art: artSvc, srv: srv, session: session,
		provider: provider, fetcher: fetcher, clock: clock,
	}
	t.Cleanup(env.close)
	return env
}

func (e *artworkTestEnv) close() {
	if e.closed {
		return
	}
	e.closed = true
	e.cancel()
	<-e.done
	if err := e.db.Close(); err != nil {
		e.t.Errorf("close db: %v", err)
	}
}

func (e *artworkTestEnv) call(name string, args map[string]any) *mcpsdk.CallToolResult {
	e.t.Helper()
	return callTool(e.t, &libraryFixture{ctx: e.ctx, service: e.svc, db: e.db, session: e.session}, name, args)
}

func artworkImageFromResult(t *testing.T, res *mcpsdk.CallToolResult) ([]byte, string) {
	t.Helper()
	if res.IsError {
		t.Fatalf("image tool failed: %s", resultText(t, res))
	}
	if len(res.Content) != 1 {
		t.Fatalf("expected one image content, got %d", len(res.Content))
	}
	image, ok := res.Content[0].(*mcpsdk.ImageContent)
	if !ok {
		t.Fatalf("expected ImageContent, got %T", res.Content[0])
	}
	return image.Data, image.MIMEType
}

func artworkRows(t *testing.T, env *artworkTestEnv) int {
	t.Helper()
	var count int
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM work_artwork WHERE retired_at IS NULL`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestMCPArtworkProvidersAndNoImplicitInternet(t *testing.T) {
	env := newArtworkTestEnv(t, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Artwork Library Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	result, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	wanted := map[string]bool{
		ToolListArtworkProviders: false, ToolSearchArtwork: false,
		ToolGetArtworkPreview: false, ToolGetArtworkImage: false,
	}
	for _, tool := range result.Tools {
		if _, ok := wanted[tool.Name]; !ok {
			continue
		}
		wanted[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("%s must be read-only", tool.Name)
		}
	}
	for name, seen := range wanted {
		if !seen {
			t.Fatalf("tools/list missing %s", name)
		}
	}
	var providers artworkProvidersView
	watchDecode(t, env.call(ToolListArtworkProviders, map[string]any{}), &providers)
	if len(providers.Providers) != 1 || providers.Providers[0].ID != "kitsu" ||
		providers.Providers[0].Label != "Fake Kitsu" || providers.Providers[0].AttributionURL != "https://kitsu.io/" ||
		len(providers.Providers[0].Kinds) != 1 || providers.Providers[0].Kinds[0] != "manga" {
		t.Fatalf("providers = %+v", providers)
	}
	// Provider metadata and ordinary library reads never call provider search
	// or image fetchers.
	env.call(ToolSearchLibrary, map[string]any{"query": "artwork library"})
	env.call(ToolGetWork, map[string]any{"work_id": workID})
	env.call(ToolListArtworkProviders, map[string]any{})
	if env.provider.hits() != 0 || env.fetcher.callCount() != 0 {
		t.Fatalf("implicit artwork network calls: provider=%d fetcher=%d", env.provider.hits(), env.fetcher.callCount())
	}

	disabled := newArtworkTestEnv(t, false)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{ToolListArtworkProviders, map[string]any{}},
		{ToolSearchArtwork, map[string]any{"title": "Dune", "kind": "book"}},
		{ToolGetArtworkPreview, map[string]any{"preview_token": "token"}},
		{ToolGetArtworkImage, map[string]any{"artwork_id": "art-1"}},
	} {
		res := disabled.call(tc.name, tc.args)
		if code := failureCode(t, res); code != "config_error" {
			t.Fatalf("%s disabled = %q, want config_error", tc.name, code)
		}
		if !strings.Contains(resultText(t, res), "artwork discovery is disabled") {
			t.Fatalf("%s disabled message = %s", tc.name, resultText(t, res))
		}
	}
	var catalog app.ListPayload
	watchDecode(t, disabled.call(ToolSearchLibrary, map[string]any{"query": "anything"}), &catalog)
	if catalog.Items == nil || len(catalog.Items) != 0 {
		t.Fatalf("catalog tools broke in disabled mode: %+v", catalog)
	}
}

func TestMCPArtworkSearchPreviewAndSavedImage(t *testing.T) {
	env := newArtworkTestEnv(t, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Cover Target", Kind: domain.TitleOriginal, Provenance: "manual"})
	imageBytes := artworkTestJPEG(t)
	env.fetcher.setResult(imageBytes, "image/jpeg", nil)
	// Selection with an empty preview token fails cleanly.
	if _, err := env.art.Select(env.ctx, workID, "", "", false); !errors.Is(err, artwork.ErrUnknownPreview) {
		t.Fatalf("empty preview select error = %v", err)
	}
	if artworkRows(t, env) != 0 {
		t.Fatal("selection occurred before explicit pick")
	}

	searchRes := env.call(ToolSearchArtwork, map[string]any{
		"title": "Японское название", "kind": "manga",
		"alternatives": []string{"English Alias"}, "references": []string{},
	})
	var search searchArtworkView
	watchDecode(t, searchRes, &search)
	if len(search.Candidates) != 1 {
		t.Fatalf("search candidates = %+v", search)
	}
	candidate := search.Candidates[0]
	if candidate.Provider != "kitsu" || candidate.ExternalID != "cand-1" ||
		candidate.Title != "English Alias" || candidate.Kind != "manga" ||
		candidate.AttributionURL != "https://kitsu.io/" ||
		candidate.SourceURL != "https://kitsu.io/manga/cand-1" ||
		candidate.PreviewToken == "" || len(candidate.PreviewToken) != 32 ||
		candidate.Score < 0.99 || candidate.Reason != "exact normalized title" ||
		len(candidate.AlternativeTitles) != 0 {
		t.Fatalf("candidate = %+v", candidate)
	}
	if strings.Contains(resultText(t, searchRes), "media.kitsu.app") {
		t.Fatalf("search leaked provider image URL: %s", resultText(t, searchRes))
	}
	if env.provider.hits() != 1 || env.fetcher.callCount() != 1 || artworkRows(t, env) != 0 {
		t.Fatalf("search side effects: provider=%d fetcher=%d rows=%d",
			env.provider.hits(), env.fetcher.callCount(), artworkRows(t, env))
	}

	previewRes := env.call(ToolGetArtworkPreview, map[string]any{"preview_token": candidate.PreviewToken})
	previewData, previewMIME := artworkImageFromResult(t, previewRes)
	if !bytes.Equal(previewData, imageBytes) || previewMIME != "image/jpeg" {
		t.Fatalf("preview bytes=%d mime=%q", len(previewData), previewMIME)
	}
	previewAgain := env.call(ToolGetArtworkPreview, map[string]any{"preview_token": candidate.PreviewToken})
	againData, againMIME := artworkImageFromResult(t, previewAgain)
	if !bytes.Equal(againData, imageBytes) || againMIME != "image/jpeg" {
		t.Fatal("second preview request returned different bytes or MIME")
	}
	if env.provider.hits() != 1 || env.fetcher.callCount() != 1 || artworkRows(t, env) != 0 {
		t.Fatalf("preview retrieval mutated or refetched: provider=%d fetcher=%d rows=%d",
			env.provider.hits(), env.fetcher.callCount(), artworkRows(t, env))
	}

	// Explicitly seed a saved selection outside the 0222 read tools, then
	// retrieve its local bytes through MCP with no browser cookie.
	record, err := env.art.Select(env.ctx, workID, "", candidate.PreviewToken, false)
	if err != nil {
		t.Fatalf("select fixture cover: %v", err)
	}
	if artworkRows(t, env) != 1 {
		t.Fatal("explicit fixture selection was not stored")
	}
	for i := 0; i < 2; i++ {
		imageRes := env.call(ToolGetArtworkImage, map[string]any{"artwork_id": record.ID})
		data, mime := artworkImageFromResult(t, imageRes)
		if !bytes.Equal(data, imageBytes) || mime != "image/jpeg" {
			t.Fatalf("saved image read %d bytes=%d mime=%q", i, len(data), mime)
		}
	}
	if env.provider.hits() != 1 || env.fetcher.callCount() != 1 || artworkRows(t, env) != 1 {
		t.Fatalf("saved image read changed state or refetched: provider=%d fetcher=%d rows=%d",
			env.provider.hits(), env.fetcher.callCount(), artworkRows(t, env))
	}
	if code := failureCode(t, env.call(ToolGetArtworkImage, map[string]any{"artwork_id": "123"})); code != "invalid_argument" {
		t.Fatalf("numeric artwork id = %q, want invalid_argument", code)
	}
	if code := failureCode(t, env.call(ToolGetArtworkImage, map[string]any{"artwork_id": "missing-artwork"})); code != "not_found" {
		t.Fatalf("unknown artwork id = %q, want not_found", code)
	}
	if code := failureCode(t, env.call(ToolGetArtworkImage, map[string]any{"artwork_id": candidate.PreviewToken})); code != "not_found" {
		t.Fatalf("preview handle used as saved artwork = %q, want not_found", code)
	}
	if code := failureCode(t, env.call(ToolGetArtworkPreview, map[string]any{"preview_token": "not-a-token"})); code != "not_found" {
		t.Fatalf("unknown preview token = %q, want not_found", code)
	}
}

func TestMCPArtworkNegativeTargetsExpiryMalformedAndMissingCache(t *testing.T) {
	t.Run("expired preview handle", func(t *testing.T) {
		env := newArtworkTestEnv(t, true)
		var search searchArtworkView
		watchDecode(t, env.call(ToolSearchArtwork, map[string]any{"title": "English Alias", "kind": "manga"}), &search)
		if len(search.Candidates) != 1 {
			t.Fatalf("search = %+v", search)
		}
		env.clock.advance(11 * time.Minute)
		res := env.call(ToolGetArtworkPreview, map[string]any{"preview_token": search.Candidates[0].PreviewToken})
		if code := failureCode(t, res); code != "not_found" {
			t.Fatalf("expired preview = %q, want not_found", code)
		}
	})

	t.Run("preview from another target host is rejected before fetch", func(t *testing.T) {
		env := newArtworkTestEnv(t, true)
		env.provider.setCandidates(artwork.Candidate{
			Provider: "kitsu", ExternalID: "cross", Title: "English Alias", Kind: artwork.KindManga,
			SourceURL: "https://kitsu.io/manga/cross", AttributionURL: "https://kitsu.io/",
			ImageURL: "https://covers.openlibrary.org/b/id/42-M.jpg",
		})
		var search searchArtworkView
		watchDecode(t, env.call(ToolSearchArtwork, map[string]any{
			"title": "English Alias", "kind": "manga", "alternatives": []string{},
			"references": []string{"https://attacker.invalid/cover.jpg"},
		}), &search)
		if len(search.Candidates) != 0 || env.fetcher.callCount() != 0 {
			t.Fatalf("cross-target candidate/preview was not rejected: candidates=%+v fetches=%d", search, env.fetcher.callCount())
		}
		if env.provider.hits() != 1 {
			t.Fatalf("explicit search provider hits = %d, want 1", env.provider.hits())
		}
	})

	t.Run("malformed provider image produces no preview", func(t *testing.T) {
		env := newArtworkTestEnv(t, true)
		env.fetcher.setResult([]byte("not an image"), "image/jpeg", nil)
		var search searchArtworkView
		watchDecode(t, env.call(ToolSearchArtwork, map[string]any{"title": "English Alias", "kind": "manga"}), &search)
		if len(search.Candidates) != 0 || env.fetcher.callCount() != 1 {
			t.Fatalf("malformed image result: candidates=%+v fetches=%d", search, env.fetcher.callCount())
		}
	})

	t.Run("missing saved cache file never refetches provider", func(t *testing.T) {
		env := newArtworkTestEnv(t, true)
		workID := seedWork(t, env.db, store.TitleInput{Text: "Missing Cache Work", Kind: domain.TitleOriginal, Provenance: "manual"})
		var search searchArtworkView
		watchDecode(t, env.call(ToolSearchArtwork, map[string]any{"title": "English Alias", "kind": "manga"}), &search)
		if len(search.Candidates) != 1 {
			t.Fatalf("search = %+v", search)
		}
		record, err := env.art.Select(env.ctx, workID, "", search.Candidates[0].PreviewToken, false)
		if err != nil {
			t.Fatalf("select fixture cover: %v", err)
		}
		var localRef string
		if err := env.db.DB().QueryRow(`SELECT local_ref FROM work_artwork WHERE id=?`, record.ID).Scan(&localRef); err != nil {
			t.Fatal(err)
		}
		path := env.stateDir + "/" + artwork.CacheDirName + "/" + localRef
		if err := os.Remove(path); err != nil {
			t.Fatalf("remove cached fixture image: %v", err)
		}
		res := env.call(ToolGetArtworkImage, map[string]any{"artwork_id": record.ID})
		if code := failureCode(t, res); code != "not_found" {
			t.Fatalf("missing cache image = %q, want not_found", code)
		}
		if strings.Contains(resultText(t, res), env.stateDir) || strings.Contains(resultText(t, res), localRef) {
			t.Fatalf("missing cache error leaked path: %s", resultText(t, res))
		}
		if env.fetcher.callCount() != 1 || artworkRows(t, env) != 1 {
			t.Fatalf("missing cache triggered refetch or changed row: fetcher=%d rows=%d",
				env.fetcher.callCount(), artworkRows(t, env))
		}
		view, err := env.svc.GetWork(env.ctx, workID)
		if err != nil || view.Artwork == nil || !strings.HasSuffix(view.Artwork.ImageURL, "/image") {
			t.Fatalf("saved selection view changed: view=%+v err=%v", view.Artwork, err)
		}
	})
}

type bearerRoundTripper struct{ token string }

func (t bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(clone)
}

func TestMCPArtworkPreviewSurvivesSeparateHTTPCalls(t *testing.T) {
	env := newArtworkTestEnv(t, true)
	secret := "synthetic-mcp-artwork-owner-secret"
	handler := env.srv.StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) {
		return []byte(secret), nil
	}})
	mux := http.NewServeMux()
	mux.Handle("/mcp", handler)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	connect := func(name string) *mcpsdk.ClientSession {
		t.Helper()
		client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: name, Version: "0"}, nil)
		transport := &mcpsdk.StreamableClientTransport{
			Endpoint:   server.URL + "/mcp",
			HTTPClient: &http.Client{Transport: bearerRoundTripper{token: secret}},
			MaxRetries: -1, DisableStandaloneSSE: true,
		}
		session, err := client.Connect(env.ctx, transport, nil)
		if err != nil {
			t.Fatalf("connect %s: %v", name, err)
		}
		t.Cleanup(func() { _ = session.Close() })
		return session
	}

	first := connect("artwork-http-search")
	searchRes, err := first.CallTool(env.ctx, &mcpsdk.CallToolParams{
		Name: ToolSearchArtwork,
		Arguments: map[string]any{
			"title": "English Alias", "kind": "manga", "alternatives": []string{},
		},
	})
	if err != nil {
		t.Fatalf("search over MCP HTTP: %v", err)
	}
	var search searchArtworkView
	if err := json.Unmarshal([]byte(resultText(t, searchRes)), &search); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(search.Candidates) != 1 || search.Candidates[0].PreviewToken == "" {
		t.Fatalf("search over HTTP = %+v", search)
	}

	// A second, separate MCP HTTP client/session retrieves the preview bytes
	// from the same configured service using only the short-lived handle.
	second := connect("artwork-http-preview")
	previewRes, err := second.CallTool(env.ctx, &mcpsdk.CallToolParams{
		Name:      ToolGetArtworkPreview,
		Arguments: map[string]any{"preview_token": search.Candidates[0].PreviewToken},
	})
	if err != nil {
		t.Fatalf("preview over MCP HTTP: %v", err)
	}
	data, mime := artworkImageFromResult(t, previewRes)
	if !bytes.Equal(data, artworkTestJPEG(t)) || mime != "image/jpeg" {
		t.Fatalf("HTTP preview bytes=%d mime=%q", len(data), mime)
	}
	if env.fetcher.callCount() != 1 || env.provider.hits() != 1 || artworkRows(t, env) != 0 {
		t.Fatalf("HTTP preview side effects: fetcher=%d provider=%d rows=%d",
			env.fetcher.callCount(), env.provider.hits(), artworkRows(t, env))
	}
}
