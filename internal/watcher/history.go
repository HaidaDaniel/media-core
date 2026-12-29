package watcher

import (
	"sort"
	"time"
)

// Allow only the public counters and outcomes. Error messages and upstream
// diagnostics are deliberately not part of the session API.
type ScanSummary struct {
	Started  time.Time `json:"started_at"`
	Finished time.Time `json:"finished_at"`
	Result   string    `json:"result"`
	Events   int       `json:"events_created"`
}

func recentScans(rows []ScanSummary) []ScanSummary {
	out := make([]ScanSummary, 0, 10)
	for _, row := range rows {
		if row.Started.IsZero() || row.Finished.Before(row.Started) || row.Events < 0 {
			continue
		}
		switch row.Result {
		case "baseline", "ok", "unchanged", "error":
		default:
			row.Result = "unknown"
		}
		out = append(out, row)
		if len(out) == 10 {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Finished.After(out[j].Finished) })
	return out
}
