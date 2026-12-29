package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type inventoryEnv struct {
	t        *testing.T
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan error
	stateDir string
	root     string
	db       *store.Database
	svc      *app.Service
	session  *mcpsdk.ClientSession
	closed   bool
}

func openInventoryEnv(t *testing.T, stateDir, root string, withRoot bool, runtimeCfg RuntimeConfig, migrate bool) *inventoryEnv {
	t.Helper()
	if stateDir == "" {
		base := t.TempDir()
		stateDir = filepath.Join(base, "state")
		root = filepath.Join(base, "library")
		if err := os.MkdirAll(stateDir, 0o700); err != nil {
			t.Fatalf("mkdir state: %v", err)
		}
	}
	if migrate {
		maint, err := store.OpenForMaintenance(stateDir)
		if err != nil {
			t.Fatalf("open maintenance: %v", err)
		}
		if _, err := store.RunMigrations(maint.DB()); err != nil {
			maint.Close()
			t.Fatalf("migrations: %v", err)
		}
		if err := maint.Close(); err != nil {
			t.Fatalf("close maintenance: %v", err)
		}
	}
	db, err := store.Open(stateDir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	options := []app.Option{}
	if withRoot {
		options = append(options, app.WithLibraryRoot(root))
	}
	svc := app.NewService(db, options...)
	srv := NewWithRuntime(svc, slog.New(slog.NewTextHandler(io.Discard, nil)), runtimeCfg)
	srvT, cliT := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, srvT) }()
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "inventory-test", Version: "0"}, nil)
	session, err := client.Connect(ctx, cliT, nil)
	if err != nil {
		cancel()
		<-done
		db.Close()
		t.Fatalf("connect: %v", err)
	}
	env := &inventoryEnv{
		t: t, ctx: ctx, cancel: cancel, done: done,
		stateDir: stateDir, root: root, db: db, svc: svc, session: session,
	}
	t.Cleanup(env.close)
	return env
}

func (e *inventoryEnv) close() {
	if e.closed {
		return
	}
	e.closed = true
	e.cancel()
	<-e.done
	if err := e.db.Close(); err != nil {
		e.t.Errorf("close database: %v", err)
	}
}

func (e *inventoryEnv) fixture() *libraryFixture {
	return &libraryFixture{ctx: e.ctx, service: e.svc, db: e.db, session: e.session}
}

func (e *inventoryEnv) call(name string, args map[string]any) *mcpsdk.CallToolResult {
	e.t.Helper()
	return callTool(e.t, e.fixture(), name, args)
}

func inventoryChapters(chapters map[int]string) []app.PublishChapter {
	numbers := make([]int, 0, len(chapters))
	for number := range chapters {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	out := make([]app.PublishChapter, 0, len(numbers))
	for _, number := range numbers {
		text := chapters[number]
		out = append(out, app.PublishChapter{
			Number: number, Filename: library.CanonicalFileName(number),
			SourceSHA256: library.SHA256([]byte(text)), Text: text,
		})
	}
	return out
}

func inventoryBindAndPublish(t *testing.T, env *inventoryEnv, editionID, sourceID, language, title string, chapters map[int]string) library.PublishResult {
	t.Helper()
	if _, err := env.svc.BindLibrarySource(env.ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: sourceID, EditionID: editionID, Language: language, Title: title,
	}); err != nil {
		t.Fatalf("bind source %s: %v", sourceID, err)
	}
	res, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: sourceID, Language: language, Title: title,
		Chapters: inventoryChapters(chapters),
	})
	if err != nil {
		t.Fatalf("publish %s: %v", sourceID, err)
	}
	return res
}

