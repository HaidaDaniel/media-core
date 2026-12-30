package mcp

import (
	"encoding/json"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestMCPChangeTarget(t *testing.T) {
	f := startLibraryFixture(t)
	w := seedWork(t, f.db, store.TitleInput{Text: "Changes", Kind: domain.TitleOriginal, Provenance: "manual"})
	a := seedEdition(t, f.db, w, domain.KindManga)
	b := seedEdition(t, f.db, w, domain.KindAnime)
	member := map[string]any{"edition_id": a, "base_revision": 0, "operation": "rating_set", "rating": 8}
	intent := map[string]any{"edits": []map[string]any{member}}
	p := callTool(t, f, "preview_edits", intent)
	var result map[string]any
	if p.IsError || json.Unmarshal([]byte(resultText(t, p)), &result) != nil {
		t.Fatal("preview failed")
	}
	req := map[string]any{"intent": intent, "token": result["token"], "confirm": true, "request_id": "change"}
	member["edition_id"] = b
	denied := callTool(t, f, "confirm_edits", req)
	if !denied.IsError || json.Unmarshal([]byte(resultText(t, denied)), &result) != nil || result["details"].(map[string]any)["reason"] != "stale" {
		t.Fatal("changed edition accepted")
	}
	member["edition_id"] = a
	if ok := callTool(t, f, "confirm_edits", req); ok.IsError {
		t.Fatal(resultText(t, ok))
	}
	for id, rev := range map[string]int64{a: 1, b: 0} {
		e, err := f.db.GetEdition(t.Context(), id)
		if err != nil || e.Revision != rev {
			t.Fatal(err, e.Revision)
		}
	}
}
