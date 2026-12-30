package mcp

import (
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"testing"
)

func TestProposalCredentials(t *testing.T) {
	f := startLibraryFixture(t)
	w := seedWork(t, f.db, store.TitleInput{Text: "Proposal", Kind: domain.TitleOriginal, Provenance: "manual"})
	id := seedEdition(t, f.db, w, domain.KindManga)
	h := New(f.service, nil).StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("owner"), nil }})
	issue := func(role string) string {
		_, tok, err := f.db.ManageClient(t.Context(), "issue", store.ClientProfile{Name: "private-label", Profile: role})
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	helper, reader := issue("assistant"), issue("reader")
	call := func(key, name string, in wireObject, fail bool) wireObject {
		t.Helper()
		return credentialCall(t, h, key, name, in, 200, fail)
	}
	edits := []wireObject{{"edition_id": id, "base_revision": 0, "operation": "rating_set", "rating": 8}}
	req := wireObject{"edits": edits, "request_id": "one"}
	call(reader, "propose_edits", req, true)
	p := call(helper, "propose_edits", req, false)
	if p["profile"] != "assistant" || p["status"] != "pending" {
		t.Fatal("not pending")
	}
	intent := wireObject{"edits": edits}
	token := call(helper, "preview_edits", intent, false)["token"]
	direct := wireObject{"intent": intent, "request_id": "direct", "token": token, "confirm": true}
	call(helper, "confirm_edits", direct, true)
	choice := wireObject{"seq": p["seq"], "version": p["version"], "confirm": true, "action": "approve"}
	call(helper, "decide_proposal", choice, true)
	if got := call(reader, "list_proposals", wireObject{}, false); len(got["items"].([]any)) != 0 {
		t.Fatal("foreign pending proposal")
	}
	lock := call("owner", "preview_access", wireObject{"action": "lock", "work_id": w}, false)
	call("owner", "confirm_access", wireObject{"preview": lock, "confirm": true}, false)
	call("owner", "decide_proposal", choice, true)
	web := domain.Command(t.Context(), domain.Web)
	v, err := f.db.Policy(web, w)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.ApplyPolicy(web, store.PolicyChange{Action: "unlock", WorkID: w}, v.Revision); err != nil {
		t.Fatal(err)
	}
	if call("owner", "decide_proposal", choice, false)["status"] != "applied" {
		t.Fatal("not applied")
	}
	edits[0]["base_revision"] = 1
	edits[0]["rating"] = 9
	direct["token"] = call("owner", "preview_edits", intent, false)["token"]
	call("owner", "confirm_edits", direct, false)
	e, err := f.db.GetEdition(t.Context(), id)
	if err != nil || e.Revision != 2 || *e.Rating.Value != 9 {
		t.Fatal("full direct edit unavailable")
	}
	t.Log("assistant submitted only, reader denied, full approved 8 and wrote 9 directly")
}