func inventoryTranslation(t *testing.T, env *inventoryEnv, editionID, sourceID, language, revision, runID string, sourceChapters map[int]string, translated map[int]string, approve bool) library.TranslationVersion {
	t.Helper()
	version, err := env.svc.CreateLibraryTranslation(env.ctx, app.CreateTranslationRequest{
		EditionID: editionID, Language: language, SourceRevision: revision, TranslatorRunID: runID,
	})
	if err != nil {
		t.Fatalf("create translation %s/%s: %v", editionID, language, err)
	}
	for number, text := range translated {
		sourceText, ok := sourceChapters[number]
		if !ok {
			t.Fatalf("translated chapter %d has no source chapter", number)
		}
		if _, err := env.svc.PutLibraryTranslationChapter(env.ctx, editionID, version.ID, app.PutTranslationChapterRequest{
			Number: number, SourceSHA256: library.SHA256([]byte(sourceText)), Text: text,
		}); err != nil {
			t.Fatalf("put translation %s chapter %d: %v", language, number, err)
		}
	}
	if approve {
		version, err = env.svc.FinalizeLibraryTranslation(env.ctx, editionID, version.ID)
		if err != nil {
			t.Fatalf("finalize translation %s: %v", language, err)
		}
	}
	return version
}

func inventoryJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}

func inventoryDecode(t *testing.T, res *mcpsdk.CallToolResult, dst any) {
	t.Helper()
	if res.IsError {
		t.Fatalf("tool failed: %s", resultText(t, res))
	}
	if err := json.Unmarshal([]byte(resultText(t, res)), dst); err != nil {
		t.Fatalf("decode tool result: %v (%s)", err, resultText(t, res))
	}
}

func TestMCPLibraryInventoryToolsList(t *testing.T) {
	env := openInventoryEnv(t, "", "", false, RuntimeConfig{WatcherConfigured: true}, true)
	result, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	want := map[string]bool{
		ToolGetLibraryStatus:              false,
		ToolGetLibraryWork:                false,
		ToolGetLibraryEdition:             false,
		ToolGetLibrarySource:              false,
		ToolListLibraryTranslations:       false,
		ToolGetLibraryTranslationProgress: false,
		ToolGetLibraryJob:                 false,
	}
	for _, tool := range result.Tools {
		if _, ok := want[tool.Name]; !ok {
			continue
		}
		want[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("%s must be annotated read-only: %+v", tool.Name, tool.Annotations)
		}
		if strings.TrimSpace(tool.Description) == "" {
			t.Fatalf("%s has no description", tool.Name)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("tools/list is missing %s", name)
		}
	}
}

func TestMCPLibraryStatusAndMissingRoot(t *testing.T) {
	t.Run("unconfigured library reports local flags and keeps catalog search available", func(t *testing.T) {
		env := openInventoryEnv(t, "", "", false, RuntimeConfig{
			WatcherConfigured: true, WatcherSyncConfigured: true, NarouDownloaderConfigured: true,
		}, true)
		workID := seedWork(t, env.db, store.TitleInput{Text: "Catalog Only Work", Kind: domain.TitleOriginal, Provenance: "manual"})
		editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)

		var status libraryStatus
		inventoryDecode(t, env.call(ToolGetLibraryStatus, map[string]any{}), &status)
		if status.Configured || status.LibraryRootConfigured || !status.WatcherConfigured ||
			!status.WatcherSyncConfigured || !status.NarouDownloaderConfigured {
			t.Fatalf("status = %+v", status)
		}
		var list app.ListPayload
		inventoryDecode(t, env.call(ToolSearchLibrary, map[string]any{"query": "catalog only"}), &list)
		if list.Total != 1 || len(list.Items) != 1 {
			t.Fatalf("catalog search without library root = %+v", list)
		}
		for _, tc := range []struct {
			name string
			args map[string]any
		}{
			{ToolGetLibraryWork, map[string]any{"work_id": workID}},
			{ToolGetLibraryEdition, map[string]any{"edition_id": editionID}},
			{ToolGetLibrarySource, map[string]any{"provider": "narou", "source_id": "nmissing"}},
			{ToolListLibraryTranslations, map[string]any{"edition_id": editionID}},
			{ToolGetLibraryTranslationProgress, map[string]any{"edition_id": editionID}},
			{ToolGetLibraryJob, map[string]any{"job_id": "job-missing"}},
		} {
			if code := failureCode(t, env.call(tc.name, tc.args)); code != "config_error" {
				t.Fatalf("%s without library root = %q, want config_error", tc.name, code)
			}
		}
	})

	t.Run("configured library reports all local flags", func(t *testing.T) {
		env := openInventoryEnv(t, "", "", true, RuntimeConfig{
			WatcherConfigured: true, WatcherSyncConfigured: true, NarouDownloaderConfigured: true,
		}, true)
		var status libraryStatus
		inventoryDecode(t, env.call(ToolGetLibraryStatus, map[string]any{}), &status)
		if !status.Configured || !status.LibraryRootConfigured || !status.WatcherConfigured ||
			!status.WatcherSyncConfigured || !status.NarouDownloaderConfigured {
			t.Fatalf("status = %+v", status)
		}
	})
}

