package mcp

import (
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func coverToken(t *testing.T, e *artworkTestEnv) string {
	t.Helper()
	var search searchArtworkView
	watchDecode(t, e.call("search_artwork", map[string]any{"title": "English Alias", "kind": "manga"}), &search)
	if len(search.Candidates) != 1 {
		t.Fatal(search)
	}
	return search.Candidates[0].PreviewToken
}

func TestMCPArtworkRetry(t *testing.T) {
	e := newArtworkTestEnv(t, true)
	id := seedWork(t, e.db, store.TitleInput{Text: "Cover Target", Kind: domain.TitleOriginal, Provenance: "manual"})
	req := map[string]any{"action": "select", "work_id": id, "request_id": "first", "preview_token": coverToken(t, e)}
	first := e.call("select_artwork", req)
	var receipt struct {
		ID       string `json:"artwork_id"`
		Replayed bool   `json:"replayed"`
	}
	watchDecode(t, first, &receipt)
	saved := receipt.ID
	if saved == "" || receipt.Replayed {
		t.Fatal(receipt)
	}
	e.clock.advance(11 * time.Minute)
	watchDecode(t, e.call("select_artwork", req), &receipt)
	if receipt.ID != saved || !receipt.Replayed || artworkRows(t, e) != 1 {
		t.Fatal(receipt)
	}
	for _, k := range []string{"action", "work_id", "preview_token"} {
		orig := req[k]
		req[k] = "different"
		if k == "action" {
			req[k] = "replace"
		}
		r := e.call("select_artwork", req)
		if !r.IsError || !strings.Contains(resultText(t, r), "conflict") {
			t.Fatalf("changed %s: %s", k, resultText(t, r))
		}
		req[k] = orig
	}
	next := map[string]any{"action": "select", "work_id": id, "request_id": "second", "preview_token": coverToken(t, e)}
	if !e.call("select_artwork", next).IsError {
		t.Fatal("overwrote selection")
	}
	next["action"] = "replace"
	watchDecode(t, e.call("select_artwork", next), &receipt)
	if receipt.ID == saved {
		t.Fatal("did not replace")
	}
	latest := receipt.ID
	watchDecode(t, e.call("select_artwork", req), &receipt)
	active, err := e.db.ArtworkForWorks(t.Context(), []string{id})
	if err != nil || receipt.ID != saved || !receipt.Replayed || active[id].ID != latest {
		t.Fatal(receipt, err)
	}
	var events int
	if err := e.db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='cover_selected'").Scan(&events); err != nil || events != 2 {
		t.Fatal(events, err)
	}
	clear := map[string]any{"request_id": "clear", "confirm": true}
	var result struct {
		Removed      int  `json:"removed"`
		Irreversible bool `json:"irreversible"`
	}
	watchDecode(t, e.call("clear_artwork_cache", clear), &result)
	if !result.Irreversible || result.Removed != 1 {
		t.Fatal(result)
	}
	if _, err := e.db.ArtworkByID(t.Context(), latest); err != nil {
		t.Fatal(err)
	}
	next["request_id"] = "third"
	next["preview_token"] = coverToken(t, e)
	watchDecode(t, e.call("select_artwork", next), &receipt)
	watchDecode(t, e.call("clear_artwork_cache", clear), &result)
	if _, _, err := e.art.ArtworkImage(t.Context(), receipt.ID); err != nil {
		t.Fatal("cache replay removed new bytes", err)
	}
	t.Log("11m preview replay, two choices two events, cache replay preserved new bytes")
}

func TestMCPArtworkMissingContinuation(t *testing.T) {
	e := newArtworkTestEnv(t, true)
	for _, title := range []string{"A", "B", "C"} {
		id := seedWork(t, e.db, store.TitleInput{Text: title, Kind: domain.TitleOriginal, Provenance: "manual", Preferred: true})
		w, err := e.db.GetWork(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = e.db.AddEdition(t.Context(), time.Now(), id, w.Revision, store.EditionInput{Kind: domain.KindManga}); err != nil {
			t.Fatal(err)
		}
	}
	page := func(cursor string) missingView {
		var out missingView
		watchDecode(t, e.call("find_missing_artwork", map[string]any{"cursor": cursor, "limit": 1}), &out)
		if len(out.Items) != 1 {
			t.Fatal(out)
		}
		return out
	}
	a := page("")
	b := page(a.Next)
	if b.Total != 3 || a.Next == "" || b.Items[0].Work.ID == a.Items[0].Work.ID {
		t.Fatal(a, b)
	}
	if _, err := e.art.Select(t.Context(), b.Items[0].Work.ID, "", coverToken(t, e), false); err != nil {
		t.Fatal(err)
	}
	c := page(a.Next)
	if c.Total != 2 || c.Items[0].Work.ID == b.Items[0].Work.ID || c.Items[0].Work.ID == a.Items[0].Work.ID {
		t.Fatal(c)
	}
	if !e.call("find_missing_artwork", map[string]any{"cursor": "bad!"}).IsError {
		t.Fatal("accepted malformed continuation")
	}
	if !e.call("clear_artwork_cache", map[string]any{"request_id": "unconfirmed", "confirm": false}).IsError {
		t.Fatal("unconfirmed deletion")
	}
	t.Log("same cursor advanced past new selection, missing=3 then 2")
}

func TestMCPArtworkOptionalAdd(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		e := newArtworkTestEnv(t, enabled)
		req := map[string]any{"request_id": "offline", "actor": map[string]any{"principal": "owner", "origin": "user"}, "kind": "web_novel", "titles": []map[string]any{{"text": "花", "kind": "original", "provenance": "manual"}}}
		var local addedEntry
		watchDecode(t, e.call(ToolCreateEntry, req), &local)
		if !local.Created || local.DiscoveryError != "" || local.Discovery != nil {
			t.Fatal(local)
		}
		req["discover_book"] = true
		if !e.call(ToolCreateEntry, req).IsError {
			t.Fatal("changed opt-in accepted on retry")
		}
		req["request_id"] = "opt-in"
		req["titles"] = []map[string]any{{"text": "本", "kind": "original", "provenance": "manual"}}
		var id string
		for range 2 {
			var out addedEntry
			watchDecode(t, e.call(ToolCreateEntry, req), &out)
			if !out.Created || out.DiscoveryError != "config_error" || out.WorkID == "" || id != "" && id != out.WorkID {
				t.Fatal(out)
			}
			id = out.WorkID
		}
		if n, _ := counts(t, e.db); n != 2 || e.provider.hits() != 0 {
			t.Fatal(n, e.provider.hits())
		}
		if !e.call("discover_book", map[string]any{"work_id": id, "request_id": "direct"}).IsError {
			t.Fatal("provider unavailable")
		}
	}
}
