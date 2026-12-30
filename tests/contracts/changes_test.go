package contracts

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/mcp"
)

func TestEditTransportParity(t *testing.T) {
	type obj = map[string]any
	results := map[string][]any{}
	for _, client := range []string{"web", "mcp"} {
		t.Run(client, func(t *testing.T) {
			var h *httpDriver
			var m *mcpDriver
			if client == "web" {
				h = startHTTPParity(t)
			} else {
				m = startMCPParity(t)
			}
			invoke := func(tool, path string, in obj) opResult {
				if m != nil {
					return m.call(t, tool, in)
				}
				method := "POST"
				if tool == mcp.ToolGetEdition {
					method = "GET"
					in = nil
				}
				return h.do(t, method, "/api/v1/"+path, in)
			}
			success := func(tool, path string, in obj) obj {
				t.Helper()
				got := invoke(tool, path, in)
				var out obj
				if !got.ok || json.Unmarshal(got.data, &out) != nil {
					t.Fatalf("%s failed %s %s", tool, got.code, got.msg)
				}
				return out
			}
			create := obj{"titles": titles(parityJP, parityRU), "kind": "manga", "request_id": "new"}
			if m != nil {
				create["actor"] = actor(t)
			}
			ed := success(mcp.ToolCreateEntry, "works", create)["edition_id"].(string)
			read := func(revision int, position string, score int) {
				e := success(mcp.ToolGetEdition, "editions/"+ed, obj{"edition_id": ed})
				got := ""
				if p := e["progress"].(obj)["chapter"]; p != nil {
					got = p.(obj)["position"].(string)
				}
				v := 0
				if r := e["rating"]; r != nil && r.(obj)["value"] != nil {
					v = int(r.(obj)["value"].(float64))
				}
				if e["revision"] != float64(revision) || got != position || v != score {
					t.Fatal(e["revision"], got, v)
				}
				results[client] = append(results[client], revision, position, score)
			}
			step := func(intent obj, key string) obj {
				p := success("preview_edits", "changes/preview", intent)
				for _, row := range p["members"].([]any) {
					v := row.(obj)
					results[client] = append(results[client], v["operation"], v["current"].(obj)["value"], v["restore"].(obj)["value"], v["target"].(obj)["revision"])
				}
				return obj{"intent": intent, "confirm": true, "request_id": key, "token": p["token"]}
			}
			send := func(req obj) obj {
				out := success("confirm_edits", "changes/confirm", req)
				if out["history_path"] != "/history?group_id="+out["group_id"].(string) || len(out["changes"].([]any)) != len(out["members"].([]any)) || !reflect.DeepEqual(out, success("confirm_edits", "changes/confirm", req)) {
					t.Fatal("receipt mismatch")
				}
				return out
			}
			fail := func(req obj, code string) {
				if got := invoke("confirm_edits", "changes/confirm", req); got.ok || got.code != code {
					t.Fatalf("got %v/%s want %s", got.ok, got.code, code)
				}
			}
			progress := func(rev int, pos string) obj {
				return obj{"edition_id": ed, "base_revision": rev, "operation": "progress_recorded", "unit": "chapter", "position": pos}
			}
			send(step(obj{"edits": []obj{progress(0, "42")}}, "initial"))
			req := step(obj{"edits": []obj{progress(1, "142"), {"edition_id": ed, "base_revision": 1, "operation": "rating_set", "rating": 8}}}, "batch")
			read(1, "42", 0)
			req["confirm"] = false
			fail(req, "invalid_argument")
			req["confirm"] = true
			original := req["intent"]
			req["intent"] = obj{"edits": []obj{progress(1, "142")}}
			fail(req, "conflict")
			req["intent"] = original
			batch := send(req)
			read(3, "142", 8)
			reverse := step(obj{"group_id": batch["group_id"]}, "reverse")
			read(3, "142", 8)
			correction := send(reverse)
			if correction["members"].([]any)[0].(obj)["reverses_seq"] != batch["members"].([]any)[1].(obj)["seq"] {
				t.Fatal("wrong reversal")
			}
			if !reflect.DeepEqual(send(req), batch) {
				t.Fatal("receipt changed after reversal")
			}
			read(5, "42", 0)
			if got := invoke("preview_edits", "changes/preview", reverse["intent"].(obj)); got.code != "conflict" {
				t.Fatal(got.code)
			}
			third := send(step(obj{"edits": []obj{progress(5, "99")}}, "again"))
			undo := step(obj{"seq": third["members"].([]any)[0].(obj)["seq"]}, "single")
			send(undo)
			read(7, "42", 0)
			fourth := send(step(obj{"edits": []obj{progress(7, "142")}}, "before-race"))
			stale := step(obj{"group_id": fourth["group_id"]}, "stale")
			send(step(obj{"edits": []obj{progress(8, "143")}}, "racing"))
			fail(stale, "conflict")
			read(9, "143", 0)
			t.Log("42 → 142/8 → 42, single undo, stale plan retained 143, exact retries")
		})
	}
	if !reflect.DeepEqual(results["mcp"], results["web"]) {
		t.Fatal("client diffs or edition states differ", results)
	}
}