func TestMCPLibraryInventoryReopenedWithTwoLanguages(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Inventory Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionA := seedEdition(t, env.db, workID, domain.KindWebNovel)
	editionB := seedEdition(t, env.db, workID, domain.KindBook)
	editionC := seedEdition(t, env.db, workID, domain.KindManga)

	sourceA := map[int]string{
		1: "SOURCE_BODY_SENTINEL ja 1\n",
		2: "SOURCE_BODY_SENTINEL ja 2\n",
		3: "SOURCE_BODY_SENTINEL ja 3\n",
	}
	pubA := inventoryBindAndPublish(t, env, editionA, "ninvja", "ja", "作品A", sourceA)
	ruDraft := inventoryTranslation(t, env, editionA, "ninvja", "ru", pubA.RevisionID, "run-ru", sourceA,
		map[int]string{1: "DRAFT_BODY_SENTINEL ru 1\n"}, false)
	enApproved := inventoryTranslation(t, env, editionA, "ninvja", "en", pubA.RevisionID, "run-en", sourceA,
		map[int]string{
			1: "APPROVED_BODY_SENTINEL en 1\n",
			2: "APPROVED_BODY_SENTINEL en 2\n",
			3: "APPROVED_BODY_SENTINEL en 3\n",
		}, true)

	sourceB := map[int]string{1: "SOURCE_BODY_SENTINEL ru 1\n"}
	pubB := inventoryBindAndPublish(t, env, editionB, "ninvru", "ru", "Русская книга", sourceB)
	frDraft := inventoryTranslation(t, env, editionB, "ninvru", "fr", pubB.RevisionID, "run-fr", sourceB,
		map[int]string{1: "UNRELATED_DRAFT_BODY_SENTINEL fr 1\n"}, false)

	editionView, err := env.svc.GetEdition(env.ctx, editionA)
	if err != nil {
		t.Fatalf("get edition for progress: %v", err)
	}
	total := "3"
	if _, err := env.svc.RecordProgress(env.ctx, app.RecordProgressRequest{
		MutationBase: app.MutationBase{
			RequestID: "inventory-progress", Actor: app.Actor{Principal: "test", Origin: domain.OriginUser},
			ExpectedRevision: &editionView.Revision,
		},
		EditionID: editionA, Unit: domain.UnitChapter, Position: "2", Total: &total,
		ObservedAt: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}

	stateDir, root := env.stateDir, env.root
	env.close()
	env = openInventoryEnv(t, stateDir, root, true, RuntimeConfig{}, false)

	var status libraryStatus
	inventoryDecode(t, env.call(ToolGetLibraryStatus, map[string]any{}), &status)
	if !status.Configured || !status.LibraryRootConfigured {
		t.Fatalf("reopened status = %+v", status)
	}

	var work libraryWorkContentView
	workRes := env.call(ToolGetLibraryWork, map[string]any{"work_id": workID})
	inventoryDecode(t, workRes, &work)
	if work.Work.ID != workID || len(work.Editions) != 3 {
		t.Fatalf("work summary = ID %q editions %d", work.Work.ID, len(work.Editions))
	}
	byEdition := map[string]libraryEditionContentView{}
	for _, edition := range work.Editions {
		byEdition[edition.Edition.ID] = edition
	}
	edA := byEdition[editionA]
	if len(edA.Sources) != 1 || edA.Sources[0].Source.Identity.Provider != "narou" ||
		edA.Sources[0].Source.Identity.ID != "ninvja" || edA.Sources[0].Source.Language != "ja" ||
		edA.Sources[0].CurrentInventory == nil || edA.Sources[0].CurrentInventory.ChapterCount != 3 ||
		len(edA.Sources[0].CurrentInventory.Chapters) != 3 {
		t.Fatalf("edition A sources = %+v", edA.Sources)
	}
	if len(edA.Sources[0].Revisions) != 1 || edA.Sources[0].Revisions[0].RevisionID != pubA.RevisionID ||
		edA.Sources[0].Revisions[0].ChapterCount != 3 {
		t.Fatalf("edition A revisions = %+v", edA.Sources[0].Revisions)
	}
	if len(edA.Translations) != 2 {
		t.Fatalf("edition A translations = %+v", edA.Translations)
	}
	versions := map[string]library.TranslationVersion{}
	for _, v := range edA.Translations {
		if v.EditionID != editionA || v.SourceRevision != pubA.RevisionID {
			t.Fatalf("edition A translation leaked foreign scope: %+v", v)
		}
		versions[v.Language] = v
	}
	if versions["ru"].ID != ruDraft.ID || versions["ru"].Status != "draft" || versions["ru"].Origin != "machine" {
		t.Fatalf("ru version = %+v", versions["ru"])
	}
	if versions["en"].ID != enApproved.ID || versions["en"].Status != "approved" || versions["en"].FinalizedAt == "" {
		t.Fatalf("en version = %+v", versions["en"])
	}
	if edA.TranslationProgress.Total != 6 || edA.TranslationProgress.Translated != 4 ||
		edA.TranslationProgress.Missing != 2 || edA.TranslationProgress.Stale != 0 ||
		edA.TranslationProgress.Approved != 3 {
		t.Fatalf("edition A translation progress = %+v", edA.TranslationProgress)
	}
	if edA.Edition.Progress.Chapter == nil || edA.Edition.Progress.Chapter.Position != "2" {
		t.Fatalf("edition A personal progress = %+v", edA.Edition.Progress)
	}

	edB := byEdition[editionB]
	if len(edB.Sources) != 1 || edB.Sources[0].Source.Language != "ru" ||
		len(edB.Translations) != 1 || edB.Translations[0].ID != frDraft.ID ||
		edB.Translations[0].Status != "draft" {
		t.Fatalf("edition B summary = %+v", edB)
	}
	if edB.TranslationProgress.Total != 1 || edB.TranslationProgress.Translated != 1 ||
		edB.TranslationProgress.Missing != 0 || edB.TranslationProgress.Approved != 0 {
		t.Fatalf("edition B progress = %+v", edB.TranslationProgress)
	}
	edC := byEdition[editionC]
	if edC.Sources == nil || len(edC.Sources) != 0 || edC.Translations == nil || len(edC.Translations) != 0 {
		t.Fatalf("empty edition C must return empty collections, got %+v", edC)
	}
	if edC.TranslationProgress != (library.TranslationProgress{}) {
		t.Fatalf("empty edition C progress = %+v", edC.TranslationProgress)
	}

	var standaloneEdition libraryEditionContentView
	inventoryDecode(t, env.call(ToolGetLibraryEdition, map[string]any{"edition_id": editionA}), &standaloneEdition)
	sameJSON(t, inventoryJSON(t, standaloneEdition), inventoryJSON(t, edA))
	directEdition, err := env.svc.LibraryEdition(env.ctx, editionA)
	if err != nil {
		t.Fatalf("direct LibraryEdition: %v", err)
	}
	sameJSON(t, inventoryJSON(t, standaloneEdition.Edition), inventoryJSON(t, directEdition.Edition))

	var sourceView librarySourceContentView
	sourceRes := env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "ninvja", "edition_id": editionA,
	})
	inventoryDecode(t, sourceRes, &sourceView)
	if sourceView.Source.EditionID != editionA || sourceView.Source.Language != "ja" ||
		sourceView.CurrentInventory == nil || sourceView.CurrentInventory.ChapterCount != 3 {
		t.Fatalf("source A = %+v", sourceView)
	}
	if code := failureCode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "ninvja", "edition_id": editionB,
	})); code != "not_found" {
		t.Fatalf("foreign edition source rejection = %q, want not_found", code)
	}
	if code := failureCode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "ninvru", "edition_id": editionA,
	})); code != "not_found" {
		t.Fatalf("foreign edition source rejection B = %q, want not_found", code)
	}
	var sourceBView librarySourceContentView
	inventoryDecode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "ninvru", "edition_id": editionB,
	}), &sourceBView)
	if sourceBView.Source.Language != "ru" || sourceBView.Source.EditionID != editionB {
		t.Fatalf("source B = %+v", sourceBView)
	}

	var listed libraryTranslationsContentView
	listRes := env.call(ToolListLibraryTranslations, map[string]any{"edition_id": editionA})
	inventoryDecode(t, listRes, &listed)
	if len(listed.Versions) != 2 {
		t.Fatalf("listed translations = %+v", listed)
	}
	var filtered libraryTranslationsContentView
	filterRes := env.call(ToolListLibraryTranslations, map[string]any{"edition_id": editionA, "version_id": ruDraft.ID})
	inventoryDecode(t, filterRes, &filtered)
	if len(filtered.Versions) != 1 || filtered.Versions[0].ID != ruDraft.ID {
		t.Fatalf("filtered translations = %+v", filtered)
	}
	if code := failureCode(t, env.call(ToolListLibraryTranslations, map[string]any{
		"edition_id": editionA, "version_id": frDraft.ID,
	})); code != "not_found" {
		t.Fatalf("foreign translation version rejection = %q, want not_found", code)
	}
	var listedB libraryTranslationsContentView
	inventoryDecode(t, env.call(ToolListLibraryTranslations, map[string]any{"edition_id": editionB}), &listedB)
	if len(listedB.Versions) != 1 || listedB.Versions[0].ID != frDraft.ID {
		t.Fatalf("edition B translations = %+v", listedB)
	}

	var progressA, progressB library.TranslationProgress
	inventoryDecode(t, env.call(ToolGetLibraryTranslationProgress, map[string]any{"edition_id": editionA}), &progressA)
	inventoryDecode(t, env.call(ToolGetLibraryTranslationProgress, map[string]any{"edition_id": editionB}), &progressB)
	if progressA.Total != 6 || progressA.Translated != 4 || progressA.Missing != 2 || progressA.Approved != 3 {
		t.Fatalf("progress A = %+v", progressA)
	}
	if progressB.Total != 1 || progressB.Translated != 1 || progressB.Missing != 0 || progressB.Approved != 0 {
		t.Fatalf("progress B = %+v", progressB)
	}

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{ToolGetLibraryWork, map[string]any{"work_id": "missing-work"}},
		{ToolGetLibraryEdition, map[string]any{"edition_id": "missing-edition"}},
		{ToolGetLibrarySource, map[string]any{"provider": "narou", "source_id": "missing-source"}},
		{ToolGetLibraryJob, map[string]any{"job_id": "missing-job"}},
	} {
		if code := failureCode(t, env.call(tc.name, tc.args)); code != "not_found" {
			t.Fatalf("%s unknown id = %q, want not_found", tc.name, code)
		}
	}

	texts := []string{
		resultText(t, workRes), resultText(t, sourceRes), resultText(t, listRes),
		resultText(t, filterRes), resultText(t, env.call(ToolGetLibraryEdition, map[string]any{"edition_id": editionB})),
	}
	for _, text := range texts {
		for _, forbidden := range []string{
			root, stateDir, "SOURCE_BODY_SENTINEL", "DRAFT_BODY_SENTINEL",
			"APPROVED_BODY_SENTINEL", "UNRELATED_DRAFT_BODY_SENTINEL",
		} {
			if forbidden != "" && strings.Contains(text, forbidden) {
				t.Fatalf("inventory response leaked forbidden value %q: %s", forbidden, text)
			}
		}
	}
}

