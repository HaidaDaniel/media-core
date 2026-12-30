package app

import (
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestCatalogChangeReplay(t *testing.T) {
	s := newTestService(t)
	req := baseReq(t, "catalog-create", "One", "Two")
	web := domain.Command(t.Context(), domain.Web)
	entry, err := s.CreateLibraryEntry(web, req)
	if err != nil || entry.EditionID != nil || !entry.Created {
		t.Fatal(entry, err)
	}
	w, err := s.db.GetWork(web, entry.WorkID)
	if err != nil || len(w.Titles) != 2 {
		t.Fatal(w, err)
	}
	choose := titleReq("choose", w.ID, w.Revision)
	choose.Preferred = &w.Titles[1].ID
	updated, err := s.CorrectWorkTitles(domain.Command(t.Context(), domain.Web), choose)
	if err != nil {
		t.Fatal(err)
	}
	stale := titleReq("stale", w.ID, w.Revision)
	stale.Retire = []string{w.Titles[0].ID}
	if _, err := s.CorrectWorkTitles(web, stale); err == nil || appError(t, err).Code != ErrConflict {
		t.Fatal(err)
	}
	result, err := s.CreateLibraryEntry(domain.Command(t.Context(), domain.MCPStdio), req)
	if err != nil || result.WorkID != w.ID || result.WorkRevision != entry.WorkRevision {
		t.Fatal(result, err)
	}
	rev := updated.Revision
	for i, archive := range []bool{true, true, false} {
		got, err := s.ArchiveWork(domain.Command(t.Context(), domain.Web), mustBase(t, []string{"archive", "again", "restore"}[i], rev), w.ID, archive)
		if err != nil {
			t.Fatal(err)
		}
		rev = got.Revision
	}
	if rev != 3 {
		t.Fatal("revision", rev)
	}
	var n int
	if err := s.db.DB().QueryRow("SELECT count(*) FROM change_log WHERE work_id=?", w.ID).Scan(&n); err != nil || n != 4 {
		t.Fatal("events after create, prefer, stale, replay, archive twice and unarchive", n, err)
	}
	if err := s.db.DB().QueryRow(`SELECT count(*) FROM catalog_title_changes t JOIN change_log c ON c.seq=t.seq WHERE c.work_id=? AND c.operation='titles_changed' AND ((t.title_id=? AND t.before_state='preferred' AND t.after_state='active') OR (t.title_id=? AND t.before_state='active' AND t.after_state='preferred'))`, w.ID, w.Titles[0].ID, w.Titles[1].ID).Scan(&n); err != nil || n != 2 {
		t.Fatal("preference", n, err)
	}
	if err := s.db.DB().QueryRow(`SELECT count(*) FROM catalog_changes d JOIN change_log c ON c.seq=d.seq WHERE c.work_id=? AND c.channel='web' AND ((c.operation='archived' AND d.before_archived_at IS NULL AND d.after_archived_at IS NOT NULL) OR (c.operation='unarchived' AND d.before_archived_at IS NOT NULL AND d.after_archived_at IS NULL))`, w.ID).Scan(&n); err != nil || n != 2 {
		t.Fatal("archive transitions", n, err)
	}
	t.Log("4 events and revision 3 after stale title retirement, creation replay and archive no-op")
}
