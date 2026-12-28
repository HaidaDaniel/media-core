//go:build linux

package library

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pinnedStore(t *testing.T) (*Store, *Mount, string) {
	t.Helper()
	_, db, root := newTestStore(t)
	if err := os.WriteFile(filepath.Join(root, ".media-core-root"), []byte(strings.Repeat("a", 64)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	id, err := inspectMount(root)
	if err != nil {
		t.Fatal(err)
	}
	mount, err := PinMount(root, fmt.Sprintf("%d:%d:%s", id.device, id.inode, id.marker))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mount.Close)
	st, err := mount.NewStore(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.BindSource(t.Context(), "narou", "n1", "e1", "ja", "Book"); err != nil {
		t.Fatal(err)
	}
	return st, mount, root
}

func replaceMountRoot(t *testing.T, root string) {
	t.Helper()
	if err := os.Rename(root, root+".away"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
}

func assertEmptyRoot(t *testing.T, root string) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("fallback writes %v %v", entries, err)
	}
}

func TestMountAdmission(t *testing.T) {
	st, m, root := pinnedStore(t)
	expected := fmt.Sprintf("%d:%d:%s", m.identity.device, m.identity.inode, m.identity.marker)
	link := root + ".alias"
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	for path, id := range map[string]string{link: expected, root: "0:1", t.TempDir(): expected} {
		if p, err := PinMount(path, id); !errors.Is(err, ErrMountUnavailable) {
			p.Close()
			t.Fatalf("accepted %s", path)
		}
	}
	m.inspect = func(string) (mountIdentity, error) { id := m.identity; id.mountID++; return id, nil }
	if _, err := st.StoreBlob([]byte("never")); !errors.Is(err, ErrMountUnavailable) {
		t.Fatalf("mount-only drift: %v", err)
	}
	if got := countBlobs(t, root); got != 0 {
		t.Fatalf("wrote %d blobs", got)
	}
}

// Change the visible directory after an identity sample, including while
// an atomic temporary file exists. The next check must stop publication.
// Even an intervening syscall must operate on the original descriptor.
func TestMountInterruptedWriters(t *testing.T) {
	for _, op := range []string{"quarantine", "staging", "upload", "blob", "manifest", "renamed", "publish"} {
		t.Run(op, func(t *testing.T) {
			st, m, root := pinnedStore(t)
			ctx := t.Context()
			req := PublishRequest{Provider: "narou", SourceID: "n1", Title: "Book", Language: "ja", Chapters: []InputChapter{chapter(1, "first")}}
			initial, err := st.PublishRevision(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			v, err := st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: initial.RevisionID})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = st.PutTranslationChapter(ctx, v.ID, 1, []byte("test"), ""); err != nil {
				t.Fatal(err)
			}
			job, err := st.CreateAcquisitionJob(ctx, DownloadJobInput{Provider: "narou", SourceID: "n1", MissingChapters: []int{2}, RequestedBy: "test", Trigger: "event"})
			if err != nil {
				t.Fatal(err)
			}
			staged := filepath.Join(st.layout.inbox, "bad.txt")
			if err = os.WriteFile(staged, []byte("bad"), 0600); err != nil {
				t.Fatal(err)
			}
			manifestStatus := func() string {
				raw, err := os.ReadFile(filepath.Join(root, "translations", "e1", v.ID, "translation.json"))
				if err != nil {
					t.Fatal(err)
				}
				var data TranslationVersion
				if err = json.Unmarshal(raw, &data); err != nil {
					t.Fatal(err)
				}
				return data.Status
			}
			replaced := false
			swap := func() { replaceMountRoot(t, root); replaced = true }
			m.inspect = func(path string) (mountIdentity, error) {
				id, err := inspectMount(path)
				if !replaced {
					switch op {
					case "renamed":
						if manifestStatus() == "approved" {
							swap()
						}
					case "quarantine", "staging":
						// Return the last successful sample. A pure pathname check
						// would still let a following mkdir reach the replacement.
						swap()
						return id, err
					case "upload", "blob", "manifest":
						sub := map[string]string{"upload": "staging", "blob": "blobs", "manifest": "translations"}[op]
						found := false
						err := filepath.WalkDir(filepath.Join(root, sub), func(_ string, d os.DirEntry, err error) error {
							if err == nil && strings.HasPrefix(d.Name(), ".tmp-") {
								found = true
							}
							return err
						})
						if err != nil {
							t.Fatal(err)
						}
						if found {
							swap()
						}
					}
				}
				if replaced {
					return inspectMount(path)
				}
				return id, err
			}
			attempt := func() error {
				var err error
				switch op {
				case "quarantine":
					_, err = st.quarantine("bad.txt", staged, "bad")
				case "staging":
					_, err = st.NewAcquisitionStagingDir("test-")
				case "upload":
					_, err = st.StageJobChapter(ctx, job.ID, 2, []byte("staged"), "")
				case "blob":
					_, err = st.StoreBlob([]byte("new bytes"))
				case "manifest", "renamed":
					_, err = st.FinalizeTranslationVersion(ctx, "e1", v.ID)
				case "publish":
					req.Chapters = []InputChapter{chapter(1, "replacement")}
					req.PostCASGuard = func(*sql.Tx) error {
						if !replaced {
							swap()
						}
						return nil
					}
					_, err = st.PublishRevision(ctx, req)
				}
				return err
			}
			err = attempt()
			if !replaced || !errors.Is(err, ErrMountUnavailable) {
				t.Fatalf("changed=%v err=%v", replaced, err)
			}
			assertEmptyRoot(t, root)
			if got, err := st.Source(ctx, "narou", "n1"); err != nil || got.CurrentRevision != initial.RevisionID {
				t.Fatalf("publication escaped: %v %v", got, err)
			}
			if got, err := st.translationVersionByID(ctx, v.ID); err != nil || got.Status != "draft" {
				t.Fatalf("unexpected finalization: %v %v", got, err)
			}
			if err := os.Remove(root); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(root+".away", root); err != nil {
				t.Fatal(err)
			}
			if status := manifestStatus(); status != "draft" {
				t.Fatalf("manifest after interrupted operation: %s", status)
			}
			if err := attempt(); err != nil {
				t.Fatalf("retry: %v", err)
			}
		})
	}
}

