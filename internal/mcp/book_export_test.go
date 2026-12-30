package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/httpapi"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestBookExportSurface(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	list, err := e.session.ListTools(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		if tool.Name == "export_book" && tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			return
		}
	}
	t.Fatal("missing read-only export_book")
}

func TestBookExportParity(t *testing.T) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	work := seedWork(t, e.db, store.TitleInput{Text: "Book", Kind: domain.TitleOriginal, Provenance: "manual"})
	id := seedEdition(t, e.db, work, domain.KindWebNovel)
	var body strings.Builder
	for n := 0; n < 1100; n++ {
		body.WriteString(library.SHA256([]byte(string(rune(n + 1)))))
	}
	rev := readerPublish(t, e, id, "local", "pages", "ja", "本 & <旅>", map[int]readerChapterInput{1: {Text: body.String()}, 3: {Text: "конец"}}).RevisionID
	secret, err := httpapi.GenerateOwnerSecret(e.stateDir)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := httpapi.New(&config.Config{StateDir: e.stateDir, ListenAddr: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	srv.WithCatalog(e.svc)
	ctx, cancel := context.WithCancel(e.ctx)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	defer func() { cancel(); <-done }()
	for n := 0; srv.Addr() == nil; n++ {
		if n > 200 {
			t.Fatal("session server unavailable")
		}
		time.Sleep(5 * time.Millisecond)
	}
	origin := "http://" + srv.Addr().String()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	csrf := ""
	web := func(path string, body any, out any) {
		t.Helper()
		method := "GET"
		var buf bytes.Buffer
		if body != nil {
			method = "POST"
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		r, err := http.NewRequestWithContext(ctx, method, origin+"/api/v1/"+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("X-CSRF-Token", csrf)
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(path, res.StatusCode)
		}
		if buf, ok := out.(*[]byte); ok {
			*buf, err = io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			return
		}
		reply := struct {
			Data any `json:"data"`
		}{Data: out}
		if err = json.NewDecoder(res.Body).Decode(&reply); err != nil {
			t.Fatal(err)
		}
	}
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	web("session", map[string]string{"owner_secret": secret}, &session)
	csrf = session.CSRF
	base := "library-browser/editions/" + id + "/"

	base += "book-export"
	handler := New(e.svc, nil).StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("fixture"), nil }})
	type exportClient func(map[string]any) (bookOutput, bool)
	stdio := func(input map[string]any) (bookOutput, bool) {
		t.Helper()
		res := e.call("export_book", input)
		var out bookOutput
		if res.IsError {
			return out, true
		}
		data, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(data, &out); err != nil {
			t.Fatal(err)
		}
		if out.Chunk != nil && (len(resultText(t, res)) > 200 || strings.Contains(resultText(t, res), "data_base64")) {
			t.Fatal("large summary")
		}
		return out, false
	}
	stream := func(input map[string]any) (bookOutput, bool) {
		t.Helper()
		frame, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": "tools/call", "id": 1, "params": map[string]any{"name": "export_book", "arguments": input}})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "http://127.0.0.1:8787/mcp", bytes.NewReader(frame))
		req.Header.Set("Authorization", "Bearer fixture")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var reply struct {
			Result *struct {
				Out    bookOutput `json:"structuredContent"`
				Failed bool       `json:"isError"`
			} `json:"result"`
		}
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &reply) != nil || reply.Result == nil {
			t.Fatal("HTTP RPC", rec.Code)
		}
		return reply.Result.Out, reply.Result.Failed
	}
	st, err := library.New(e.db.DB(), e.root)
	if err != nil {
		t.Fatal(err)
	}
	src, err := st.Source(ctx, "local", "pages")
	if err != nil {
		t.Fatal(err)
	}
	order, err := st.ChapterOrder(ctx, src.SourceID, rev, 0)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	var previous int64
	for _, tag := range []string{"first", "second"} {
		version, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: id, SourceRevision: rev, Language: "ru", TranslatorRunID: tag})
		if err != nil {
			t.Fatal(err)
		}
		chapter, err := st.PutTranslationChapter(ctx, version.ID, 1, []byte("перевод "+tag+body.String()), "")
		if err != nil {
			t.Fatal(err)
		}
		choice, err := st.SelectChapter(ctx, library.ChapterChoice{EditionID: id, SourceID: src.SourceID, Revision: rev, Key: order.Entries[0].Key, Language: "ru", VersionID: version.ID, SourceSHA256: chapter.SourceSHA256, BlobSHA256: chapter.BlobSHA256, PreviousSeq: previous})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, version.ID)
		previous = choice.Seq
	}
	before := snapshotReaderSideEffects(t, e, id)
	var saved map[string]any
	for _, format := range []string{"epub", "txt"} {
		sel := app.BookSelection{Provider: "local", SourceID: "pages", Revision: rev, Format: format, First: 1, Last: 2}
		if format == "txt" {
			sel.VersionID, sel.Language = ids[0], "ru"
		}
		var plan app.BookPlan
		web(base+"/preview", sel, &plan)
		var want []byte
		web(base, app.BookExportRequest{Selection: sel, Token: plan.Token, AuthorizeExport: true, AcceptOmissions: true}, &want)
		for _, call := range []exportClient{stdio, stream} {
			input := map[string]any{"action": "preview", "edition_id": id, "selection": sel}
			p, fail := call(input)
			if fail || p.Plan == nil || p.Plan.Token == "" || len(p.Plan.Chapters) != len(plan.Chapters) || len(p.Plan.Omitted) != len(plan.Omitted) {
				t.Fatal("preview")
			}
			input["action"], input["token"] = "chunk", p.Plan.Token
			if _, fail = call(input); !fail {
				t.Fatal("no permission")
			}
			input["authorize_export"] = true
			if format == "txt" {
				if _, fail = call(input); !fail {
					t.Fatal("gap not accepted")
				}
				input["accept_omissions"] = true
			}
			var got []byte
			for n := 0; ; n++ {
				view, fail := call(input)
				c := view.Chunk
				if n > 8 || fail || c == nil || c.Offset != len(got) || c.Total != len(want) || c.SHA256 != library.SHA256(want) || c.MIME == "" {
					t.Fatal("transfer", format, n)
				}
				part, err := base64.StdEncoding.DecodeString(c.Base64)
				if err != nil || len(part) == 0 || len(part) > bookPartBytes {
					t.Fatal("part size")
				}
				got = append(got, part...)
				if c.End {
					retry, fail := call(input)
					if n == 0 || fail || c.Next != "" || retry.Chunk == nil || *retry.Chunk != *c || !bytes.Equal(got, want) {
						t.Fatal("end or replay")
					}
					saved = input
					break
				}
				if c.Next == "" || len(got) >= len(want) {
					t.Fatal("false partial")
				}
				input["cursor"] = "invalid"
				if _, fail = call(input); !fail {
					t.Fatal("bad cursor")
				}
				input["cursor"] = c.Next
				if format == "txt" {
					other := sel
					other.VersionID = ids[1]
					input["selection"] = other
					if _, fail = call(input); !fail {
						t.Fatal("changed version")
					}
					input["selection"] = sel
				}
			}
			t.Logf("%s exact match %d bytes", format, len(got))
		}
	}
	if _, fail := stdio(saved); !fail {
		t.Fatal("shared token across transports")
	}
	if snapshotReaderSideEffects(t, e, id) != before {
		t.Fatal("export changed progress")
	}
	_, err = e.svc.PublishLibraryRevision(ctx, app.PublishRevisionRequest{Provider: "local", SourceID: "pages", Language: "ja", Title: "changed", ExpectedCurrentRevision: &rev, Chapters: inventoryChapters(map[int]string{1: "new"})})
	if err != nil {
		t.Fatal(err)
	}
	if out, fail := stream(saved); !fail || out.Chunk != nil {
		t.Fatal("cached stale continuation")
	}
}