func TestMCPLibraryInventoryPagesLargeChapterLists(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Paged Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	editionB := seedEdition(t, env.db, workID, domain.KindBook)
	chapters := map[int]string{}
	for i := 1; i <= inventoryChapterPageSize+5; i++ {
		chapters[i] = fmt.Sprintf("SOURCE_BODY_SENTINEL chapter %d\n", i)
	}
	pub := inventoryBindAndPublish(t, env, editionID, "npage", "ja", "作品", chapters)
	otherPub := inventoryBindAndPublish(t, env, editionB, "nother", "ru", "Другая", map[int]string{1: "other\n"})

	var first librarySourceContentView
	firstRes := env.call(ToolGetLibrarySource, map[string]any{"provider": "narou", "source_id": "npage"})
	inventoryDecode(t, firstRes, &first)
	if first.CurrentInventory == nil || first.CurrentInventory.ChapterCount != len(chapters) ||
		len(first.CurrentInventory.Chapters) != inventoryChapterPageSize ||
		first.CurrentInventory.Chapters[0].Number != 1 ||
		first.CurrentInventory.Chapters[len(first.CurrentInventory.Chapters)-1].Number != inventoryChapterPageSize {
		t.Fatalf("first page = %+v", first.CurrentInventory)
	}
	if first.CurrentInventory.NextCursor == "" {
		t.Fatal("first page must include explicit next_cursor")
	}
	if strings.Contains(resultText(t, firstRes), "SOURCE_BODY_SENTINEL") {
		t.Fatal("chapter metadata page leaked chapter text")
	}

	var second librarySourceContentView
	inventoryDecode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "npage", "cursor": first.CurrentInventory.NextCursor,
	}), &second)
	if second.CurrentInventory == nil || second.CurrentInventory.ChapterCount != len(chapters) ||
		len(second.CurrentInventory.Chapters) != 5 ||
		second.CurrentInventory.Chapters[0].Number != inventoryChapterPageSize+1 ||
		second.CurrentInventory.Chapters[4].Number != len(chapters) ||
		second.CurrentInventory.NextCursor != "" {
		t.Fatalf("second page = %+v", second.CurrentInventory)
	}

	// Embedded edition and work source pages carry the same continuation.
	var edition libraryEditionContentView
	inventoryDecode(t, env.call(ToolGetLibraryEdition, map[string]any{"edition_id": editionID}), &edition)
	if len(edition.Sources) != 1 || edition.Sources[0].CurrentInventory == nil ||
		len(edition.Sources[0].CurrentInventory.Chapters) != inventoryChapterPageSize ||
		edition.Sources[0].CurrentInventory.NextCursor == "" {
		t.Fatalf("edition source page = %+v", edition.Sources)
	}
	if edition.Sources[0].CurrentInventory.NextCursor != first.CurrentInventory.NextCursor {
		t.Fatalf("edition continuation differs from standalone source continuation")
	}
	var fromEdition librarySourceContentView
	inventoryDecode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "npage", "cursor": edition.Sources[0].CurrentInventory.NextCursor,
	}), &fromEdition)
	if len(fromEdition.CurrentInventory.Chapters) != 5 {
		t.Fatalf("continuation from edition paged %d chapters, want 5", len(fromEdition.CurrentInventory.Chapters))
	}

	var work libraryWorkContentView
	inventoryDecode(t, env.call(ToolGetLibraryWork, map[string]any{"work_id": workID}), &work)
	if len(work.Editions) != 2 {
		t.Fatalf("work summary = %+v", work)
	}
	foundPagedWorkSource := false
	for _, edition := range work.Editions {
		if edition.Edition.ID != editionID {
			continue
		}
		if len(edition.Sources) != 1 || edition.Sources[0].CurrentInventory == nil ||
			len(edition.Sources[0].CurrentInventory.Chapters) != inventoryChapterPageSize ||
			edition.Sources[0].CurrentInventory.NextCursor == "" {
			t.Fatalf("work source page = %+v", edition.Sources)
		}
		foundPagedWorkSource = true
	}
	if !foundPagedWorkSource {
		t.Fatalf("work summary missing paged edition %s", editionID)
	}

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"malformed cursor", map[string]any{"provider": "narou", "source_id": "npage", "cursor": "not-a-cursor"}},
		{"cursor for another source", map[string]any{"provider": "narou", "source_id": "nother", "cursor": first.CurrentInventory.NextCursor}},
		{"cursor for another edition", map[string]any{"provider": "narou", "source_id": "npage", "edition_id": editionB, "cursor": first.CurrentInventory.NextCursor}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := failureCode(t, env.call(ToolGetLibrarySource, tc.args))
			want := "invalid_argument"
			if tc.name == "cursor for another edition" {
				want = "not_found"
			}
			if code != want {
				t.Fatalf("failure code = %q, want %q", code, want)
			}
		})
	}

	// A later source revision makes the old continuation stale.
	updated := map[int]string{}
	for number, text := range chapters {
		updated[number] = text
	}
	updated[len(chapters)+1] = "SOURCE_BODY_SENTINEL chapter 56\n"
	if _, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: "npage", Language: "ja", Title: "作品",
		Chapters: inventoryChapters(updated),
	}); err != nil {
		t.Fatalf("republish: %v", err)
	}
	if code := failureCode(t, env.call(ToolGetLibrarySource, map[string]any{
		"provider": "narou", "source_id": "npage", "cursor": first.CurrentInventory.NextCursor,
	})); code != "invalid_argument" {
		t.Fatalf("stale cursor = %q, want invalid_argument", code)
	}
	var fresh librarySourceContentView
	inventoryDecode(t, env.call(ToolGetLibrarySource, map[string]any{"provider": "narou", "source_id": "npage"}), &fresh)
	if fresh.Source.CurrentRevision == pub.RevisionID || fresh.Source.CurrentRevision == otherPub.RevisionID ||
		fresh.CurrentInventory.ChapterCount != len(chapters)+1 {
		t.Fatalf("fresh source after republish = %+v", fresh)
	}
}

