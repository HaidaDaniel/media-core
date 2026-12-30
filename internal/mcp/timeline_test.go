package mcp

import (
	"encoding/json"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	"strings"
	"testing"
)

func TestMCPTimeline(t *testing.T) {
	f := startLibraryFixture(t)
	w := seedWork(t, f.db, store.TitleInput{Text: "Timeline", Kind: domain.TitleOriginal, Provenance: "manual"})
	ed := seedEdition(t, f.db, w, domain.KindManga)
	out := callTool(t, f, ToolRecordProgress, map[string]any{"request_id": "private-replay", "actor": map[string]any{"principal": "private-name", "origin": "agent"}, "edition_id": ed, "unit": "chapter", "position": "42", "expected_revision": 0})
	if out.IsError {
		t.Fatal(resultText(t, out))
	}
	out = callTool(t, f, ToolListChanges, map[string]any{"edition_id": ed, "type": "progress_recorded"})
	var list app.TimelinePage
	if out.IsError || json.Unmarshal([]byte(resultText(t, out)), &list) != nil || len(list.Items) != 1 || list.Items[0].After.Value != "chapter 42" || list.Items[0].Actor != "shared_owner" || strings.Contains(resultText(t, out), "private-") {
		t.Fatal(resultText(t, out))
	}
	out = callTool(t, f, ToolGetChange, map[string]any{"seq": list.Items[0].Seq})
	var d store.ChangeDetail
	if out.IsError || json.Unmarshal([]byte(resultText(t, out)), &d) != nil || d.Change.Seq != list.Items[0].Seq || strings.Contains(resultText(t, out), "private-") {
		t.Fatal(resultText(t, out))
	}
	if !callTool(t, f, ToolListChanges, map[string]any{"cursor": "bad"}).IsError || !callTool(t, f, ToolGetChange, map[string]any{"seq": 9999}).IsError {
		t.Fatal("invalid cursor or unknown seq accepted")
	}
}
