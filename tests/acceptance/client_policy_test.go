package acceptance

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/mcp"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestClientPolicy(t *testing.T) {
	for _, mode := range []string{"stdio", "http"} {
		t.Run(mode, func(t *testing.T) {
			type obj = parityObject
			svc, db := openService(t)
			ctx := domain.Command(t.Context(), domain.Web)
			work, ed := seedWorkEdition(t, db, time.Now(), "Locked", domain.KindWebNovel)
			_, other := seedWorkEdition(t, db, time.Now(), "Free", domain.KindManga)
			call, _ := parityMCP(t, mode, "same", "fixture", mcp.New(svc, nil))
			invoke := func(tool string, in obj, want string) obj {
				t.Helper()
				data, code := call(tool, "", in)
				if code != want {
					t.Fatalf("%s: %q want %q", tool, code, want)
				}
				if code != "" {
					return nil
				}
				var v obj
				if json.Unmarshal(data, &v) != nil {
					t.Fatalf("%s response", tool)
				}
				return v
			}
			change := func(action, work string) {
				t.Helper()
				p, err := svc.PreviewAccess(ctx, store.PolicyChange{Action: action, WorkID: work})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = svc.ConfirmAccess(ctx, app.AccessConfirmation{Preview: p, Confirm: true}); err != nil {
					t.Fatal(err)
				}
			}
			rating := func(id, key string) obj {
				return obj{"edition_id": id, "request_id": key, "actor": hermesActor(), "value": 7, "expected_revision": 0}
			}
			intent := obj{"edits": []obj{{"operation": "rating_set", "edition_id": ed, "base_revision": 0, "rating": 8}, {"operation": "rating_set", "edition_id": other, "base_revision": 0, "rating": 8}}}
			token := invoke("preview_edits", intent, "")["token"]
			if token == nil {
				t.Fatal("preview missing")
			}
			change("lock", work)
			invoke("confirm_edits", obj{"intent": intent, "token": token, "confirm": true, "request_id": "batch"}, "forbidden")
			invoke("record_rating", rating(ed, "rating"), "forbidden")
			invoke("discover_book", obj{"work_id": work, "request_id": "provider"}, "forbidden")
			invoke("change_watch", obj{"action": "scan", "edition_id": ed, "source_id": "n2166fe", "revision": 1}, "forbidden")
			invoke("create_download_job", obj{"provider": "narou", "source_id": "missing", "missing_chapters": []int{210}, "confirm": true}, "forbidden")
			if invoke("get_edition", obj{"edition_id": ed}, "")["revision"] != float64(0) {
				t.Fatal("locked work changed")
			}
			invoke("record_rating", rating(other, "other"), "")
			change("unlock", work)
			invoke("record_rating", rating(ed, "rating"), "")
			change("pause", "")
			invoke("record_rating", rating(ed, "rating"), "forbidden")
			invoke("get_edition", obj{"edition_id": ed}, "")
			// The browser owner can still recover during the pause.
			change("resume", "")
			invoke("record_rating", rating(ed, "rating"), "")
			var denied, events int
			if err := db.DB().QueryRow("SELECT (SELECT count(*) FROM mcp_denials),(SELECT count(*) FROM mcp_policy_events)").Scan(&denied, &events); err != nil || denied != 6 || events != 4 {
				t.Fatalf("audit %d/%d %v", denied, events, err)
			}
			t.Logf("blocked batch after preview, indirect edition, provider, scan, job and replay. %d denials, %d decisions. Other work updated, owner recovered", denied, events)
		})
	}
}

func TestClientPolicyProfiles(t *testing.T) {
	for _, profile := range []string{"reader", "editor", "assistant", "admin", "full"} {
		t.Run(profile, func(t *testing.T) {
			type obj = parityObject
			svc, db := openService(t)
			ctx := domain.Command(t.Context(), domain.CLI)
			_, ed := seedWorkEdition(t, db, time.Now(), "First", domain.KindManga)
			client, key, err := db.ManageClient(ctx, "issue", store.ClientProfile{Name: "same", Profile: profile})
			if err != nil {
				t.Fatal(err)
			}
			named, _ := parityMCP(t, "http", "same", key, mcp.New(svc, nil))
			if _, code := named("get_edition", "", obj{"edition_id": ed}); code != "" {
				t.Fatal("read", code)
			}
			_, code := named("record_rating", "", obj{"actor": obj{"principal": "shared_owner", "origin": "user"}, "request_id": "rating", "edition_id": ed, "value": 7, "expected_revision": 0})
			if (code == "") != (store.FullAccess(profile) || profile == "editor") {
				t.Fatalf("personal permission %s", code)
			}
			_, code = named("create_entry", "", hermesCreateEntryArgs())
			if (code == "") != store.FullAccess(profile) {
				t.Fatalf("catalog permission %s", code)
			}
			grant := store.WithClient(domain.ClientCommand(context.Background(), client.ID), client)
			if _, err := svc.PreviewAccess(grant, store.PolicyChange{Action: "assign", ClientID: client.ID, Profile: "admin"}); err == nil {
				t.Fatal("self-assignment allowed")
			}
			if _, _, err := db.ManageClient(ctx, "revoke", store.ClientProfile{ID: client.ID}); err != nil {
				t.Fatal(err)
			}
			if release, err := svc.PermitMCP(grant, store.AccessRequest{Tool: "record_rating", Personal: true}); err == nil {
				release()
				t.Fatal("revoked grant reused")
			}
			t.Logf("%s reads allowed, personal=%v catalog=%v, no self-assignment or stale grant", profile, store.FullAccess(profile) || profile == "editor", store.FullAccess(profile))
		})
	}
}
