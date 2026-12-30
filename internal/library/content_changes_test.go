package library

import (
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestContentFailedJobReplay(t *testing.T) {
	st, db, root := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.Web)
	worker := domain.Command(t.Context(), domain.Runtime)
	if _, err := st.BindSource(ctx, "narou", "njob", "e1", "ja", "secret"); err != nil {
		t.Fatal(err)
	}
	req := DownloadJobInput{Provider: "narou", SourceID: "njob", MissingChapters: []int{5}, Trigger: "event", RequestedBy: "secret", MaxAttempts: 1}
	job, err := st.PlanAcquisitionJob(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := st.ClaimAcquisitionRun(worker, job.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = st.FinishAcquisitionRun(worker, run, "failed", "private diagnostic", "", "", "", nil, ""); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if i == 1 {
			again, err := st.PlanAcquisitionJob(domain.Command(t.Context(), domain.MCPStdio), req)
			if err != nil || again.ID != job.ID || again.Status != "failed" {
				t.Fatal(again.Status, err)
			}
		}
		var jobs, failures, revisions, events, files int
		err = db.DB().QueryRow("SELECT (SELECT count(*) FROM download_jobs),(SELECT count(*) FROM acquisition_runs WHERE status='failed'),(SELECT count(*) FROM content_revisions),(SELECT count(*) FROM change_log WHERE operation='download_changed')").Scan(&jobs, &failures, &revisions, &events)
		if err != nil {
			t.Fatal(err)
		}
		if err = filepath.WalkDir(root, func(_ string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				files++
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		t.Logf("replay=%d jobs=%d failures=%d revisions=%d files=%d transitions=%d", i, jobs, failures, revisions, files, events)
		if jobs != 1 || failures != 1 || revisions != 0 || files != 0 || events != 3 {
			t.Error("unexpected effects or history")
		}
	}
	if t.Failed() {
		return
	}
	var path string
	err = db.DB().QueryRow("SELECT group_concat(stage||'/'||job_status||'/'||actor||'/'||outcome,',' ORDER BY seq) FROM content_changes JOIN change_log USING(seq) WHERE job_id=? AND (run_id IS NULL OR run_id=?) AND item_count=1 AND undo='unavailable' AND work_id='w1' AND edition_id='e1'", job.ID, run.ID).Scan(&path)
	if err != nil || path != "queued/queued/shared_owner/applied,started/queued/system/applied,failed/failed/system/partial" {
		t.Fatal(path, err)
	}
}

func TestContentHistoryImportAndSelection(t *testing.T) {
	st, db, root := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.MCPHTTP)
	src, err := st.BindSource(ctx, "narou", "n9000ab", "e1", "ja", "Manual")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.BindSource(ctx, "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatal(err)
	}
	writeEntry(t, root, "private", map[string]string{"0001.txt": "first", "0002.txt": "second"})
	writeEntry(t, root, "bad", map[string]string{"oops": ""})
	if _, err := st.ImportInbox(ctx, importReq("bad")); err == nil {
		t.Fatal("accepted invalid import")
	}
	r, err := st.ImportInbox(ctx, importReq("private"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.ImportInbox(ctx, importReq("private")); err != nil {
		t.Fatal(err)
	}
	req := ImportExternalTranslationRequest{EditionID: "e1", Provider: "narou", SourceID: "n9000ab", Language: "ru", SourceRevision: r.RevisionID, Chapters: []InputChapter{chapter(1, "a"), chapter(2, "b")}}
	v, err := st.ImportExternalTranslation(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.ImportExternalTranslation(ctx, req); err != nil {
		t.Fatal(err)
	}
	if _, err := st.FinalizeTranslationVersion(ctx, "e1", v.ID); err == nil {
		t.Fatal("approved unaligned import")
	}
	v, err = st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: r.RevisionID})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 2, 1} {
		if _, err = st.PutTranslationChapter(ctx, v.ID, n, []byte("aligned"), ""); err != nil {
			t.Fatal(err)
		}
	}
	approved, err := st.FinalizeTranslationVersion(ctx, "e1", v.ID)
	if err != nil || approved.Status != "approved" {
		t.Fatal(err)
	}
	var stages string
	check := func(want string) {
		t.Helper()
		err := db.DB().QueryRow(`SELECT group_concat(stage||'/'||item_count||'/'||origin,',' ORDER BY seq)
 FROM content_changes JOIN change_log USING(seq) WHERE source_id=? AND channel='mcp_http' AND (revision IS NULL OR revision=?)`, src.SourceID, r.RevisionID).Scan(&stages)
		if err != nil || stages != want {
			t.Fatal(stages, err)
		}
	}
	before := "bound/0/command,import/2/import,imported_draft/2/import,draft/0/command,chapter/1/command,chapter/1/command,approved/2/command"
	check(before)
	order, err := st.ChapterOrder(ctx, src.SourceID, r.RevisionID, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, c, err := st.ReadTranslationChapter(ctx, "e1", v.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	choice := ChapterChoice{EditionID: "e1", SourceID: src.SourceID, Revision: r.RevisionID, Language: "ru", VersionID: v.ID, SourceSHA256: c.SourceSHA256, BlobSHA256: c.BlobSHA256, Key: order.Entries[0].Key}
	for i := 0; i < 2; i++ {
		if _, err := st.SelectChapter(ctx, choice); err != nil {
			t.Fatal(err)
		}
	}
	check(before + ",selected/1/command")
	for _, q := range []string{"UPDATE content_changes SET stage='draft'", "DELETE FROM content_changes", "INSERT OR REPLACE INTO content_changes SELECT * FROM content_changes"} {
		if _, err := db.DB().Exec(q); err == nil {
			t.Fatal(q)
		}
	}
}

func TestContentHistoryAtomicFailure(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.Web)
	if _, err := st.BindSource(ctx, "narou", "njob", "e1", "ja", "local"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec("CREATE TRIGGER omit_detail BEFORE INSERT ON content_changes BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateDownloadJob(ctx, "narou", "njob", []int{1}, "actor"); err == nil {
		t.Fatal("committed request")
	}
	if _, err := st.SetAcquisitionPolicy(ctx, "narou", "njob", "automatic", true); err == nil {
		t.Fatal("committed policy")
	}
	req := PublishRequest{Provider: "narou", SourceID: "njob", Language: "ja", Title: "local", Chapters: []InputChapter{chapter(1, "test")}}
	if _, err := st.PublishRevision(ctx, req); err == nil {
		t.Fatal("committed revision")
	}
	var count int
	if err := db.DB().QueryRow(`SELECT (SELECT count(*) FROM download_jobs)+(SELECT count(*) FROM acquisition_policies)+(SELECT count(*) FROM content_revisions)+(SELECT count(current_revision) FROM content_sources)+(SELECT count(*) FROM change_log)`).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if _, err := db.DB().Exec("DROP TRIGGER omit_detail"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := st.PublishRevision(ctx, req); err != nil {
			t.Fatal(err)
		}
		if _, err := st.SetAcquisitionPolicy(ctx, "narou", "njob", "automatic", true); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.DB().QueryRow("SELECT count(*) FROM content_changes WHERE stage='revision' OR (stage='policy' AND enabled=1 AND mode='automatic')").Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}

func TestContentHistoryRequeue(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.CLI)
	if _, err := st.BindSource(ctx, "narou", "njob", "e1", "ja", "local"); err != nil {
		t.Fatal(err)
	}
	job, err := st.CreateDownloadJob(ctx, "narou", "njob", []int{1}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = st.ClaimAcquisitionRun(ctx, job.ID, -time.Second); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err = st.RecoverStaleRuns(domain.Command(t.Context(), domain.Runtime)); err != nil {
			t.Fatal(err)
		}
	}
	run, _, err := st.ClaimAcquisitionRun(ctx, job.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = st.FinishAcquisitionRun(ctx, run, "completed", "", "", "", "fake", &DownloadJobResultView{Status: "completed"}, "hash"); err != nil {
		t.Fatal(err)
	}
	var path string
	err = db.DB().QueryRow("SELECT group_concat(stage||'/'||job_status,',' ORDER BY seq) FROM content_changes WHERE job_id=? AND revision IS NULL", job.ID).Scan(&path)
	if err != nil || path != "queued/queued,started/queued,interrupted/queued,started/queued,completed/completed" {
		t.Fatal(path, err)
	}
}
func TestContentHistoryInboxLanguage(t *testing.T) {
	st, db, root := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.CLI)
	if _, err := st.BindSource(ctx, "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatal(err)
	}
	writeEntry(t, root, "in", map[string]string{"0001.txt": "x"})
	req := importReq("in")
	req.Language = "fr"
	if _, err := st.ImportInbox(ctx, req); err != nil {
		t.Fatal(err)
	}
	var inventory, recorded string
	err := db.DB().QueryRow("SELECT json_extract(r.inventory_json,'$.language'), c.language FROM content_changes c JOIN content_revisions r ON c.revision=r.revision_id AND c.source_id=r.source_id WHERE c.stage='import'").Scan(&inventory, &recorded)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("revision language", inventory, "history", recorded)
	if recorded != inventory {
		t.Error("history language disagrees with imported revision")
	}
}
func TestContentHistoryAtomicAcquisition(t *testing.T) {
	st, db, _ := newTestStore(t)
	ctx := domain.Command(t.Context(), domain.Web)
	worker := domain.AsImport(domain.Command(t.Context(), domain.CLI))
	if _, err := st.BindSource(ctx, "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatal(err)
	}
	job, err := st.CreateDownloadJob(ctx, "narou", "n9000ab", []int{1}, "test")
	if err != nil {
		t.Fatal(err)
	}
	run, _, err := st.ClaimAcquisitionRun(worker, job.ID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec("CREATE TRIGGER ignore_completion BEFORE INSERT ON content_changes WHEN NEW.stage='completed' BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	publish := func() (PublishResult, error) {
		return st.CommitAcquisition(worker, AcquisitionReceipt{Run: run, Result: DownloadJobResultView{Status: "completed"}}, []InputChapter{chapter(1, "x")}, nil, "", Provenance{RequestSHA256: job.RequestSHA256})
	}
	if _, err := publish(); err == nil {
		t.Fatal("accepted ignored completion history")
	}
	var staged, completed int
	if err := db.DB().QueryRow("SELECT (SELECT count(*) FROM content_revisions), (SELECT count(*) FROM content_changes WHERE stage='completed')").Scan(&staged, &completed); err != nil || staged != 0 || completed != 0 {
		t.Fatal(staged, completed, err)
	}
	if _, err := db.DB().Exec("DROP TRIGGER ignore_completion"); err != nil {
		t.Fatal(err)
	}
	result, err := publish()
	if err != nil {
		t.Fatal(err)
	}
	var stage string
	var n int
	err = db.DB().QueryRow("SELECT group_concat(c.stage,',' ORDER BY seq),count(DISTINCT group_id) FROM content_changes c JOIN change_log USING(seq) WHERE c.revision=?", result.RevisionID).Scan(&stage, &n)
	if err != nil || n != 1 {
		t.Fatal(err, n)
	}
	t.Log("after retry", stage, "groups", n)
	if stage != "revision,completed" {
		t.Error("acquisition was not an inbox import")
	}
}