func TestMountReusedIdentity(t *testing.T) {
	_, m, root := pinnedStore(t)
	id := m.identity
	expected := fmt.Sprintf("%d:%d:%s", id.device, id.inode, id.marker)
	marker := filepath.Join(root, ".media-core-root")
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	// Simulate a different root reusing the same device and inode.
	reject := func() {
		t.Helper()
		if got, err := PinMount(root, expected); !errors.Is(err, ErrMountUnavailable) {
			got.Close()
			t.Fatalf("reopened replacement: %v", err)
		}
		if !errors.Is(m.Check(), ErrMountUnavailable) {
			t.Fatal("cached store accepted replacement")
		}
	}
	reject()
	if err := os.WriteFile(marker, []byte(strings.Repeat("b", 64)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	reject()
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "marker")
	if err := os.WriteFile(other, []byte(id.marker+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, marker); err != nil {
		t.Fatal(err)
	}
	reject()
}

func TestMountInterruptedDraftCreation(t *testing.T) {
	for _, origin := range []string{"imported", "machine"} {
		t.Run(origin, func(t *testing.T) {
			st, m, root := pinnedStore(t)
			ctx := t.Context()
			initial, err := st.PublishRevision(ctx, PublishRequest{Provider: "narou", SourceID: "n1", Title: "Book", Language: "ja", Chapters: []InputChapter{chapter(1, "first")}})
			if err != nil {
				t.Fatal(err)
			}
			create := func() (TranslationVersion, error) {
				if origin == "machine" {
					return st.CreateTranslationVersion(ctx, CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: initial.RevisionID})
				}
				return st.ImportExternalTranslation(ctx, ImportExternalTranslationRequest{EditionID: "e1", Provider: "narou", SourceID: "n1", Language: "ru", SourceRevision: initial.RevisionID, Chapters: []InputChapter{chapter(1, "sample")}})
			}
			swapped := false
			m.inspect = func(path string) (mountIdentity, error) {
				if !swapped {
					files, err := filepath.Glob(filepath.Join(root, "translations", "e1", "*", ".tmp-*"))
					if err != nil {
						t.Fatal(err)
					}
					if len(files) > 0 {
						replaceMountRoot(t, root)
						swapped = true
					}
				}
				return inspectMount(path)
			}
			if _, err = create(); !swapped || !errors.Is(err, ErrMountUnavailable) {
				t.Fatalf("swap=%v err=%v", swapped, err)
			}
			assertEmptyRoot(t, root)
			if err = os.Remove(root); err != nil {
				t.Fatal(err)
			}
			if err = os.Rename(root+".away", root); err != nil {
				t.Fatal(err)
			}
			var count int
			if err := st.db.QueryRow("SELECT (SELECT count(*) FROM translation_versions)+(SELECT count(*) FROM translation_chapters)").Scan(&count); err != nil || count != 0 {
				t.Fatalf("rows=%d err=%v", count, err)
			}
			assertEmptyRoot(t, filepath.Join(root, "translations", "e1"))
			v, err := create()
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(root, "translations", "e1", v.ID, "translation.json"))
			var disk TranslationVersion
			if err != nil || json.Unmarshal(raw, &disk) != nil || disk.ID != v.ID || disk.Status != "draft" {
				t.Fatalf("draft missing after retry: %v", err)
			}
			if again, err := create(); err != nil || again.ID != v.ID {
				t.Fatalf("replay %v %v", again, err)
			}
		})
	}
}
