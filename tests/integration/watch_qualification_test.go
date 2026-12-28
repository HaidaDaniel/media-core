package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The browser qualification is a separate, explicit two-repository
// command. Missing inputs must never degrade into a passing fixture test.
func TestWatchQualificationRequiresCandidates(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("the opt-in shell harness requires Bash")
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "usage:"},
		{[]string{t.TempDir(), strings.Repeat("a", 40), strings.Repeat("b", 40), ""}, "absolute Narou package archive required"},
		{[]string{t.TempDir(), strings.Repeat("a", 40), strings.Repeat("b", 40), filepath.Join(t.TempDir(), "missing.tar.gz")}, "absolute Narou package archive required"},
		{[]string{filepath.Join(t.TempDir(), "absent"), strings.Repeat("a", 40), strings.Repeat("b", 40)}, "Release Watcher checkout required"},
		{[]string{t.TempDir(), "main", "master"}, "exact Media Core and Release Watcher SHAs required"},
	} {
		cmd := exec.CommandContext(t.Context(), bash, append([]string{"run-watch-qualification.sh"}, tc.args...)...)
		cmd.Env = append(os.Environ(), "QUALIFY_WATCHER_REPO=/unused")
		raw, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(raw), tc.want) {
			t.Errorf("expected failure containing %q, got %v %s", tc.want, err, raw)
		}
	}
}

// A fake entry checks the transport without a package or a real socket.
// An unrecognised request must not reach the underlying fetch.
func TestWatchPackageTransport(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("browser qualification needs Node")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "narou-text-downloader-fe03821", "dist")
	if err := os.MkdirAll(target, 0700); err != nil {
		t.Fatal(err)
	}
	wrapper, err := os.ReadFile("qualification/loopback-narou.mjs")
	if err != nil {
		t.Fatal(err)
	}
	for file, source := range map[string]string{
		"client.mjs": string(wrapper),
		"test.mjs": `globalThis.fetch=async (url, options)=>{
   if (url!=="http://127.0.0.1:18212/n1234a/3/" || options.redirect!=="error")
     throw Error("unexpected route");
   return 42;
 };
 await import("./client.mjs");`,
		"narou-text-downloader-fe03821/dist/index.js": `const assert=require("node:assert/strict");
 const book="https://ncode.syosetu.com/n1234a/";
 assert.throws(()=>fetch(book+"9/"),/Unexpected fixture/);
 assert.throws(()=>fetch("https://example.invalid/n1234a/3/"),/Unexpected fixture/);
 assert.throws(()=>fetch(book+"3/", {method:"POST"}),/Unexpected fixture/);
 fetch(book+"3/").then(value=>assert.equal(value,42));
 console.log("entry reached");`,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, base := range []string{"http://127.0.0.1:18212", "https://example.invalid", "http://127.0.0.1:18212@localhost"} {
		cmd := exec.CommandContext(t.Context(), node, "test.mjs")
		cmd.Dir = dir
		cmd.Env = []string{"QUALIFY_FAKE_BASE=" + base}
		raw, err := cmd.CombinedOutput()
		if base == "http://127.0.0.1:18212" {
			if err != nil || !strings.Contains(string(raw), "entry reached") {
				t.Fatalf("loopback transport: %v %s", err, raw)
			}
		} else if err == nil || !strings.Contains(string(raw), "Expected the temporary loopback provider") {
			t.Fatalf("unexpected provider accepted: %q %v %s", base, err, raw)
		}
	}
}
