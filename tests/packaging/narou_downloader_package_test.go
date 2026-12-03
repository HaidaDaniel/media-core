package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNarouDownloaderPackageScripts(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	packageScript := filepath.Join(root, "scripts", "package-narou-downloader.sh")
	checkScript := filepath.Join(root, "scripts", "check-narou-downloader-package.sh")
	for _, script := range []string{packageScript, checkScript} {
		if _, err := os.Stat(script); err != nil {
			t.Fatalf("missing %s: %v", script, err)
		}
		out, err := exec.Command("bash", "-n", script).CombinedOutput()
		if err != nil {
			t.Fatalf("bash -n %s: %v: %s", script, err, out)
		}
	}
}

func TestNarouDownloaderPackageVerificationRejectsIncomplete(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	checkScript := filepath.Join(root, "scripts", "check-narou-downloader-package.sh")
	dir := t.TempDir()
	out, err := exec.Command("bash", checkScript, dir).CombinedOutput()
	if err == nil {
		t.Fatalf("incomplete package must be rejected; output: %s", out)
	}
	if !strings.Contains(string(out), "missing") {
		t.Fatalf("unexpected rejection output: %s", out)
	}
}

func TestNarouDownloaderPackageManifest(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	packageScript := filepath.Join(root, "scripts", "package-narou-downloader.sh")
	source := "/home/nodecall/projects/personal/narou-text-downloader"
	if _, err := os.Stat(filepath.Join(source, "package.json")); err != nil {
		t.Skip("maintained local narou downloader checkout is not present")
	}
	outDir := filepath.Join(root, "tmp", "apk", "narou-downloader-package-test")
	_ = os.RemoveAll(outDir)
	t.Cleanup(func() { _ = os.RemoveAll(outDir) })
	out, err := exec.Command("bash", packageScript, "--source", source, "--out", outDir).CombinedOutput()
	if err != nil {
		t.Fatalf("package: %v: %s", err, out)
	}
	info, err := os.ReadFile(filepath.Join(outDir, "current", "PACKAGE.info"))
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"package=media-core-narou-downloader-local", "version=", "source_commit=", "entry=dist/index.js"} {
		if !strings.Contains(string(info), token) {
			t.Fatalf("PACKAGE.info missing %q: %s", token, info)
		}
	}
	checkScript := filepath.Join(root, "scripts", "check-narou-downloader-package.sh")
	out, err = exec.Command("bash", checkScript, filepath.Join(outDir, "current")).CombinedOutput()
	if err != nil {
		t.Fatalf("check: %v: %s", err, out)
	}
}
