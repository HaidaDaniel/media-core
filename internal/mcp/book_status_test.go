package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func bookStatusJSONMap(t *testing.T, raw string) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		t.Fatalf("unmarshal result: %v (%s)", err, raw)
	}
	return value
}

func hasBookStatusContinuation(continuations []bookStatusContinuation, tool string, args map[string]string) bool {
	for _, continuation := range continuations {
		if continuation.Tool != tool {
			continue
		}
		matches := true
		for key, value := range args {
			if continuation.Arguments[key] != value {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}
	return false
}

func TestMCPBookStatusAcceptanceAndContinuations(t *testing.T) {
	f := newFakeWatchServer(t)
	env := openWatchTestEnv(t, f.client)
	linked := seedLinkedWatch(t, env, f)

	jaTexts := map[int]string{}
	jaChapters := map[int]string{}
	for number := 1; number <= 205; number++ {
		if number == 200 {
			continue
		}
		text := fmt.Sprintf("JA CHAPTER_BODY_SENTINEL %d\n", number)
		jaTexts[number] = text
		jaChapters[number] = text
	}
	pubJA, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: watchTestSource, Language: "ja", Title: "Synthetic 210",
		Chapters: inventoryChapters(jaChapters),
	})
	if err != nil {
		t.Fatalf("publish JA: %v", err)
	}
	draft, err := env.svc.CreateLibraryTranslation(env.ctx, app.CreateTranslationRequest{
		EditionID: linked.EditionID, Language: "ru", SourceRevision: pubJA.RevisionID,
		TranslatorRunID: "mcp-draft-190",
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	for number := 1; number <= 190; number++ {
		if _, err := env.svc.PutLibraryTranslationChapter(env.ctx, linked.EditionID, draft.ID, app.PutTranslationChapterRequest{
			Number: number, SourceSHA256: library.SHA256([]byte(jaTexts[number])),
			Text: fmt.Sprintf("TRANSLATED_BODY_SENTINEL %d\n", number),
		}); err != nil {
			t.Fatalf("put draft %d: %v", number, err)
		}
	}
	if _, err := env.svc.BindLibrarySource(env.ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: "nru1234", EditionID: linked.EditionID,
		Language: "ru", Title: "Русский источник",
	}); err != nil {
		t.Fatalf("bind RU: %v", err)
	}
	ruChapters := map[int]string{}
	for number := 1; number <= 180; number++ {
		ruChapters[number] = fmt.Sprintf("RU CHAPTER_BODY_SENTINEL %d\n", number)
	}
	pubRU, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nru1234", Language: "ru", Title: "Русский источник",
		Chapters: inventoryChapters(ruChapters),
	})
	if err != nil {
		t.Fatalf("publish RU: %v", err)
	}
	editionView, err := env.svc.GetEdition(env.ctx, linked.EditionID)
	if err != nil {
		t.Fatalf("get edition: %v", err)
	}
	if _, err := env.svc.RecordProgress(env.ctx, app.RecordProgressRequest{
		MutationBase: app.MutationBase{
			RequestID: "mcp-book-progress", Actor: app.Actor{Principal: "test", Origin: domain.OriginUser},
			ExpectedRevision: &editionView.Revision,
		},
		EditionID: linked.EditionID, Unit: domain.UnitChapter, Position: "42",
		ObservedAt: time.Date(2026, 12, 29, 4, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}
	f.resetCalls()
	before := snapshotWatchDB(t, env)

	res := env.call(ToolGetBookStatus, map[string]any{"work_id": linked.WorkID})
	var view bookStatusView
	watchDecode(t, res, &view)
	if view.Status != "resolved" || view.Ambiguous || view.WorkID != linked.WorkID ||
		view.EditionID != linked.EditionID || view.Partial || len(view.Issues) != 0 {
		t.Fatalf("book status envelope = %+v", view.BookStatus)
	}
	if view.ImportedEvents == nil || *view.ImportedEvents != 0 {
		t.Fatalf("imported_events = %v", view.ImportedEvents)
	}
	local := map[string]app.BookLocalAvailability{}
	for _, row := range view.Local {
		local[row.Key] = row
	}
	ja := local["narou/n2166fe"]
	if ja.Language != "ja" || ja.LocalChapters != 204 || ja.LastChapter == nil ||
		*ja.LastChapter != 205 || ja.ContiguousThrough != 199 || !ja.Gaps || ja.GapCount != 1 ||
		ja.CurrentRevision == nil || *ja.CurrentRevision != pubJA.RevisionID {
		t.Fatalf("JA local = %+v", ja)
	}
	ru := local["narou/nru1234"]
	if ru.Language != "ru" || ru.LocalChapters != 180 || ru.LastChapter == nil ||
		*ru.LastChapter != 180 || ru.ContiguousThrough != 180 || ru.Gaps ||
		ru.CurrentRevision == nil || *ru.CurrentRevision != pubRU.RevisionID {
		t.Fatalf("RU local = %+v", ru)
	}
	upstreams := map[string]app.BookUpstreamStatus{}
	for _, row := range view.Upstreams {
		upstreams[row.SourceKey] = row
	}
	jaUpstream := upstreams["narou/n2166fe"]
	if jaUpstream.State != "active" || jaUpstream.LastActiveChapter == nil ||
		*jaUpstream.LastActiveChapter != 210 || jaUpstream.ObservedAt == nil ||
		!jaUpstream.ObservedAt.Equal(baseWatchTime().Add(5*time.Minute)) {
		t.Fatalf("JA upstream = %+v", jaUpstream)
	}
	if ruUpstream := upstreams["narou/nru1234"]; ruUpstream.State != "unlinked" || ruUpstream.LastActiveChapter != nil {
		t.Fatalf("RU upstream = %+v", ruUpstream)
	}
	if len(view.Translations) != 1 || len(view.PublishedTranslations) != 0 || view.PublishedTranslation != nil {
		t.Fatalf("published translation distinction = %+v / %+v / %v",
			view.Translations, view.PublishedTranslations, view.PublishedTranslation)
	}
	draftView := view.Translations[0]
	if draftView.VersionID != draft.ID || draftView.Status != "draft" || draftView.Published ||
		draftView.Verified || draftView.LastChapter == nil || *draftView.LastChapter != 190 ||
		draftView.TotalChapters != 204 || draftView.TranslatedChapters != 190 ||
		draftView.MissingChapters != 14 || draftView.SourceKey != "narou/n2166fe" {
		t.Fatalf("draft availability = %+v", draftView)
	}
	if view.Progress.Chapter == nil || view.Progress.Chapter.Position != "42" ||
		view.Progress.Volume != nil || view.Progress.Percent != nil {
		t.Fatalf("personal progress = %+v", view.Progress)
	}

	// Continuations point to existing detail tools and valid targets.
	expected := []struct {
		tool string
		args map[string]string
	}{
		{ToolGetLibraryEdition, map[string]string{"edition_id": linked.EditionID}},
		{ToolListLibraryTranslations, map[string]string{"edition_id": linked.EditionID}},
		{ToolGetLibraryTranslationProgress, map[string]string{"edition_id": linked.EditionID}},
		{ToolGetLibrarySource, map[string]string{"provider": "narou", "source_id": "n2166fe", "edition_id": linked.EditionID}},
		{ToolGetLibrarySource, map[string]string{"provider": "narou", "source_id": "nru1234", "edition_id": linked.EditionID}},
		{ToolGetWatchStatus, map[string]string{"edition_id": linked.EditionID, "source_id": "n2166fe"}},
		{ToolGetWatchHistory, map[string]string{"edition_id": linked.EditionID, "source_id": "n2166fe"}},
		{ToolGetWatchStatus, map[string]string{"edition_id": linked.EditionID, "source_id": "nru1234"}},
	}
	for _, want := range expected {
		if !hasBookStatusContinuation(view.Continuations, want.tool, want.args) {
			t.Fatalf("missing continuation %s %v in %+v", want.tool, want.args, view.Continuations)
		}
	}
	// Invoke one continuation through the protocol to prove it chains.
	statusRes := env.call(ToolGetWatchStatus, map[string]any{
		"edition_id": linked.EditionID, "source_id": "n2166fe",
	})
	var watchStatus watchStatusView
	watchDecode(t, statusRes, &watchStatus)
	if watchStatus.State != "active" || watchStatus.WorkID != linked.WorkID {
		t.Fatalf("continuation status = %+v", watchStatus)
	}

	// The MCP payload matches the shared application result.
	direct, err := env.svc.GetBookStatus(env.ctx, f.client, app.BookStatusRequest{WorkID: linked.WorkID})
	if err != nil {
		t.Fatalf("direct GetBookStatus: %v", err)
	}
	gotMap := bookStatusJSONMap(t, resultText(t, res))
	delete(gotMap, "continuations")
	gotRaw, _ := json.Marshal(gotMap)
	sameJSON(t, string(gotRaw), inventoryJSON(t, direct))

	if after := snapshotWatchDB(t, env); after != before {
		t.Fatalf("book status reads mutated state: before=%+v after=%+v", before, after)
	}
	for _, name := range []string{"scan_watch", "add_watch", "pause_watch", "resume_watch", "set_watch_interval"} {
		if got := f.callCount(name); got != 0 {
			t.Fatalf("%s called %d times during get_book_status", name, got)
		}
	}
	text := resultText(t, res)
	for _, forbidden := range []string{
		env.root, env.stateDir, "CHAPTER_BODY_SENTINEL", "TRANSLATED_BODY_SENTINEL",
		watchTestToken, f.tokenPath, watchPrivateDiag, "p2166fe", "s2166fe",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("book status leaked %q: %s", forbidden, text)
		}
	}
}

