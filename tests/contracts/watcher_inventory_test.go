package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/importer"
)

func watcherFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("release-watcher/v1/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// These are executable examples for the proposed inventory tool. Production
// transport and checkpoint persistence belong to separate tasks.
type watchBinding struct {
	Watch       string `json:"watch_id"`
	Publication string `json:"publication_id"`
	Source      string `json:"source_id"`
	Work        string `json:"external_work_reference"`
}

var fixtureBinding = watchBinding{"watch_fixture", "pub_fixture", "src_fixture", "ncode:N1234A"}

type inventoryItem struct {
	ExternalID string     `json:"external_id"`
	Number     int        `json:"number"`
	Kind       string     `json:"kind"`
	Title      string     `json:"title"`
	Order      int        `json:"order"`
	Removed    *bool      `json:"removed"`
	UpdatedAt  *time.Time `json:"updated_at"`
}

type inventoryPage struct {
	Request struct {
		Watch      string `json:"watch_id"`
		After      string `json:"after,omitempty"`
		Generation string `json:"generation,omitempty"`
		Limit      int    `json:"limit"`
	} `json:"request"`
	Result struct {
		IsError bool `json:"isError,omitempty"`
		Content struct {
			watchBinding
			Schema     string          `json:"schema_version"`
			Canonical  string          `json:"canonical_source"`
			Generation string          `json:"generation"`
			Complete   *bool           `json:"complete"`
			Total      int             `json:"total_count"`
			ObservedAt time.Time       `json:"observed_at"`
			Next       string          `json:"next_cursor"`
			Items      []inventoryItem `json:"items"`
		} `json:"structuredContent"`
	} `json:"result"`
}

func inventoryExample(t *testing.T, name string) inventoryPage {
	t.Helper()
	raw := watcherFixture(t, "inventory-"+name)
	var p inventoryPage
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	checkWireRoundTrip(t, raw, p)
	return p
}

func checkWireRoundTrip(t *testing.T, raw []byte, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := importer.CanonicalJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, err := importer.CanonicalJSON(encoded)
	if err != nil || expected != got {
		t.Fatalf("wire fields changed on round trip: %v", err)
	}
}

// The synthetic Narou example only offers numbered chapters. Never create
// download requests from a count, an observed prefix, or mixed generations.
func completeInventory(pages []inventoryPage) ([]inventoryItem, error) {
	var result []inventoryItem
	var next, generation string
	ids := map[string]bool{}
	cursors := map[string]bool{}
	for i, page := range pages {
		req, p := page.Request, page.Result.Content
		if page.Result.IsError || req.Watch != fixtureBinding.Watch || p.watchBinding != fixtureBinding ||
			p.Canonical != "narou/n1234a" || p.Schema != "1.0" || p.Generation == "" || p.ObservedAt.IsZero() {
			return nil, errors.New("wrong identity, version or tool outcome")
		}
		if p.Complete == nil || !*p.Complete || p.Total < 0 || req.Limit < 1 || req.Limit > 100 || len(p.Items) > req.Limit || p.Items == nil {
			return nil, errors.New("partial inventory or invalid page bounds")
		}
		if req.After != next || req.Generation != generation || (i > 0 && (next == "" || p.Generation != generation ||
			p.Total != pages[0].Result.Content.Total || !p.ObservedAt.Equal(pages[0].Result.Content.ObservedAt))) {
			return nil, errors.New("inventory discontinuity")
		}
		if p.Next != "" && (cursors[p.Next] || len(p.Items) == 0) {
			return nil, errors.New("cursor did not advance")
		}
		cursors[p.Next] = true
		generation, next = p.Generation, p.Next
		for _, item := range p.Items {
			if item.Kind != "chapter" || item.Number < 1 || item.Removed == nil ||
				item.ExternalID != "N1234A/"+strconv.Itoa(item.Number) || ids[item.ExternalID] ||
				(len(result) > 0 && result[len(result)-1].Order >= item.Order) {
				return nil, fmt.Errorf("inconsistent release %q", item.ExternalID)
			}
			ids[item.ExternalID] = true
			result = append(result, item)
		}
	}
	if len(pages) == 0 || next != "" || len(result) != pages[0].Result.Content.Total {
		return nil, errors.New("unfinished inventory")
	}
	return result, nil
}

func TestWatcherSilentBaseline(t *testing.T) {
	_, events, err := decodeEventTool(watcherFixture(t, "events-empty"))
	if err != nil || len(events.Events) != 0 {
		t.Fatalf("expected silent baseline: %+v %v", events, err)
	}
	partial := inventoryExample(t, "partial")
	if len(partial.Result.Content.Items) != 1 || partial.Result.Content.Total != 211 {
		t.Fatal("lost partial counts")
	}
	if got, err := completeInventory([]inventoryPage{partial}); err == nil || len(got) != 0 {
		t.Fatal("partial observation authorized backfill")
	}
	pages := []inventoryPage{inventoryExample(t, "page1"), inventoryExample(t, "page2"), inventoryExample(t, "page3")}
	items, err := completeInventory(pages)
	if err != nil || len(items) != 211 {
		t.Fatalf("full inventory %d: %v", len(items), err)
	}
	for i, item := range items {
		if item.Number != i+1 || *item.Removed || item.ExternalID != fmt.Sprintf("N1234A/%d", i+1) {
			t.Fatalf("release %d: %+v", i, item)
		}
	}
	// Order is independent of numeric continuity, including tombstones.
	one := pages[0]
	one.Result.Content.Next = ""
	one.Result.Content.Total = 2
	removed := true
	one.Result.Content.Items = []inventoryItem{items[0], items[6]}
	one.Result.Content.Items[1].Removed = &removed
	sparse, err := completeInventory([]inventoryPage{one})
	if err != nil || len(sparse) != 2 || sparse[1].Number != 7 || !*sparse[1].Removed {
		t.Fatalf("sparse result %v: %v", sparse, err)
	}
}

func TestWatcherInventoryRejectsMixedPages(t *testing.T) {
	for _, tc := range []struct{ name, old, new string }{
		{"major", "1.0", "2.0"},
		{"watch", "watch_fixture", "watch_foreign"},
		{"publication", "pub_fixture", "pub_foreign"},
		{"source", "src_fixture", "src_foreign"},
		{"ncode", "ncode:N1234A", "ncode:N1234B"},
		{"mapping", "narou/n1234a", "narou/n9876b"},
		{"generation", "g1", "g2"},
		{"response generation only", `"generation": "g1",`, `"generation": "g2",`},
		{"cursor", "key-A", "unknown"},
		{"repeat cursor", "key-B", "key-A"},
		{"release mismatch", "N1234A/101", "N1234A/100"},
		{"duplicate release", `"N1234A/101", "number": 101`, `"N1234A/100", "number": 100`},
		{"page too large", `"limit": 100`, `"limit": 99`},
		{"tool error", `"structuredContent":`, `"isError":true,"structuredContent":`},
		{"partial", "true", "false"},
		{"count", `"total_count": 211`, `"total_count": 212`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := watcherFixture(t, "inventory-page2")
			modified := bytes.ReplaceAll(raw, []byte(tc.old), []byte(tc.new))
			if bytes.Equal(raw, modified) {
				t.Fatal("mutation missed fixture")
			}
			var mixed inventoryPage
			if err := json.Unmarshal(modified, &mixed); err != nil {
				t.Fatal(err)
			}
			pages := []inventoryPage{inventoryExample(t, "page1"), mixed, inventoryExample(t, "page3")}
			if got, err := completeInventory(pages); err == nil || len(got) != 0 {
				t.Fatal("accepted mixed inventory")
			}
		})
	}
	if got, err := completeInventory([]inventoryPage{inventoryExample(t, "page1")}); err == nil || len(got) != 0 {
		t.Fatal("exposed interrupted prefix")
	}
}
