//go:build linux

package acceptance

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// The coordinator never receives a systemd controller. Only disk topology is
// synthetic inside PairedBackup. The local Go binary actually creates and
// verifies its v3 archive, including an isolated restore via --stage-pair.
const pairedRehearsal = `
import json,sys,time
from pathlib import Path
sys.path.insert(0,sys.argv[1])
import paired_backup as pair
import paired_window as window
binary,state,library,dest,records=map(Path,sys.argv[2:])
cfg=pair.Config(binary,state,library,dest,pair.identity(state),pair.identity(library)+":"+"a"*64,pair.identity(dest))
# Inject topology only. Real private trees, markers, space, Go capture and staging.
job=pair.PairedBackup(cfg, disks=lambda root:{root})
initial={window.TIMERS[0],window.TIMERS[1],window.WRITERS[0]}
class Local:
    unhealthy=False
    def __init__(self):
        self.active_set=set(initial)
    def active(self,unit,timeout=25):
        return unit in self.active_set
    def change(self,action,unit,timeout=25):
        assert unit in initial
        if action=="stop":
            self.active_set.remove(unit)
        else:
            self.active_set.add(unit)
    def healthy(self,unit):
        window.require(not self.unhealthy and unit in self.active_set,"health_"+unit)
local=Local()
mode="normal"
def backup(action,timeout,check,name=None):
    check()
    if action=="preflight":
        return job.preflight()
    if action=="capture":
        assert not local.active_set
        if mode=="signal":
            run.interrupt()
            check()
        if mode=="health":
            local.unhealthy=True
        return job.capture()
    assert action=="verify" and local.active_set==initial
    result=job.verify(name)
    assert result["removed"]==0
    return result
run=window.Window(records,local,backup,True)
start=time.monotonic()
report=run.execute("run")
elapsed=time.monotonic()-start
assert report["status"]=="verified",report.get("reason")
name=report["name"]
receipt=(dest/name/pair.RECEIPT).read_bytes()
assert local.active_set==initial
for mode in ["signal","health","missing"]:
    run=window.Window(records,local,backup,True)
    if mode=="missing":
        dest.rename(dest.with_name("detached"))
    try:
        failed=run.execute("run")
        assert failed["status"]=="failed" and failed["last_success"]==report["last_success"]
        if mode=="signal":
            assert failed["reason"]=="interrupted"
        if mode=="health":
            assert failed["recovery_needed"] and failed["reason"].startswith("health_")
            local.unhealthy=False
            assert window.Window(records,local,None).execute("recover")["status"]=="recovered"
        if mode=="missing":
            assert not dest.exists()
    finally:
        if mode=="missing":
            dest.with_name("detached").rename(dest)
    assert local.active_set==initial and (dest/name/pair.RECEIPT).read_bytes()==receipt
    job.inspect(name,True)
print(json.dumps(dict(name=name,capture=report["window_seconds"],total=elapsed)))
`