func TestMCPBookStatusLocalOnlyPublishedAndValidation(t *testing.T) {
	env := openWatchTestEnv(t, nil)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Local Only Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	if _, err := env.svc.BindLibrarySource(env.ctx, app.BindSourceRequest{
		Provider: "narou", SourceID: "nlocal1", EditionID: editionID,
		Language: "ja", Title: "Local Source",
	}); err != nil {
		t.Fatalf("bind source: %v", err)
	}
	chapters := map[int]string{
		1: "LOCAL_CHAPTER_BODY_SENTINEL 1\n",
		2: "LOCAL_CHAPTER_BODY_SENTINEL 2\n",
		3: "LOCAL_CHAPTER_BODY_SENTINEL 3\n",
	}
	pub, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: "narou", SourceID: "nlocal1", Language: "ja", Title: "Local Source",
		Chapters: inventoryChapters(chapters),
	})
	if err != nil {
		t.Fatalf("publish source: %v", err)
	}
	version, err := env.svc.CreateLibraryTranslation(env.ctx, app.CreateTranslationRequest{
		EditionID: editionID, Language: "ru", SourceRevision: pub.RevisionID,
		TranslatorRunID: "local-published",
	})
	if err != nil {
		t.Fatalf("create translation: %v", err)
	}
	for number := 1; number <= 3; number++ {
		if _, err := env.svc.PutLibraryTranslationChapter(env.ctx, editionID, version.ID, app.PutTranslationChapterRequest{
			Number: number, SourceSHA256: library.SHA256([]byte(chapters[number])),
			Text: fmt.Sprintf("LOCAL_TRANSLATED_SENTINEL %d\n", number),
		}); err != nil {
			t.Fatalf("put translation %d: %v", number, err)
		}
	}
	if _, err := env.svc.FinalizeLibraryTranslation(env.ctx, editionID, version.ID); err != nil {
		t.Fatalf("finalize translation: %v", err)
	}
	if _, err := env.db.DB().Exec(`UPDATE translation_versions SET status='published' WHERE id=?`, version.ID); err != nil {
		t.Fatalf("mark published: %v", err)
	}

	var view bookStatusView
	watchDecode(t, env.call(ToolGetBookStatus, map[string]any{"edition_id": editionID}), &view)
	if view.Status != "resolved" || view.Partial || len(view.Local) != 1 ||
		view.Local[0].LastChapter == nil || *view.Local[0].LastChapter != 3 ||
		len(view.Upstreams) != 1 || view.Upstreams[0].State != "unlinked" ||
		view.Upstreams[0].LastActiveChapter != nil || view.PublishedTranslation == nil ||
		len(view.PublishedTranslations) != 1 || !view.PublishedTranslation.Verified ||
		view.PublishedTranslation.VersionID != version.ID ||
		view.PublishedTranslation.Status != "published" ||
		view.Progress.Chapter != nil {
		t.Fatalf("local-only published status = %+v", view.BookStatus)
	}

	// Multiple editions return choices; no title-based or first-edition guess.
	ambiguousWork := seedWork(t, env.db, store.TitleInput{Text: "Ambiguous Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	first := seedEdition(t, env.db, ambiguousWork, domain.KindWebNovel)
	second := seedEdition(t, env.db, ambiguousWork, domain.KindManga)
	var choices bookStatusView
	watchDecode(t, env.call(ToolGetBookStatus, map[string]any{"work_id": ambiguousWork}), &choices)
	if choices.Status != "ambiguous" || !choices.Ambiguous || len(choices.Choices) != 2 ||
		choices.Choices[0].EditionID != first || choices.Choices[1].EditionID != second ||
		choices.EditionID != "" || len(choices.Local) != 0 || choices.ImportedEvents != nil {
		t.Fatalf("ambiguous choices = %+v", choices.BookStatus)
	}
	if !hasBookStatusContinuation(choices.Continuations, ToolGetLibraryEdition, map[string]string{"edition_id": first}) ||
		!hasBookStatusContinuation(choices.Continuations, ToolGetBookStatus, map[string]string{"edition_id": second}) {
		t.Fatalf("ambiguous continuations = %+v", choices.Continuations)
	}

	if code := failureCode(t, env.call(ToolGetBookStatus, map[string]any{})); code != "invalid_argument" {
		t.Fatalf("empty request = %q, want invalid_argument", code)
	}
	if code := failureCode(t, env.call(ToolGetBookStatus, map[string]any{
		"work_id": ambiguousWork, "edition_id": first,
	})); code != "invalid_argument" {
		t.Fatalf("two targets = %q, want invalid_argument", code)
	}
	if code := failureCode(t, env.call(ToolGetBookStatus, map[string]any{"work_id": "missing-work"})); code != "not_found" {
		t.Fatalf("missing work = %q, want not_found", code)
	}
	if res := env.call(ToolGetBookStatus, map[string]any{"work_id": workID, "bogus": 1}); !res.IsError {
		t.Fatalf("unknown field was accepted: %s", resultText(t, res))
	}
	text := resultText(t, env.call(ToolGetBookStatus, map[string]any{"edition_id": editionID}))
	if strings.Contains(text, "LOCAL_CHAPTER_BODY_SENTINEL") || strings.Contains(text, "LOCAL_TRANSLATED_SENTINEL") {
		t.Fatalf("book status leaked chapter body: %s", text)
	}
}
