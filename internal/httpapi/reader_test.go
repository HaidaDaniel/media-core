package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestReaderPinnedOriginal(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	const original = "第一章 <not markup>"
	_, edition, rev := seedContent(t, svc, "reader", "n1234a", map[int]string{1: original, 3: "third"})
	base := "/api/v1/library-browser/editions/" + edition + "/reader/narou/n1234a/" + rev
	get := func(url string, h map[string]string, code int) map[string]any {
		t.Helper()
		resp, raw := doJSON(t, srv, http.MethodGet, url, h, nil)
		if resp.StatusCode != code {
			t.Fatalf("%s: got %d want %d %s", url, resp.StatusCode, code, raw)
		}
		if code != 200 {
			if strings.Contains(string(raw), "第一章") || strings.Contains(string(raw), filepath.Dir(srv.cfg.StateDir)) {
				t.Fatal("error leaked content or path")
			}
			return nil
		}
		if !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
			t.Fatal("cacheable chapter")
		}
		return expectSuccess(t, resp, raw)
	}
	get(base+"?chapter=1", nil, 401)
	get(base+"?chapter=1", bearer(createKey(t, svc, "library:read")), 401)
	for _, query := range []string{"chapter=0", "chapter=1.5", "chapter=01", "chapter=+1", "chapter=1&chapter=3", "path=/secret", "page=0", "limit=101", "chapter=9007199254740992", "page=2;bad"} {
		get(base+"?"+query, headers, 400)
	}
	get(strings.Replace(base, edition, "wrong", 1)+"?chapter=1", headers, 404)
	get(base+"?chapter=2", headers, 404)
	get(base+"?page=3&limit=1", headers, 404)
	toc := get(base+"?page=2&limit=1", headers, 200)
	if toc["text"] != nil || toc["total"] != float64(2) || toc["toc"].([]any)[0].(map[string]any)["number"] != float64(3) {
		t.Fatal(toc)
	}
	check := func() {
		first := get(base+"?chapter=1&limit=1", headers, 200)
		if first["previous"] != nil || first["next"] != float64(3) || first["text"] != original || first["source_sha256"] != library.SHA256([]byte(original)) || first["revision"] != rev {
			t.Fatal(first)
		}
		last := get(base+"?chapter=3&limit=1", headers, 200)
		if last["previous"] != float64(1) || last["next"] != nil || last["text"] != "third" || last["page"] != float64(2) {
			t.Fatal(last)
		}
	}
	check()
	updated, err := svc.PublishLibraryRevision(context.Background(), app.PublishRevisionRequest{Provider: "narou", SourceID: "n1234a", Language: "ja", Title: "作品", ExpectedCurrentRevision: &rev, Chapters: publishChapters(map[int]string{1: "updated", 2: "second"})})
	if err != nil {
		t.Fatal(err)
	}
	check()
	if get(strings.Replace(base, rev, updated.RevisionID, 1)+"?chapter=1", headers, 200)["next"] != float64(2) {
		t.Fatal("new pointer ignored")
	}
	hash := library.SHA256([]byte(original))
	path := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library", "blobs", hash[:2], hash)
	for _, content := range []string{"corrupt", original} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if content != original {
			get(base+"?chapter=1", headers, 500)
		}
	}
	check()
	root := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")
	if err := os.Rename(root, root+".offline"); err != nil {
		t.Fatal(err)
	}
	get(base+"?chapter=1", headers, 500)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("reader recreated missing root")
	}
	if err := os.Rename(root+".offline", root); err != nil {
		t.Fatal(err)
	}
	check()
	view, err := svc.LibrarySource(context.Background(), "narou", "n1234a")
	if err != nil || len(view.Revisions) != 2 || view.Source.CurrentRevision != updated.RevisionID {
		t.Fatal("read changed state", err)
	}
}

func TestReaderContentLimits(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, edition, rev := seedContent(t, svc, "reader-limit", "n1234b", map[int]string{1: strings.Repeat("a", (2<<20)+1)})
	base := "/api/v1/library-browser/editions/" + edition + "/reader/narou/n1234b/" + rev
	resp, raw := doJSON(t, srv, http.MethodGet, base, h, nil)
	toc := expectSuccess(t, resp, raw)
	if toc["total"] != float64(1) || toc["text"] != nil {
		t.Fatal("TOC read blob")
	}
	resp, raw = doJSON(t, srv, http.MethodGet, base+"?chapter=1", h, nil)
	if resp.StatusCode != 500 || !strings.Contains(string(raw), "storage_error") || len(raw) > 1024 {
		t.Fatalf("unbounded read %d %d", resp.StatusCode, len(raw))
	}
}

func TestReaderExcludesNonBooks(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, edition := seedWork(t, svc, "review160-anime", []store.TitleInput{titleInput("Anime", domain.TitleOriginal)}, appKind(domain.KindAnime))
	if edition == nil {
		t.Fatal("missing fixture")
	}
	ctx := context.Background()
	if _, err := svc.BindLibrarySource(ctx, app.BindSourceRequest{Provider: "local", SourceID: "anime", EditionID: *edition, Language: "en", Title: "Script"}); err != nil {
		t.Fatal(err)
	}
	res, err := svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "local", SourceID: "anime", Language: "en", Title: "Script", Chapters: publishChapters(map[int]string{1: "anime episode script"})})
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/library-browser/editions/" + *edition + "/reader/local/anime/" + res.RevisionID
	for _, suffix := range []string{"?chapter=1", "?page=1"} {
		resp, raw := doJSON(t, srv, http.MethodGet, base+suffix, h, nil)
		if resp.StatusCode != 404 {
			t.Errorf("non-book edition %s got %d %s", suffix, resp.StatusCode, raw)
		}
	}

	data, _, err := svc.ReadLibrarySourceChapter(ctx, "local", "anime", res.RevisionID, 1)
	if err != nil || string(data) != "anime episode script" {
		t.Fatal("existing library access changed", err)
	}
}
