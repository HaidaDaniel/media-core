package store

import (
	"errors"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
)

func TestLinkChangeRebind(t *testing.T) {
	dir := t.TempDir()
	db := openMigrated(t, dir)
	defer func() { db.Close() }()
	now := libraryNow()
	a := mustWork(t, db, now, "a")
	b := mustWork(t, db, now, "b")
	one, _ := mustEdition(t, db, now, a, domain.KindManga)
	two, _ := mustEdition(t, db, now, b, domain.KindBook)
	ctx := domain.Command(t.Context(), domain.Web)
	first, err := db.BindReleaseBinding(ctx, "default", "pub", one.ID, "claimed", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB().Exec("CREATE TRIGGER refuse_link BEFORE INSERT ON link_changes BEGIN SELECT RAISE(IGNORE); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RebindReleaseBinding(ctx, "default", "pub", two.ID, "claimed", now); err == nil {
		t.Fatal("missing binding detail accepted")
	}
	kept, err := db.GetReleaseBinding(ctx, "default", "pub")
	if err != nil || kept == nil || kept.ID != first.ID {
		t.Fatal("lost original binding", err)
	}
	if _, err := db.DB().Exec("DROP TRIGGER refuse_link"); err != nil {
		t.Fatal(err)
	}
	next, err := db.RebindReleaseBinding(ctx, "default", "pub", two.ID, "claimed", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RebindReleaseBinding(ctx, "default", "pub", two.ID, "claimed", now); err != nil {
		t.Fatal(err)
	}
	if err := db.RevokeReleaseBinding(ctx, "default", "pub", "claimed", now); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openMigrated(t, dir)
	for _, e := range []Edition{one, two} {
		var n int
		err := db.DB().QueryRow(`SELECT count(*) FROM change_log c JOIN link_changes l ON l.seq=c.seq WHERE c.operation='release_rebound'
 AND c.before_id=? AND c.after_id=? AND c.edition_id=? AND l.other_edition_id=? AND c.after_revision IS NULL
 AND EXISTS(SELECT 1 FROM change_targets t WHERE t.seq=c.seq AND t.edition_id=? AND t.work_id=?)`, first.ID, next.ID, two.ID, one.ID, e.ID, e.WorkID).Scan(&n)
		if err != nil || n != 1 {
			t.Fatal("rebind lookup", n, err)
		}
	}
	var n int
	if err := db.DB().QueryRow("SELECT count(*) FROM link_changes").Scan(&n); err != nil || n != 3 {
		t.Fatal(n, err)
	}
}

func TestLinkChangeLifecycles(t *testing.T) {
	db := openMigrated(t, t.TempDir())
	defer db.Close()
	ctx := domain.Command(t.Context(), domain.MCPStdio)
	now := libraryNow()
	w := mustWork(t, db, now, "Together")
	a, w := mustEdition(t, db, now, w, domain.KindManga)
	b, _ := mustEdition(t, db, now, w, domain.KindAnime)
	rel := mustAddRelation(t, db, now, editionAdaptation(a.ID, b.ID, domain.ClaimProposed), 0)
	if _, err := db.ConfirmRelation(ctx, now, rel.Relation.ID, 1, relationActor, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddRelation(ctx, now, editionAdaptation(b.ID, a.ID, domain.ClaimConfirmed), 0, relationActor, nil); !errors.Is(err, ErrRelationCycle) {
		t.Fatal("cycle", err)
	}
	if _, err := db.RevokeRelation(ctx, now, rel.Relation.ID, 2, relationActor, nil); err != nil {
		t.Fatal(err)
	}
	o, err := db.RecordOrigin(ctx, now, OriginInput{EditionID: b.ID, Kind: domain.OriginAnimeOriginal, State: domain.ClaimProposed, Provenance: "manual"}, 0, relationActor, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ConfirmOrigin(ctx, now, b.ID, o.Claim.ID, 1, relationActor, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RevokeOrigin(ctx, now, b.ID, o.Claim.ID, 2, relationActor, nil); err != nil {
		t.Fatal(err)
	}
	ref, err := db.AddReference(ctx, now, a.ID, 3, urlRef("https://example.org/entry"), referenceActor, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.RetireReference(ctx, now, a.ID, 4, ref.References[0].ID, nil, referenceActor, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordPublication(ctx, now, a.ID, 5, PublicationInput{Value: domain.PublicationOngoing, Source: strPtr("manual"), Provenance: "manual"}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.DB().QueryRow(`SELECT count(*) FROM change_log c JOIN link_changes l ON l.seq=c.seq WHERE EXISTS
 (SELECT 1 FROM change_targets t WHERE t.seq=c.seq AND t.work_id=?)`, w.ID).Scan(&n); err != nil || n != 8 {
		t.Fatal("double count or phantom cycle", n, err)
	}
	if err := db.DB().QueryRow(`SELECT count(*) FROM change_log c JOIN link_changes l ON l.seq=c.seq
 WHERE c.record_id IN (?,?) AND ((l.before_state='absent' AND l.after_state='proposed') OR
 (l.before_state='proposed' AND l.after_state='confirmed') OR
 (l.before_state='confirmed' AND l.after_state='revoked'))`, o.Claim.ID, rel.Relation.ID).Scan(&n); err != nil || n != 6 {
		t.Fatal("lifecycle", n, err)
	}
	if err := db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='publication_recorded' AND edition_id=? AND record_id=after_id", a.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestLinkChangeUpgrade(t *testing.T) {
	db := openRaw(t, t.TempDir())
	if err := ensureLedger(db); err != nil {
		t.Fatal(err)
	}
	migrations, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migrations[:27] {
		if err := applyMigration(db, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO works(id,revision,created_at,updated_at) VALUES ('w',0,'then','then');
 INSERT INTO change_log(format,recorded_at,channel,actor,origin,request_id,group_id,part,operation,work_id,after_revision,before_known,outcome,undo)
 VALUES(1,'2026-01-01T00:00:00.000Z','unknown','unknown','unknown','01234567890123456789012345','01234567890123456789012346',1,'entry_created','w',0,1,'applied','unavailable');
 INSERT INTO catalog_changes(seq) VALUES(1);
 CREATE TABLE link_changes(blocker INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := RunMigrations(db); err == nil {
		t.Fatal("expected conflict")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM pragma_table_info('change_log') WHERE name IN ('work_id','after_revision') AND "notnull"=1`).Scan(&n); err != nil || n != 2 {
		t.Fatal("partial scope change", n, err)
	}
	if _, err := db.Exec("DROP TABLE link_changes"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := RunMigrations(db); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow("SELECT count(*) FROM change_targets JOIN catalog_changes USING(seq) WHERE work_id='w'").Scan(&n); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
}
