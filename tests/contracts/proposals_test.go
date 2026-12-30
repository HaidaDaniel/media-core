package contracts

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestProposalParity(t *testing.T) {
	type obj = map[string]any
	h := startHTTPParity(t)
	db, err := store.Open(filepath.Dir(h.db.Path()))
	if err != nil {
		t.Fatal(err)
	}
	m := connectMCPParity(t, db)
	ok := func(r opResult) obj {
		t.Helper()
		var out obj
		if !r.ok || json.Unmarshal(r.data, &out) != nil {
			t.Fatalf("call failed %s %s", r.code, r.msg)
		}
		return out
	}
	web := func(path string, in obj) opResult {
		if in == nil {
			return h.do(t, "GET", "/api/v1/proposals"+path, nil)
		}
		return h.do(t, "POST", "/api/v1/proposals"+path, in)
	}
	ed := ok(h.do(t, "POST", "/api/v1/works", obj{"titles": titles(parityJP, parityRU), "kind": "manga", "request_id": "new"}))["edition_id"].(string)
	req := obj{"edits": []obj{{"edition_id": ed, "base_revision": 0, "operation": "progress_recorded", "unit": "chapter", "position": "145"}, {"edition_id": ed, "base_revision": 0, "operation": "rating_set", "rating": 8}}, "request_id": "first"}
	a := ok(web("", req))
	if a["status"] != "pending" || !reflect.DeepEqual(ok(web("", req)), a) {
		t.Fatal("web retry")
	}
	decide := func(v obj, action string) obj {
		return obj{"seq": v["seq"], "version": v["version"], "action": action, "confirm": true}
	}
	p := ok(m.call(t, "list_proposals", obj{"status": "pending"}))["items"].([]any)[0].(obj)
	if !reflect.DeepEqual(a, p) {
		t.Fatal("diff changed")
	}
	decline := decide(p, "reject")
	if ok(m.call(t, "decide_proposal", decline))["status"] != "rejected" {
		t.Fatal("decline")
	}
	if web("/decision", decide(a, "approve")).code != "conflict" {
		t.Fatal("old approval")
	}
	req["request_id"] = "second"
	b := ok(m.call(t, "propose_edits", req))
	if !reflect.DeepEqual(ok(m.call(t, "propose_edits", req)), b) {
		t.Fatal("mcp retry")
	}
	items := ok(web("?status=pending", nil))["items"].([]any)
	if len(items) != 1 || !reflect.DeepEqual(items[0], b) {
		t.Fatal("wrong pending list")
	}
	approve := decide(b, "approve")
	receipt := ok(web("/decision", approve))
	if receipt["status"] != "applied" || !reflect.DeepEqual(ok(m.call(t, "decide_proposal", approve)), receipt) {
		t.Fatal("different receipt")
	}
	if m.call(t, "decide_proposal", decide(b, "reject")).code != "conflict" {
		t.Fatal("lost approval")
	}
	e, err := db.GetEdition(t.Context(), ed)
	if err != nil || e.Revision != 2 || *e.Progress[0].Position != "145" || *e.Rating.Value != 8 {
		t.Fatal("wrong edition")
	}
	group := receipt["receipt"].(obj)["group_id"]
	if len(ok(m.call(t, "preview_edits", obj{"group_id": group}))["members"].([]any)) != 2 {
		t.Fatal("no group undo")
	}
	t.Log("web → MCP declined, MCP → web approved, 145/8, 2 revisions, single receipt, 2 undo members, both opposite decisions conflicted")
}
