package httpapi

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestBrowserDownloadPlan(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	ctx := t.Context()
	_, edition := seedWork(t, svc, "plan-edition", []store.TitleInput{titleInput("Example", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	_, other := seedWork(t, svc, "other-edition", []store.TitleInput{titleInput("Other", domain.TitleOriginal)}, appKind(domain.KindWebNovel))
	lib, err := library.New(db.DB(), filepath.Join(filepath.Dir(srv.cfg.StateDir), "library"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.BindSource(ctx, "narou", "n1234a", *edition, "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/library-browser/editions/" + *edition + "/downloads/n1234a"
	get := func() map[string]any {
		t.Helper()
		res, raw := doJSON(t, srv, http.MethodGet, path, headers, nil)
		if strings.Contains(string(raw), "private") || strings.Contains(string(raw), srv.cfg.StateDir) {
			t.Fatal("exposed internal error")
		}
		return expectSuccess(t, res, raw)
	}
	if state := get()["state"]; state != "unlinked" {
		t.Fatal(state)
	}
	grant, err := db.BindReleaseBinding(ctx, "release-watcher", "pub", *edition, "owner", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	link, err := lib.ConfirmWatch(ctx, library.WatchIdentity{Producer: "release-watcher", WatchID: "watch", PublicationID: "pub", RemoteSourceID: "source", Provider: "narou", SourceID: "n1234a", EditionID: *edition}, true)
	if err != nil {
		t.Fatal(err)
	}
	link, err = lib.ObserveWatch(ctx, link, library.WatchObservation{State: "active"})
	if err != nil {
		t.Fatal(err)
	}
	if state := get()["state"]; state != "awaiting_inventory" {
		t.Fatal(state)
	}
	snapshot := library.WatchInventory{Complete: true, Generation: "g1", ObservedAt: time.Now(), Total: 4}
	for i, n := range []int{1, 3, 9, 42} {
		snapshot.Chapters = append(snapshot.Chapters, library.InventoryChapter{Number: n, ExternalID: fmt.Sprintf("N1234A/%d", n), Position: int64(i + 1), Removed: n == 9})
	}
	if _, err := lib.ApplyWatchInventory(ctx, link, grant.ID, snapshot); err != nil {
		t.Fatal(err)
	}
	view := get()
	if view["state"] != "ready" || view["available"] != float64(3) || view["missing"] != float64(3) || view["removed"] != float64(1) {
		t.Fatal(view)
	}
	payload := map[string]any{"intent_id": "intent-a", "confirm": true, "action": "missing", "plan_id": view["plan_id"]}
	check := func(method, url string, h map[string]string, body any, code int) {
		t.Helper()
		res, raw := doJSON(t, srv, method, url, h, body)
		if res.StatusCode != code {
			t.Fatal(res.StatusCode, code, string(raw))
		}
	}
	check("GET", path, nil, nil, 401)
	check("GET", path, bearer(createKey(t, svc, "library:read")), nil, 401)
	check("GET", path+"?page=1&page=1", headers, nil, 400)
	otherPath := strings.Replace(path, *edition, *other, 1)
	check("GET", otherPath, headers, nil, 404)
	check("POST", otherPath, headers, payload, 404)
	check("POST", path, map[string]string{"Cookie": headers["Cookie"]}, payload, 403)
	post := func() string {
		t.Helper()
		res, raw := doJSON(t, srv, http.MethodPost, path, headers, payload)
		data := expectSuccess(t, res, raw)
		return data["jobs"].([]any)[0].(string)
	}
	id := post()
	if post() != id {
		t.Fatal("replayed request changed job")
	}
	job, err := lib.GetDownloadJob(ctx, id)
	if err != nil || fmt.Sprint(job.MissingChapters) != "[1 3 42]" {
		t.Fatal(job, err)
	}
	payload["intent_id"] = "intent-b"
	check("POST", path, headers, payload, 409)
	run, _, err := lib.ClaimAcquisitionRun(ctx, id, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.FinishAcquisitionRun(ctx, run, "failed", "/private/path", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	if err := lib.FailStagedAttempt(ctx, run, "/private/path"); err != nil {
		t.Fatal(err)
	}
	view = get()
	history := view["jobs"].([]any)[0].(map[string]any)
	if history["status"] != "failed" || len(view["runs"].([]any)) != 1 {
		t.Fatal(view)
	}
	payload = map[string]any{"intent_id": "retry", "confirm": true, "action": "retry", "plan_id": view["plan_id"], "job_id": id, "failure_id": history["failure_id"]}
	retry := post()
	if retry == id || post() != retry {
		t.Fatal("retry must have a new stable identity")
	}
	if _, err := lib.GetDownloadJob(ctx, retry); err != nil {
		t.Fatal(err)
	}
	if jobs, err := lib.ListDownloadJobs(ctx, "", 10); err != nil || len(jobs) != 2 {
		t.Fatal(jobs, err)
	}
	if err := lib.FinishAcquisitionRun(ctx, run, "failed", "late", "", "", "", nil, ""); err == nil {
		t.Fatal("old attempt accepted")
	}
	if j, err := lib.GetDownloadJob(ctx, retry); err != nil || j.Status != "queued" || j.Attempts != 0 {
		t.Fatal(j, err)
	}

	if _, _, err := lib.ClaimDispatch(ctx, retry, -time.Minute, library.Dispatch{Scheduled: true}); err != nil {
		t.Fatal(err)
	}
	view = get()
	payload = map[string]any{"intent_id": "expired", "confirm": true, "action": "missing", "plan_id": view["plan_id"]}
	check("POST", path, headers, payload, 409)
	if n, err := lib.RecoverStaleRuns(ctx); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if v := get(); v["active"] != float64(3) {
		t.Fatal(v)
	}

	machine := bearer(createKey(t, svc, store.ScopeDownloaderWrite))
	check("POST", "/api/v1/library/download-jobs/"+retry+"/result", machine, map[string]any{"status": "failed", "error": "late"}, 409)
	if old, err := lib.GetDownloadJob(ctx, retry); err != nil || old.Attempts != 1 || old.Status != "queued" {
		t.Fatal(old, err)
	}
}
