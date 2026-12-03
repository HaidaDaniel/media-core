package library

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeEntry(t *testing.T, root, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, "inbox", name)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for n, text := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func importReq(name string) InboxImportRequest {
	return InboxImportRequest{Name: name, Provider: "narou", SourceID: "n9000ab", Language: "ja", Title: "Manual"}
}

func TestImportInboxPublishesAndReplays(t *testing.T) {
	st, _, root := newTestStore(t)
	if _, err := st.BindSource(context.Background(), "narou", "n9000ab", "e1", "ja", "Manual"); err != nil {
		t.Fatalf("bind: %v", err)
	}
	writeEntry(t, root, "book", map[string]string{"0001.txt": "first\n", "0002.txt": "second\n"})
	first, err := st.ImportInbox(context.Background(), importReq("book"))
	if err != nil || first.Status != "imported" || first.Chapters != 2 || first.RevisionID == "" {
		t.Fatalf("first = %+v, err = %v", first, err)
	}
	if _, err := os.Stat(filepath.Join(root, "inbox", "book")); err != nil {
		t.Fatalf("successful import must leave the inbox entry intact: %v", err)
	}
	second, err := st.ImportInbox(context.Background(), importReq("book"))
	if err != nil {
		t.Fatal(err)
	}
	if second.Status != "imported" && second.Status != "unchanged" {
		t.Fatalf("replay = %+v", second)
	}
	if second.RevisionID != first.RevisionID {
		t.Fatalf("replay changed revision: %s -> %s", first.RevisionID, second.RevisionID)
	}
}

func TestImportInboxDryRun(t *testing.T) {
	st, _, root := newTestStore(t)
	writeEntry(t, root, "draft", map[string]string{"0001.txt": "body"})
	req := importReq("draft")
	req.DryRun = true
	res, err := st.ImportInbox(context.Background(), req)
	if err != nil || res.Status != "validated" || res.Chapters != 1 || res.RevisionID != "" {
		t.Fatalf("dry run = %+v, err = %v", res, err)
	}
}

func TestImportInboxQuarantinesInvalidEntry(t *testing.T) {
	st, _, root := newTestStore(t)
	writeEntry(t, root, "bad", map[string]string{"chapter-one.txt": "body"})
	res, err := st.ImportInbox(context.Background(), importReq("bad"))
	if err == nil {
		t.Fatal("invalid entry must fail")
	}
	if res.Status != "quarantined" || res.Quarantine == "" || !strings.Contains(res.Reason, "canonical") {
		t.Fatalf("quarantine result = %+v", res)
	}
	reason, err := os.ReadFile(filepath.Join(res.Quarantine, "reason.txt"))
	if err != nil || !strings.Contains(string(reason), "expected canonical NNNN.txt") {
		t.Fatalf("reason = %q, err = %v", reason, err)
	}
	if _, err := os.Stat(filepath.Join(root, "inbox", "bad")); !os.IsNotExist(err) {
		t.Fatalf("invalid entry must be moved out of inbox: %v", err)
	}
}

func TestInboxEntryRejectsTraversalAndSymlinks(t *testing.T) {
	st, _, root := newTestStore(t)
	for _, name := range []string{"", ".", "..", "../escape", "a/b", `a\b`} {
		if _, err := st.inboxEntry(name); err == nil {
			t.Fatalf("name %q must be rejected", name)
		}
	}
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(outside, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "inbox", "linked")
	if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	if _, err := st.inboxEntry("linked"); err == nil {
		t.Fatal("symlinked inbox entry must be rejected")
	}
	if err := os.Symlink(filepath.Join(root, "inbox"), filepath.Join(root, "inbox-link")); err != nil {
		t.Fatal(err)
	}
}

func TestCanonicalFileName(t *testing.T) {
	for name, want := range map[string]int{"0001.txt": 1, "0123.txt": 123} {
		got, ok := parseCanonicalFileName(name)
		if !ok || got != want {
			t.Fatalf("%s = %d,%v", name, got, ok)
		}
	}
	for _, name := range []string{"1.txt", "0000.txt", "0001_Title.txt", "12345.txt", "0001.TXT"} {
		if _, ok := parseCanonicalFileName(name); ok {
			t.Fatalf("%s must be rejected", name)
		}
	}
}
