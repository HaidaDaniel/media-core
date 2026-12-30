package contracts

import (
	"encoding/json"
	"testing"
)

func TestClientPolicyParity(t *testing.T) {
	type obj = map[string]any
	for _, mode := range []string{"web", "mcp"} {
		t.Run(mode, func(t *testing.T) {
			var invoke func(string, string, obj) opResult
			web := mode == "web"
			if web {
				h := startHTTPParity(t)
				invoke = func(tool, path string, in obj) opResult {
					method := "POST"
					if tool == "get_access" {
						method = "GET"
						in = nil
					}
					return h.do(t, method, "/api/v1/"+path, in)
				}
			} else {
				m := startMCPParity(t)
				invoke = func(tool, path string, in obj) opResult { return m.call(t, tool, in) }
			}
			ok := func(tool, path string, in obj) obj {
				t.Helper()
				r := invoke(tool, path, in)
				var data obj
				if !r.ok || json.Unmarshal(r.data, &data) != nil {
					t.Fatalf("%s %s %s", tool, r.code, r.msg)
				}
				return data
			}
			state := ok("get_access", "access", obj{})
			if state["profile"] != "full" || state["paused"] != false {
				t.Fatal(state)
			}
			a := obj{"request_id": "new", "titles": titles(parityJP, parityRU), "kind": "manga"}
			if !web {
				a["actor"] = actor(t)
			}
			work := ok("create_entry", "works", a)["work_id"].(string)
			preview := func(change obj) obj {
				return obj{"preview": ok("preview_access", "access/preview", change), "confirm": true}
			}
			status := func() obj { return ok("get_access", "access?work_id="+work, obj{"work_id": work}) }
			stale := preview(obj{"action": "pause"})
			lock := preview(obj{"action": "lock", "work_id": work})
			ok("confirm_access", "access/confirm", lock)
			if status()["locked"] != true {
				t.Fatal("work was not locked")
			}
			if got := invoke("confirm_access", "access/confirm", stale); got.code != "conflict" {
				t.Fatal("old pause accepted", got.code)
			}
			if status()["paused"] != false {
				t.Fatal("stale policy applied")
			}
			unlock := obj{"action": "unlock", "work_id": work}
			if web {
				ok("confirm_access", "access/confirm", preview(unlock))
				ok("confirm_access", "access/confirm", preview(obj{"action": "pause"}))
				if status()["paused"] != true {
					t.Fatal("pause missing")
				}
				ok("confirm_access", "access/confirm", preview(obj{"action": "resume"}))
				if v := status(); v["locked"] != false || v["paused"] != false || len(v["events"].([]any)) != 4 {
					t.Fatal(v)
				}
			} else if res := invoke("preview_access", "", unlock); res.code != "forbidden" {
				t.Fatal("MCP unlocked itself", res.code)
			}
			t.Log("full, locked, stale refused, owner recovery enforced")
		})
	}
}
