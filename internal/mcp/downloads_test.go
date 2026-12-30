package mcp

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type planEnv struct {
	*inventoryEnv
	lib     *library.Store
	edition string
}
type planArgs = map[string]any

func sparsePlan(t *testing.T) *planEnv {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	w := seedWork(t, e.db, store.TitleInput{Text: "Sparse", Kind: domain.TitleOriginal, Provenance: "manual"})
	ed := seedEdition(t, e.db, w, domain.KindWebNovel)
	st, err := library.New(e.db.DB(), e.root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.BindSource(e.ctx, "narou", "n1234a", ed, "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	grant, err := e.db.BindReleaseBinding(e.ctx, "release-watcher", "pub", ed, "owner", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	link, err := st.ConfirmWatch(e.ctx, library.WatchIdentity{Producer: "release-watcher", WatchID: "watch", PublicationID: "pub", RemoteSourceID: "source", Provider: "narou", SourceID: "n1234a", EditionID: ed}, true)
	if err != nil {
		t.Fatal(err)
	}
	link, err = st.ObserveWatch(e.ctx, link, library.WatchObservation{State: "active"})
	if err != nil {
		t.Fatal(err)
	}
	snap := library.WatchInventory{Complete: true, Generation: "sparse", ObservedAt: time.Now(), Total: 4}
	for i, n := range []int{1, 7, 84, 210} {
		snap.Chapters = append(snap.Chapters, library.InventoryChapter{Number: n, ExternalID: fmt.Sprintf("N1234A/%d", n), Position: int64(i + 1), Removed: n == 84})
	}
	if _, err = st.ApplyWatchInventory(e.ctx, link, grant.ID, snap); err != nil {
		t.Fatal(err)
	}
	return &planEnv{inventoryEnv: e, lib: st, edition: ed}
}
func (e *planEnv) plan() library.DownloadPlan {
	var p library.DownloadPlan
	inventoryDecode(e.t, e.call("get_download_plan", planArgs{"edition_id": e.edition, "source_id": "n1234a"}), &p)
	return p
}
func (e *planEnv) job(id string) jobStatusView {
	var j jobStatusView
	inventoryDecode(e.t, e.call(ToolGetLibraryJob, planArgs{"job_id": id}), &j)
	return j
}
func (e *planEnv) request(intent library.DownloadIntent) library.DownloadReceipt {
	var r library.DownloadReceipt
	inventoryDecode(e.t, e.call("request_downloads", planArgs{"edition_id": e.edition, "source_id": "n1234a", "intent": intent}), &r)
	return r
}
func TestMCPSparseDownload(t *testing.T) {
	e := sparsePlan(t)
	p := e.plan()
	if p.State != "ready" || len(p.Jobs) != 0 || p.Missing != 3 || p.Removed != 1 || len(p.Chapters) != 4 || p.Chapters[2].Number != 210 || !p.Chapters[3].Removed {
		t.Fatal(p)
	}
	a := library.DownloadIntent{IntentID: "selected", PlanID: p.PlanID, Confirm: true, Action: "selected", Chapters: []int{210, 1}}
	r := e.request(a)
	if r.Queued != 2 || len(r.Jobs) != 1 || !slices.Equal(e.request(a).Jobs, r.Jobs) {
		t.Fatal(r)
	}
	id := r.Jobs[0]
	j := e.job(id)
	if j.Status != "queued" || j.Attempts != 0 || !slices.Equal(j.MissingChapters, []int{1, 210}) {
		t.Fatal(j)
	}
	a.IntentID = "changed"
	if !e.call("request_downloads", planArgs{"edition_id": e.edition, "source_id": "n1234a", "intent": a}).IsError {
		t.Fatal("stale approval")
	}
	// Simulate one failed worker locally. Only chapter 1 reaches publication.
	run, _, err := e.lib.ClaimAcquisitionRun(e.ctx, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.lib.FinishAcquisitionRun(e.ctx, run, "failed", "synthetic failure", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	if err = e.lib.FailStagedAttempt(e.ctx, run, "failed"); err != nil {
		t.Fatal(err)
	}
	inventoryBindAndPublish(t, e.inventoryEnv, e.edition, "n1234a", "ja", "Book", map[int]string{1: "verified"})
	p = e.plan()
	if len(p.Jobs) != 1 || len(p.Runs) != 1 || p.Jobs[0].FailureID == "" {
		t.Fatal(p)
	}
	b := library.DownloadIntent{IntentID: "retry", PlanID: p.PlanID, Confirm: true, Action: "retry", JobID: id, FailureID: p.Jobs[0].FailureID}
	retry := e.request(b)
	if retry.Present != 1 || retry.Queued != 1 || len(retry.Jobs) != 1 || !slices.Equal(e.job(retry.Jobs[0]).MissingChapters, []int{210}) || !slices.Equal(e.request(b).Jobs, retry.Jobs) {
		t.Fatal(retry)
	}
	t.Log("[1,210] queued once, one simulated failure, chapter 1 published, retry queued [210]")
}

func TestMCPDownloadRace(t *testing.T) {
	e := sparsePlan(t)
	p := e.plan()
	type answer struct {
		result *sdk.CallToolResult
		err    error
	}
	responses := make(chan answer, 2)
	start := make(chan struct{})
	for _, id := range []string{"intent-one", "intent-two"} {
		go func() {
			<-start
			intent := library.DownloadIntent{IntentID: id, PlanID: p.PlanID, Confirm: true, Action: "selected", Chapters: []int{210}}
			out, err := e.session.CallTool(e.ctx, &sdk.CallToolParams{Name: "request_downloads", Arguments: planArgs{"edition_id": e.edition, "source_id": "n1234a", "intent": intent}})
			responses <- answer{out, err}
		}()
	}
	close(start)
	queued := 0
	for range 2 {
		a := <-responses
		if a.err != nil {
			t.Fatal(a.err)
		}
		if !a.result.IsError {
			var r library.DownloadReceipt
			inventoryDecode(t, a.result, &r)
			queued += r.Queued
		}
	}
	after := e.plan()
	if len(after.Jobs) != 1 || queued != 1 || !slices.Equal(e.job(after.Jobs[0].ID).MissingChapters, []int{210}) {
		t.Fatal(queued, after)
	}
	t.Log("two intents for 210 queued one chapter in one job")
}

func TestMCPDownloadPolicyAndHistory(t *testing.T) {
	e := sparsePlan(t)
	for _, bad := range []planArgs{{"edition_id": e.edition, "source_id": "unknown"}, {"edition_id": e.edition, "source_id": "n1234a", "page": 0}, {"edition_id": e.edition, "source_id": "n1234a", "jobs_before": "missing"}} {
		if !e.call("get_download_plan", bad).IsError {
			t.Fatal("bad plan accepted", bad)
		}
	}
	req := planArgs{"provider": "narou", "source_id": "n1234a", "missing_chapters": []int{1}, "confirm": false}
	if !e.call("create_download_job", req).IsError {
		t.Fatal("implicit job")
	}
	req["confirm"] = true
	for i := 1; i <= 11; i++ {
		req["missing_chapters"] = []int{i}
		var j jobStatusView
		inventoryDecode(t, e.call("create_download_job", req), &j)
		if j.Status != "queued" || j.Trigger != "manual" || j.Attempts != 0 {
			t.Fatal(j)
		}
		if !reflect.DeepEqual(e.job(j.ID), j) {
			t.Fatal("creation and lookup differ")
		}
		run, _, err := e.lib.ClaimAcquisitionRun(e.ctx, j.ID, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if err = e.lib.FinishAcquisitionRun(e.ctx, run, "failed", "synthetic failure", "", "", "", nil, ""); err != nil {
			t.Fatal(err)
		}
		if err = e.lib.FailStagedAttempt(e.ctx, run, "failed"); err != nil {
			t.Fatal(err)
		}
	}
	p := e.plan()
	if len(p.Jobs) != 10 || len(p.Runs) != 10 || p.NextJobs == "" || p.NextRuns == "" {
		t.Fatal("missing continuation")
	}
	for _, jobs := range []bool{true, false} {
		args := planArgs{"edition_id": e.edition, "source_id": "n1234a"}
		if jobs {
			args["jobs_before"] = p.NextJobs
		} else {
			args["runs_before"] = p.NextRuns
		}
		var next library.DownloadPlan
		inventoryDecode(t, e.call("get_download_plan", args), &next)
		if jobs && (len(next.Jobs) != 1 || !reflect.DeepEqual(next.Runs, p.Runs)) || !jobs && (len(next.Runs) != 1 || !reflect.DeepEqual(next.Jobs, p.Jobs)) {
			t.Fatal("cursors interfered")
		}
	}
	policy := planArgs{"provider": "narou", "source_id": "n1234a", "mode": "automatic", "enabled": false, "confirm": false}
	if !e.call("set_acquisition_policy", policy).IsError {
		t.Fatal("implicit policy")
	}
	policy["confirm"] = true
	var saved library.AcquisitionPolicy
	for range 2 {
		inventoryDecode(t, e.call("set_acquisition_policy", policy), &saved)
	}
	if saved.Mode != "automatic" || saved.Enabled {
		t.Fatal(saved)
	}
	policy["mode"] = "manual"
	policy["enabled"] = true
	inventoryDecode(t, e.call("set_acquisition_policy", policy), &saved)
	var count int
	if err := e.db.DB().QueryRow("SELECT COUNT(*) FROM change_log WHERE operation='acquisition_policy_changed' AND channel='mcp_stdio'").Scan(&count); err != nil || count != 2 || saved.Mode != "manual" || !saved.Enabled {
		t.Fatal(count, err, saved)
	}
}