func TestMCPLibraryInventoryJobReadIsSideEffectFree(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Job Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	inventoryBindAndPublish(t, env, editionID, "njob", "ja", "作品", map[int]string{1: "chapter one\n"})
	job, err := env.svc.CreateLibraryDownloadJob(env.ctx, app.CreateDownloadJobRequest{
		Provider: "narou", SourceID: "njob", MissingChapters: []int{2}, Trigger: "manual", MaxAttempts: 4,
	}, "tester")
	if err != nil {
		t.Fatalf("create job: %v", err)
	}
	before := struct {
		jobs, runs      int
		status, updated string
		attempts, max   int
	}{}
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM download_jobs`).Scan(&before.jobs); err != nil {
		t.Fatal(err)
	}
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM acquisition_runs`).Scan(&before.runs); err != nil {
		t.Fatal(err)
	}
	if err := env.db.DB().QueryRow(`SELECT status,updated_at,attempts,max_attempts FROM download_jobs WHERE id=?`, job.ID).
		Scan(&before.status, &before.updated, &before.attempts, &before.max); err != nil {
		t.Fatal(err)
	}

	var first library.DownloadJob
	firstRes := env.call(ToolGetLibraryJob, map[string]any{"job_id": job.ID})
	inventoryDecode(t, firstRes, &first)
	if first.ID != job.ID || first.Status != "queued" || len(first.MissingChapters) != 1 ||
		first.MissingChapters[0] != 2 || first.Trigger != "manual" || first.Attempts != 0 {
		t.Fatalf("first job read = %+v", first)
	}
	var second library.DownloadJob
	secondRes := env.call(ToolGetLibraryJob, map[string]any{"job_id": job.ID})
	inventoryDecode(t, secondRes, &second)
	sameJSON(t, resultText(t, firstRes), resultText(t, secondRes))

	after := before
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM download_jobs`).Scan(&after.jobs); err != nil {
		t.Fatal(err)
	}
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM acquisition_runs`).Scan(&after.runs); err != nil {
		t.Fatal(err)
	}
	if err := env.db.DB().QueryRow(`SELECT status,updated_at,attempts,max_attempts FROM download_jobs WHERE id=?`, job.ID).
		Scan(&after.status, &after.updated, &after.attempts, &after.max); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("job read mutated state: before=%+v after=%+v", before, after)
	}

	if code := failureCode(t, env.call(ToolGetLibraryJob, map[string]any{"job_id": "missing-job"})); code != "not_found" {
		t.Fatalf("missing job read = %q, want not_found", code)
	}

	if _, err := env.svc.SubmitLibraryDownloadResult(env.ctx, job.ID, app.SubmitDownloadResultRequest{
		Status: "completed",
		Chapters: []app.DownloadChapterInput{{
			Number: 2, Filename: library.CanonicalFileName(2), Text: "DOWNLOAD_RESULT_SENTINEL text\n",
		}},
	}); err != nil {
		t.Fatalf("submit result: %v", err)
	}
	var completed library.DownloadJob
	completedRes := env.call(ToolGetLibraryJob, map[string]any{"job_id": job.ID})
	inventoryDecode(t, completedRes, &completed)
	if completed.Status != "completed" || completed.Result == nil ||
		len(completed.Result.Chapters) != 1 || completed.Result.Chapters[0].Number != 2 {
		t.Fatalf("completed job read = %+v", completed)
	}
	if strings.Contains(resultText(t, completedRes), "DOWNLOAD_RESULT_SENTINEL") {
		t.Fatal("job read leaked chapter text")
	}
}

