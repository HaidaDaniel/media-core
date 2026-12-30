package httpapi

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func TestBookExport(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	h, _ := browserSession(t, srv)
	_, id, rev := seedContent(t, svc, "book-export", "n168a", map[int]string{1: "Я <script> & 日本語", 3: "終点 <&> 😀"})
	base := "/api/v1/library-browser/editions/" + id + "/book-export"
	sel := map[string]any{"provider": "narou", "source_id": "n168a", "revision": rev, "format": "epub"}
	preview := func() map[string]any {
		t.Helper()
		resp, b := doJSON(t, srv, "POST", base+"/preview", h, sel)
		return expectSuccess(t, resp, b)
	}
	plan := preview()
	token := plan["token"]
	if token == nil || plan["title"] != "作品" || len(plan["chapters"].([]any)) != 2 {
		t.Fatal("preview")
	}
	accept := map[string]any{"selection": sel, "token": token}
	deny := func(headers map[string]string, status int) {
		t.Helper()
		resp, b := doJSON(t, srv, "POST", base, headers, accept)
		if resp.StatusCode != status || resp.Header.Get("Content-Disposition") != "" || bytes.Contains(b, []byte("終点")) || bytes.HasPrefix(b, []byte("PK")) {
			t.Fatal("export refusal", resp.StatusCode, status)
		}
	}
	deny(h, 403)
	accept["authorize_export"] = true
	deny(nil, 401)
	deny(map[string]string{"Cookie": h["Cookie"]}, 403)
	accept["token"] = "bad"
	deny(h, 403)
	accept["token"] = token
	download := func(mime string) []byte {
		t.Helper()
		response, body := bookDownload(t, srv, base, h, accept)
		if response.StatusCode != 200 || response.Header.Get("Content-Type") != mime || response.Header.Get("Content-Disposition") == "" || !strings.Contains(response.Header.Get("Cache-Control"), "no-store") {
			t.Fatal(response.StatusCode, response.Header.Get("Content-Type"))
		}
		return body
	}
	raw := download("application/epub+zip")
	if !bytes.Equal(raw, download("application/epub+zip")) {
		t.Fatal("unstable retry")
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for i, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if f.Name != "mimetype" || f.Method != zip.Store || string(data) != "application/epub+zip" || len(f.Extra) != 0 {
				t.Fatal("EPUB mimetype")
			}
		} else {
			d := xml.NewDecoder(bytes.NewReader(data))
			for {
				if _, err := d.Token(); err == io.EOF {
					break
				} else if err != nil {
					t.Fatal(f.Name, err)
				}
			}
		}
		files[f.Name] = string(data)
	}
	for f, s := range map[string]string{"META-INF/container.xml": "book.opf", "EPUB/book.opf": "作品", "EPUB/nav.xhtml": "c2.xhtml", "EPUB/c1.xhtml": "Я &lt;script&gt; &amp; 日本語", "EPUB/c2.xhtml": "終点 &lt;&amp;&gt; 😀"} {
		if !strings.Contains(files[f], s) || strings.Contains(files[f], "<script>") {
			t.Fatal("missing or unsafe", f)
		}
	}
	if !strings.Contains(files["EPUB/nav.xhtml"], "c1.xhtml") || strings.Index(files["EPUB/nav.xhtml"], "c1.xhtml") > strings.Index(files["EPUB/nav.xhtml"], "c2.xhtml") {
		t.Fatal("TOC order")
	}
	sel["format"] = "txt"
	deny(h, 403)
	accept["token"] = preview()["token"]
	txt := string(download("text/plain; charset=utf-8"))
	if !strings.Contains(txt, "作品") || !strings.Contains(txt, "Я <script> & 日本語") || strings.Index(txt, "終点") < strings.Index(txt, "日本語") {
		t.Fatal("wrong text")
	}
	h, _ = browserSession(t, srv)
	deny(h, 403)
	accept["token"] = preview()["token"]
	if _, err := svc.PublishLibraryRevision(t.Context(), app.PublishRevisionRequest{Provider: "narou", SourceID: "n168a", Language: "ja", Title: "作品", ExpectedCurrentRevision: &rev, Chapters: publishChapters(map[int]string{1: "next"})}); err != nil {
		t.Fatal(err)
	}
	deny(h, 409)
}

func bookDownload(t *testing.T, srv *Server, path string, h map[string]string, accept any) (*http.Response, []byte) {
	t.Helper()
	raw, err := json.Marshal(accept)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), "POST", "http://"+srv.Addr().String()+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+srv.Addr().String())
	for k, v := range h {
		req.Header.Set(k, v)
	}
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, data
}