func TestPairedSchedule(t *testing.T) {
	ctx := t.Context()
	fix := pairedWindowSeed(t)
	binary := hermesBuild(t, t.TempDir())
	dest, control := t.TempDir(), t.TempDir()
	for _, dir := range []string{dest, control} {
		if err := os.Chmod(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(fix.root, ".media-core-root"), []byte(strings.Repeat("a", 64)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, "python3", "-I", "-B", "-c", pairedRehearsal, filepath.Join(hermesRoot(t), "scripts"), binary, fix.state, fix.root, dest, control)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("isolated scheduler: %v %s", err, raw)
	}
	var run struct {
		Name           string
		Capture, Total float64
	}
	if err = json.Unmarshal(raw, &run); err != nil || run.Name == "" || run.Capture <= 0 || run.Total <= run.Capture {
		t.Fatal("missing verified result", err)
	}
	t.Logf("window including capture %.3fs, total through verification %.3fs", run.Capture, run.Total)

	archive := filepath.Join(dest, run.Name, "snapshot")
	checksum := pairedWindowTreeDigest(t, filepath.Dir(archive))
	manifest := pairedWindowManifest(t, archive)
	if manifest.Format != backup.PairedFormatName || manifest.Schema != fix.schema || !reflect.DeepEqual(manifest.Library.Rows, fix.rows) {
		t.Fatal("manifest mismatch")
	}
	// A real v2 catalog backup cannot supply the missing book tree.
	v2dir := t.TempDir()
	invoke := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Env = []string{"PATH=/usr/bin:/bin"}
		if err := cmd.Run(); err != nil {
			t.Fatalf("test CLI %s: %v", args[0], err)
		}
	}
	invoke("backup", "create", "--state-dir", fix.state, "--dest", v2dir, "--name", "catalog")
	for _, source := range []string{fix.state, fix.root} {
		if err := os.Rename(source, filepath.Join(t.TempDir(), "offline")); err != nil {
			t.Fatal(err)
		}
	}
	stage := filepath.Join(t.TempDir(), "staged")
	reject := func(snapshot, reason string) {
		t.Helper()
		if _, err := backup.StagePair(ctx, snapshot, stage); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected %s, got %v", reason, err)
		}
		t.Log("rejected", reason)
		if _, err := os.Stat(stage); !os.IsNotExist(err) {
			t.Fatal("published partial state")
		}
	}
	reject(filepath.Join(v2dir, "catalog"), "expected complete media-core-snapshot-v3 manifest")
	corrupt := filepath.Join(t.TempDir(), "corrupted")
	pairedWindowCopyTree(t, archive, corrupt)
	blob := filepath.Join(corrupt, "library", pairedWindowBlobRel(fix.oldText))
	if err := os.WriteFile(blob, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	reject(corrupt, "library inventory mismatch")

	// Wrong current revision with coherent file digests must still disagree
	// with the database. Preserve the actual verified archive throughout.
	wrong := filepath.Join(t.TempDir(), "wrong")
	pairedWindowCopyTree(t, archive, wrong)
	rel := "sources/narou/n1234a/current"
	pointer := []byte(fix.oldRevision + "\n")
	if err := os.WriteFile(filepath.Join(wrong, "library", rel), pointer, 0600); err != nil {
		t.Fatal(err)
	}
	for i, f := range manifest.Library.Files {
		if f.Name == rel {
			manifest.Library.Files[i].Size = int64(len(pointer))
			manifest.Library.Files[i].SHA256 = library.SHA256(pointer)
		}
	}
	updated, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wrong, backup.ManifestFileName), append(updated, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	reject(wrong, "pointer_mismatch")

	invoke("restore", archive, "--stage-pair", stage)
	first := pairedWindowTreeDigest(t, stage)
	if _, err := backup.StagePair(ctx, archive, stage); !errors.Is(err, backup.ErrPairExists) || first != pairedWindowTreeDigest(t, stage) {
		t.Fatal("stage collision", err)
	}
	root := filepath.Join(stage, "library")
	if _, err := library.PinMount(root, "1:1:"+strings.Repeat("a", 64)); !errors.Is(err, library.ErrMountUnavailable) {
		t.Fatal("accepted stale mount policy")
	}
	db, err := store.Open(filepath.Join(stage, "state"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if !reflect.DeepEqual(pairedWindowDBSignatures(t, db.DB()), fix.signatures) {
		t.Fatal("row signature mismatch")
	}
	selected, err := db.ArtworkByID(ctx, fix.coverID)
	if err != nil || selected.LocalRef != fix.coverRef || !selected.SelectedByUser {
		t.Fatal("missing selection")
	}
	cover, err := os.ReadFile(filepath.Join(stage, "state", backup.ArtworkDirName, fix.coverRef))
	if err != nil || !bytes.Equal(cover, fix.coverBytes) {
		t.Fatal("cover mismatch")
	}
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	for revision, want := range map[string]string{fix.oldRevision: fix.oldText, fix.currentRevision: fix.newText} {
		text, _, err := lib.ReadChapter(ctx, "narou", "n1234a", revision, 1)
		if err != nil || library.SHA256(text) != library.SHA256([]byte(want)) {
			t.Fatal("unreadable revision")
		}
	}
	english, _, err := lib.ReadChapter(ctx, "local", "en5678b", fix.englishRevision, 1)
	if err != nil || string(english) != fix.englishText {
		t.Fatal("unreadable second source")
	}
	translated, part, err := lib.ReadTranslationChapter(ctx, fix.editionID, fix.translationID, 1)
	if err != nil || string(translated) != fix.translationFinal || part.SourceSHA256 != library.SHA256([]byte(fix.newText)) {
		t.Fatal("unreadable translation")
	}
	for _, path := range []string{fix.state, fix.root} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("original unexpectedly reappeared")
		}
	}
	if checksum != pairedWindowTreeDigest(t, filepath.Dir(archive)) {
		t.Fatal("verified pair was modified")
	}
}