func TestMCPLibraryInventoryUnavailableStorage(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Offline Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	inventoryBindAndPublish(t, env, editionID, "noffline", "ja", "作品", map[int]string{1: "source\n"})
	job, err := env.svc.CreateLibraryDownloadJob(env.ctx, app.CreateDownloadJobRequest{
		Provider: "narou", SourceID: "noffline", MissingChapters: []int{2}, Trigger: "manual",
	}, "tester")
	if err != nil {
		t.Fatalf("create job: %v", err)
	}

	away := env.root + ".away"
	if err := os.Rename(env.root, away); err != nil {
		t.Fatalf("move library root away: %v", err)
	}
	if err := os.Symlink(away, env.root); err != nil {
		t.Fatalf("make root unreadable through symlink: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Remove(env.root)
		_ = os.Rename(away, env.root)
	})

	var status libraryStatus
	inventoryDecode(t, env.call(ToolGetLibraryStatus, map[string]any{}), &status)
	if !status.Configured || !status.LibraryRootConfigured {
		t.Fatalf("status must report local configuration even while storage is unavailable: %+v", status)
	}
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{ToolGetLibraryWork, map[string]any{"work_id": workID}},
		{ToolGetLibraryEdition, map[string]any{"edition_id": editionID}},
		{ToolGetLibrarySource, map[string]any{"provider": "narou", "source_id": "noffline"}},
		{ToolListLibraryTranslations, map[string]any{"edition_id": editionID}},
		{ToolGetLibraryTranslationProgress, map[string]any{"edition_id": editionID}},
		{ToolGetLibraryJob, map[string]any{"job_id": job.ID}},
	} {
		res := env.call(tc.name, tc.args)
		if code := failureCode(t, res); code != "storage_error" {
			t.Fatalf("%s with unavailable storage = %q, want storage_error", tc.name, code)
		}
		if strings.Contains(resultText(t, res), env.root) {
			t.Fatalf("%s leaked machine path: %s", tc.name, resultText(t, res))
		}
	}
	if info, err := os.Lstat(env.root); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("unavailable storage was replaced instead of reported: info=%v err=%v", info, err)
	}

	if err := os.Remove(env.root); err != nil {
		t.Fatalf("remove symlink: %v", err)
	}
	if err := os.Rename(away, env.root); err != nil {
		t.Fatalf("restore library root: %v", err)
	}
	var recovered libraryEditionContentView
	inventoryDecode(t, env.call(ToolGetLibraryEdition, map[string]any{"edition_id": editionID}), &recovered)
	if recovered.Edition.ID != editionID || len(recovered.Sources) != 1 {
		t.Fatalf("recovered edition = %+v", recovered)
	}
}
