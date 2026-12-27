package watcher

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestScanReadBackAndBinding(t *testing.T) {
	allow := func(context.Context) bool { return true }
	row := show(t.Context(), map[string]any{"watch_id": bound.WatchID}).(map[string]any)
	watch := row["watch"].(map[string]any)
	watch["last_error_category"] = testToken
	watch["can_scan"] = true
	row["observation"] = map[string]bool{"complete": false}
	ro := stub(t, map[string]toolFunc{"get_watch": constant(row)})
	detail, err := ro.Show(t.Context(), bound.WatchID)
	if err != nil || detail.Watch.CanScan || detail.Watch.Complete == nil || *detail.Watch.Complete || !detail.Watch.CheckFailed {
		t.Fatal(detail, err)
	}
	raw, _ := json.Marshal(detail.Watch)
	if strings.Contains(string(raw), testToken) {
		t.Fatal("provider diagnostics exposed")
	}
	if _, err := ro.Scan(t.Context(), bound, allow); err != Unsupported {
		t.Fatal(err)
	}

	var calls atomic.Int32
	c := stub(t, map[string]toolFunc{"get_watch": constant(row), "scan_watch": func(_ context.Context, args map[string]any) any {
		calls.Add(1)
		if len(args) != 1 || args["watch_id"] != bound.WatchID {
			t.Error(args)
		}
		return map[string]any{"watch_id": bound.WatchID, "publication_id": bound.PublicationID, "partial": false, "last_success_at": "2026-12-01T09:01:00Z", "next_allowed_at": "2026-12-01T09:02:00Z", "outcome": "baseline", "events_created": 0}
	}})
	wrong := bound
	wrong.Reference = "ncode:N2345A"
	if _, err := c.Scan(t.Context(), wrong, allow); err != Uncertain || calls.Load() != 0 {
		t.Fatal(err, calls.Load())
	}
	if _, err := c.Scan(t.Context(), bound, func(context.Context) bool { return false }); err != BindingChanged || calls.Load() != 0 {
		t.Fatal(err, calls.Load())
	}
	if _, err := c.Scan(t.Context(), bound, nil); err != BindingChanged || calls.Load() != 0 {
		t.Fatal(err, calls.Load())
	}
	result, err := c.Scan(t.Context(), bound, allow)
	if err != nil || result.Outcome != "baseline" || calls.Load() != 1 {
		t.Fatal(result, err, calls.Load())
	}
}

func TestScanRejectionsAndInvalidReplies(t *testing.T) {
	retry := "2026-12-01T09:02:00Z"
	last := "2026-12-01T09:01:00Z"
	for _, test := range []struct {
		code, outcome, want string
		fail                Failure
	}{
		{"scan_rate_limited", "skipped", "limited", RateLimited},
		{"mcp_rate_limited", "", "limited", RateLimited},
		{"source_policy_denied", "error", "failed", Denied},
		{"source_timeout", "error", "failed", TimedOut},
		{"source_failure", "error", "failed", ScanFailed},
		{"scan_interrupted", "", "unknown", ScanUnknown},
		{"", "other", "unknown", ScanUnknown},
		{"", "ok", "ok", ""},
	} {
		t.Run(test.code+"-"+test.outcome, func(t *testing.T) {
			data := map[string]any{"next_allowed_at": retry}
			if test.outcome != "" {
				data["watch_id"], data["publication_id"], data["outcome"] = bound.WatchID, bound.PublicationID, test.outcome
				data["last_success_at"], data["partial"], data["events_created"] = last, true, 0
				if test.outcome == "ok" {
					data["events_created"] = 1
				}
			}
			if test.code != "" {
				data["error"] = map[string]string{"code": test.code, "message": testToken}
			}
			var r scanWire
			err := decode(&mcp.CallToolResult{IsError: test.code != "", StructuredContent: data}, &r)
			v, err := r.result(bound, err)
			if v.Outcome != test.want || (test.fail != "" && err != test.fail) || (test.fail == "" && err != nil) {
				t.Fatal(v, err)
			}
			if v.Outcome != "unknown" && (v.NextAllowed == nil || v.NextAllowed.Format(time.RFC3339) != retry) {
				t.Fatal(v)
			}
			raw, _ := json.Marshal(v)
			if strings.Contains(string(raw), testToken) {
				t.Fatal("leaked producer error")
			}
			r.Publication = "unrelated"
			if bad, e := r.result(bound, err); e != ScanUnknown || bad.NextAllowed != nil || bad.LastSuccess != nil {
				t.Fatal("accepted wrong watch", bad, e)
			}
		})
	}
}
