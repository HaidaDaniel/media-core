package app

import (
	"encoding/json"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestLinkChangeMixedEnvelope(t *testing.T) {
	s := newTestService(t)
	read := func(name string) map[string]any {
		var env struct {
			Data struct{ Events []map[string]any }
		}
		if err := json.Unmarshal(loadImportFixture(t, name), &env); err != nil {
			t.Fatal(err)
		}
		return env.Data.Events[0]
	}
	events := []map[string]any{read("envelope_valid.json"), read("envelope_replay.json"), read("envelope_conflict.json"), read("envelope_valid.json")}
	events[3]["event_id"] = "evt_000000000000000002"
	events[3]["publication_id"] = "second"
	raw, err := json.Marshal(map[string]any{"schema_version": "1.0", "ok": true, "data": map[string]any{"events": events}})
	if err != nil {
		t.Fatal(err)
	}
	w := mustCreateWork(t, s, "Bound")
	e := addEdition(t, s, w.ID, domain.KindManga)
	if _, err := s.db.BindReleaseBinding(t.Context(), "release-watcher", "second", e.ID, "owner", testNow()); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		result, err := s.ImportEvents(domain.Command(t.Context(), domain.MCPHTTP), importReq(raw))
		if err != nil || result.Imported != 2-i*2 || result.Replayed != 1+i*2 || result.Conflicts != 1 || len(result.Items) != 4 || !result.Items[0].Pending || result.Items[3].Pending {
			t.Fatal(result, err)
		}
	}
	var count, groups, pending, bound int
	if err := s.db.DB().QueryRow(`SELECT count(*),count(DISTINCT c.group_id),count(*) FILTER(WHERE c.work_id IS NULL),count(*) FILTER(WHERE c.edition_id=?)
 FROM change_log c JOIN import_events i ON c.record_id=i.id
 WHERE c.channel='mcp_http' AND c.origin='import' AND c.operation='release_imported'`, e.ID).Scan(&count, &groups, &pending, &bound); err != nil || count != 2 || groups != 1 || pending != 1 || bound != 1 {
		t.Fatal("accepted,groups,pending,bound", count, groups, pending, bound, err)
	}
	t.Log("2 accepted, 1 repeated, 1 conflict; replay 0 accepted, 3 repeated, 1 conflict; 2 events in 1 group")
}
