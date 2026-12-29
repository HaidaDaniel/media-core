package mcp

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type readerChapterInput struct {
	Title string
	Text  string
}

func readerPublish(t *testing.T, env *inventoryEnv, editionID, provider, sourceID, language, title string, chapters map[int]readerChapterInput) library.PublishResult {
	t.Helper()
	if _, err := env.svc.BindLibrarySource(env.ctx, app.BindSourceRequest{
		Provider: provider, SourceID: sourceID, EditionID: editionID, Language: language, Title: title,
	}); err != nil {
		t.Fatalf("bind reader source: %v", err)
	}
	numbers := make([]int, 0, len(chapters))
	for number := range chapters {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	publish := make([]app.PublishChapter, 0, len(numbers))
	for _, number := range numbers {
		input := chapters[number]
		publish = append(publish, app.PublishChapter{
			Number: number, Filename: library.CanonicalFileName(number),
			SourceSHA256: library.SHA256([]byte(input.Text)), Title: input.Title, Text: input.Text,
		})
	}
	result, err := env.svc.PublishLibraryRevision(env.ctx, app.PublishRevisionRequest{
		Provider: provider, SourceID: sourceID, Language: language, Title: title, Chapters: publish,
	})
	if err != nil {
		t.Fatalf("publish reader revision: %v", err)
	}
	return result
}

func readerArgs(editionID, provider, sourceID, revision, action string, extra map[string]any) map[string]any {
	args := map[string]any{
		"action": action, "edition_id": editionID, "provider": provider,
		"source_id": sourceID, "revision": revision,
	}
	for key, value := range extra {
		args[key] = value
	}
	return args
}

type readerSideEffects struct {
	ProgressRows int
	JournalRows  int
	EditionJSON  string
}

func snapshotReaderSideEffects(t *testing.T, env *inventoryEnv, editionID string) readerSideEffects {
	t.Helper()
	var state readerSideEffects
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM progress_observations`).Scan(&state.ProgressRows); err != nil {
		t.Fatal(err)
	}
	if err := env.db.DB().QueryRow(`SELECT count(*) FROM mutation_journal`).Scan(&state.JournalRows); err != nil {
		t.Fatal(err)
	}
	view, err := env.svc.GetEdition(env.ctx, editionID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	state.EditionJSON = string(raw)
	return state
}

func TestMCPReadOriginalTOCAndChunks(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Pinned Reader Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	first := "第一章 始まり — Глава первая\r\nline two\n"
	third := strings.Repeat("日本語の文章とКириллица текст — 第三章\r\n", 350)
	final := "第七章 финал\n"
	pub := readerPublish(t, env, editionID, "local", "readerbook1", "ja", "Original", map[int]readerChapterInput{
		1: {Title: "First Chapter", Text: first},
		3: {Title: "Long Mixed Third", Text: third},
		7: {Title: "Final Chapter", Text: final},
	})
	revision := pub.RevisionID

	// A draft translation with different text stays separate from the
	// original reader.
	version, err := env.svc.CreateLibraryTranslation(env.ctx, app.CreateTranslationRequest{
		EditionID: editionID, Language: "ru", SourceRevision: revision, TranslatorRunID: "reader-draft",
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if _, err := env.svc.PutLibraryTranslationChapter(env.ctx, editionID, version.ID, app.PutTranslationChapterRequest{
		Number: 3, SourceSHA256: library.SHA256([]byte(third)),
		Text: "DRAFT_TRANSLATION_SENTINEL must not be returned",
	}); err != nil {
		t.Fatalf("put draft chapter: %v", err)
	}
	editionView, err := env.svc.GetEdition(env.ctx, editionID)
	if err != nil {
		t.Fatalf("get edition: %v", err)
	}
	if _, err := env.svc.RecordProgress(env.ctx, app.RecordProgressRequest{
		MutationBase: app.MutationBase{
			RequestID: "reader-progress-before", Actor: app.Actor{Principal: "test", Origin: domain.OriginUser},
			ExpectedRevision: &editionView.Revision,
		},
		EditionID: editionID, Unit: domain.UnitChapter, Position: "2",
		ObservedAt: time.Date(2026, 12, 29, 5, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("record progress: %v", err)
	}
	before := snapshotReaderSideEffects(t, env, editionID)

	tools, err := env.session.ListTools(env.ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	foundTool := false
	for _, tool := range tools.Tools {
		if tool.Name != ToolReadOriginal {
			continue
		}
		foundTool = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("read_original must be read-only: %+v", tool.Annotations)
		}
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Properties map[string]struct {
				Enum []string `json:"enum"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		actions := schema.Properties["action"].Enum
		if strings.Join(actions, ",") != "toc,chapter" {
			t.Fatalf("read_original actions = %v", actions)
		}
	}
	if !foundTool {
		t.Fatal("tools/list missing read_original")
	}

	// TOC page 1 and page 2 match the shared app.ReadOriginal snapshot used
	// by the HTTP reader.
	toc1Res := env.call(ToolReadOriginal, readerArgs(editionID, "local", "readerbook1", revision, OriginalActionTOC, map[string]any{"page": 1, "limit": 2}))
	var toc1 originalReadResult
	watchDecode(t, toc1Res, &toc1)
	if toc1.Action != OriginalActionTOC || toc1.EditionID != editionID ||
		toc1.Provider != "local" || toc1.SourceID != "readerbook1" || toc1.Revision != revision ||
		toc1.Total != 3 || toc1.Page != 1 || toc1.Pages != 2 || toc1.Limit != 2 ||
		len(toc1.TOC) != 2 || toc1.TOC[0].Number != 1 || toc1.TOC[0].Title != "First Chapter" ||
		toc1.TOC[1].Number != 3 || toc1.TOC[1].Title != "Long Mixed Third" ||
		toc1.PreviousPage != nil || toc1.NextPage == nil || *toc1.NextPage != 2 ||
		toc1.UntrustedText != nil || toc1.Chapter != nil {
		t.Fatalf("TOC page 1 = %+v", toc1)
	}
	toc1Again := env.call(ToolReadOriginal, readerArgs(editionID, "local", "readerbook1", revision, OriginalActionTOC, map[string]any{"page": 1, "limit": 2}))
	sameJSON(t, resultText(t, toc1Res), resultText(t, toc1Again))
	directTOC, err := env.svc.ReadOriginal(env.ctx, editionID, "local", "readerbook1", revision, 0, 1, 2)
	if err != nil {
		t.Fatalf("direct TOC: %v", err)
	}
	sameJSON(t, inventoryJSON(t, toc1.TOC), inventoryJSON(t, directTOC.TOC))

	toc2Res := env.call(ToolReadOriginal, readerArgs(editionID, "local", "readerbook1", revision, OriginalActionTOC, map[string]any{"page": 2, "limit": 2}))
	var toc2 originalReadResult
	watchDecode(t, toc2Res, &toc2)
	if len(toc2.TOC) != 1 || toc2.TOC[0].Number != 7 || toc2.TOC[0].Title != "Final Chapter" ||
		toc2.PreviousPage == nil || *toc2.PreviousPage != 1 || toc2.NextPage != nil {
		t.Fatalf("TOC page 2 = %+v", toc2)
	}
	if code := failureCode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "readerbook1", revision, OriginalActionTOC, map[string]any{"page": 3, "limit": 2}))); code != "not_found" {
		t.Fatalf("missing TOC page = %q, want not_found", code)
	}

	// Deliberate chapter retrieval returns bounded UTF-8 chunks and an
	// opaque continuation; repeated page calls are identical.
	chunkArgs := func(cursor *string) map[string]any {
		extra := map[string]any{"chapter": 3}
		if cursor != nil {
			extra["cursor"] = *cursor
		}
		return readerArgs(editionID, "local", "readerbook1", revision, OriginalActionChapter, extra)
	}
	firstRes := env.call(ToolReadOriginal, chunkArgs(nil))
	var firstView originalReadResult
	watchDecode(t, firstRes, &firstView)
	if firstView.Action != OriginalActionChapter || firstView.Chapter == nil || *firstView.Chapter != 3 ||
		firstView.Title == nil || *firstView.Title != "Long Mixed Third" ||
		firstView.Previous == nil || *firstView.Previous != 1 ||
		firstView.Next == nil || *firstView.Next != 7 ||
		firstView.SourceSHA256 != library.SHA256([]byte(third)) ||
		firstView.UntrustedText == nil || !firstView.UntrustedText.Untrusted ||
		firstView.UntrustedText.Encoding != "utf-8" ||
		firstView.UntrustedText.ContentType != "text/plain; charset=utf-8" ||
		firstView.UntrustedText.OffsetBytes != 0 ||
		firstView.UntrustedText.ByteLength != len(firstView.UntrustedText.Content) ||
		firstView.UntrustedText.ByteLength > originalChunkBytes ||
		firstView.UntrustedText.TotalBytes != len(third) ||
		firstView.NextCursor == nil || *firstView.NextCursor == "" ||
		!strings.Contains(firstView.UntrustedText.Content, "日本語") ||
		!strings.Contains(firstView.UntrustedText.Content, "Кириллица") {
		t.Fatalf("first chapter chunk = %+v", firstView)
	}
	firstAgain := env.call(ToolReadOriginal, chunkArgs(nil))
	sameJSON(t, resultText(t, firstRes), resultText(t, firstAgain))

	var reconstructed strings.Builder
	reconstructed.WriteString(firstView.UntrustedText.Content)
	offset := firstView.UntrustedText.OffsetBytes + firstView.UntrustedText.ByteLength
	cursor := firstView.NextCursor
	for cursor != nil {
		res := env.call(ToolReadOriginal, chunkArgs(cursor))
		var page originalReadResult
		watchDecode(t, res, &page)
		repeat := env.call(ToolReadOriginal, chunkArgs(cursor))
		sameJSON(t, resultText(t, res), resultText(t, repeat))
		if page.UntrustedText == nil || !page.UntrustedText.Untrusted ||
			page.UntrustedText.OffsetBytes != offset ||
			page.UntrustedText.ByteLength != len(page.UntrustedText.Content) ||
			page.UntrustedText.ByteLength > originalChunkBytes ||
			page.UntrustedText.TotalBytes != len(third) ||
			page.SourceSHA256 != library.SHA256([]byte(third)) {
			t.Fatalf("chapter chunk at offset %d = %+v", offset, page)
		}
		reconstructed.WriteString(page.UntrustedText.Content)
		offset += page.UntrustedText.ByteLength
		cursor = page.NextCursor
	}
	if reconstructed.String() != third || offset != len(third) {
		t.Fatalf("reconstructed length=%d want=%d exact=%v", reconstructed.Len(), len(third), reconstructed.String() == third)
	}
	if !strings.Contains(reconstructed.String(), "日本語") || !strings.Contains(reconstructed.String(), "Кириллица") {
		t.Fatal("mixed scripts missing from reconstructed text")
	}
	directChapter, err := env.svc.ReadOriginal(env.ctx, editionID, "local", "readerbook1", revision, 3, 0, 100)
	if err != nil {
		t.Fatalf("direct chapter: %v", err)
	}
	if reconstructed.String() != directChapter.Text || firstView.SourceSHA256 != directChapter.SourceSHA256 ||
		firstView.Previous == nil || *firstView.Previous != directChapter.Previous ||
		firstView.Next == nil || *firstView.Next != directChapter.Next {
		t.Fatal("MCP chapter content differs from shared app.ReadOriginal")
	}

	// Last sparse chapter has no next chapter, and toc action never returns
	// chapter text.
	lastRes := env.call(ToolReadOriginal, readerArgs(editionID, "local", "readerbook1", revision, OriginalActionChapter, map[string]any{"chapter": 7}))
	var lastView originalReadResult
	watchDecode(t, lastRes, &lastView)
	if lastView.Previous == nil || *lastView.Previous != 3 || lastView.Next != nil ||
		lastView.UntrustedText == nil || lastView.UntrustedText.Content != final || lastView.NextCursor != nil {
		t.Fatalf("last chapter = %+v", lastView)
	}
	if strings.Contains(resultText(t, toc1Res), `"untrusted_text"`) ||
		strings.Contains(resultText(t, firstRes), "DRAFT_TRANSLATION_SENTINEL") {
		t.Fatal("reader leaked draft text or mixed TOC/chapter payloads")
	}
	for _, text := range []string{resultText(t, toc1Res), resultText(t, firstRes), resultText(t, lastRes)} {
		for _, forbidden := range []string{env.root, env.stateDir, "/blobs", "DRAFT_TRANSLATION_SENTINEL"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("reader response leaked %q: %s", forbidden, text)
			}
		}
	}

	if after := snapshotReaderSideEffects(t, env, editionID); after != before {
		t.Fatalf("reader reads mutated state: before=%+v after=%+v", before, after)
	}
}

func TestMCPReadOriginalPinnedRevisionsAndFailures(t *testing.T) {
	env := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	workID := seedWork(t, env.db, store.TitleInput{Text: "Revision Reader Work", Kind: domain.TitleOriginal, Provenance: "manual"})
	editionID := seedEdition(t, env.db, workID, domain.KindWebNovel)
	oldText := strings.Repeat("旧章 日本語 Кириллица ", 1200)
	oldRevision := readerPublish(t, env, editionID, "local", "revisionbook", "ja", "Revision Book", map[int]readerChapterInput{
		1: {Title: "Old One", Text: oldText},
		2: {Title: "Old Two", Text: "second old\n"},
	})
	oldRev := oldRevision.RevisionID
	before := snapshotReaderSideEffects(t, env, editionID)

	firstRes := env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", oldRev, OriginalActionChapter, map[string]any{"chapter": 1}))
	var firstView originalReadResult
	watchDecode(t, firstRes, &firstView)
	if firstView.NextCursor == nil || firstView.UntrustedText == nil {
		t.Fatalf("old first chunk = %+v", firstView)
	}
	oldCursor := *firstView.NextCursor

	newText := "NEW_REVISION_TEXT must not mix with old continuation\n"
	newRevision := readerPublish(t, env, editionID, "local", "revisionbook", "ja", "Revision Book", map[int]readerChapterInput{
		1: {Title: "New One", Text: newText},
		2: {Title: "New Two", Text: "second new\n"},
	})
	newRev := newRevision.RevisionID
	if newRev == oldRev {
		t.Fatal("revision digest did not change")
	}
	if code := failureCode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", newRev, OriginalActionChapter, map[string]any{
		"chapter": 1, "cursor": oldCursor,
	}))); code != "invalid_argument" {
		t.Fatalf("stale continuation on new revision = %q, want invalid_argument", code)
	}
	// The old pinned revision remains readable and exact after current moved.
	var reconstructedOld strings.Builder
	reconstructedOld.WriteString(firstView.UntrustedText.Content)
	cursor := oldCursor
	for cursor != "" {
		res := env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", oldRev, OriginalActionChapter, map[string]any{
			"chapter": 1, "cursor": cursor,
		}))
		var chunk originalReadResult
		watchDecode(t, res, &chunk)
		if chunk.UntrustedText == nil {
			t.Fatal("missing old revision chunk")
		}
		reconstructedOld.WriteString(chunk.UntrustedText.Content)
		if chunk.NextCursor == nil {
			cursor = ""
		} else {
			cursor = *chunk.NextCursor
		}
	}
	if reconstructedOld.String() != oldText {
		t.Fatal("pinned old revision continuation did not stay exact")
	}
	var newView originalReadResult
	watchDecode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", newRev, OriginalActionChapter, map[string]any{"chapter": 1})), &newView)
	if newView.UntrustedText == nil || newView.UntrustedText.Content != newText ||
		newView.SourceSHA256 == firstView.SourceSHA256 {
		t.Fatalf("new revision read = %+v", newView)
	}

	// A cursor from chapter 1 cannot be used on chapter 2 or malformed input.
	for _, extra := range []map[string]any{
		{"chapter": 2, "cursor": oldCursor},
		{"chapter": 1, "cursor": "not-base64!!"},
		{"chapter": 1, "page": 1},
		{"chapter": 1, "limit": 10},
	} {
		if code := failureCode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", oldRev, OriginalActionChapter, extra))); code != "invalid_argument" {
			t.Fatalf("invalid chapter args %v = %q, want invalid_argument", extra, code)
		}
	}
	if code := failureCode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", oldRev, OriginalActionChapter, map[string]any{}))); code != "invalid_argument" {
		t.Fatalf("missing chapter = %q, want invalid_argument", code)
	}
	for _, extra := range []map[string]any{{"chapter": 1}, {"cursor": oldCursor}} {
		if code := failureCode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", oldRev, OriginalActionTOC, extra))); code != "invalid_argument" {
			t.Fatalf("TOC with chapter/cursor %v = %q, want invalid_argument", extra, code)
		}
	}

	// Foreign edition and non-book edition fail explicitly.
	otherWork := seedWork(t, env.db, store.TitleInput{Text: "Other Edition", Kind: domain.TitleOriginal, Provenance: "manual"})
	foreignEdition := seedEdition(t, env.db, otherWork, domain.KindWebNovel)
	animeWork := seedWork(t, env.db, store.TitleInput{Text: "Anime Only", Kind: domain.TitleOriginal, Provenance: "manual"})
	animeEdition := seedEdition(t, env.db, animeWork, domain.KindAnime)
	animePub := readerPublish(t, env, animeEdition, "local", "animebook", "ja", "Anime Script", map[int]readerChapterInput{
		1: {Title: "Episode 1", Text: "NONBOOK_SECRET_TEXT"},
	})
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"foreign edition TOC", readerArgs(foreignEdition, "local", "revisionbook", oldRev, OriginalActionTOC, nil)},
		{"foreign edition chapter", readerArgs(foreignEdition, "local", "revisionbook", oldRev, OriginalActionChapter, map[string]any{"chapter": 1})},
		{"non-book TOC", readerArgs(animeEdition, "local", "animebook", animePub.RevisionID, OriginalActionTOC, nil)},
		{"non-book chapter", readerArgs(animeEdition, "local", "animebook", animePub.RevisionID, OriginalActionChapter, map[string]any{"chapter": 1})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := env.call(ToolReadOriginal, tc.args)
			if code := failureCode(t, res); code != "not_found" {
				t.Fatalf("failure = %q, want not_found", code)
			}
			for _, forbidden := range []string{"NONBOOK_SECRET_TEXT", env.root, env.stateDir, "/blobs"} {
				if strings.Contains(resultText(t, res), forbidden) {
					t.Fatalf("failure leaked %q: %s", forbidden, resultText(t, res))
				}
			}
		})
	}

	// Missing and corrupt blobs fail without exposing content or paths.
	digest := library.SHA256([]byte(newText))
	blob := env.root + "/blobs/" + digest[:2] + "/" + digest
	originalBlob := []byte(newText)
	if err := os.Remove(blob); err != nil {
		t.Fatalf("remove blob: %v", err)
	}
	missingRes := env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", newRev, OriginalActionChapter, map[string]any{"chapter": 1}))
	if code := failureCode(t, missingRes); code != "storage_error" {
		t.Fatalf("missing blob = %q, want storage_error", code)
	}
	if err := os.WriteFile(blob, []byte("corrupt bytes"), 0600); err != nil {
		t.Fatalf("write corrupt blob: %v", err)
	}
	corruptRes := env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", newRev, OriginalActionChapter, map[string]any{"chapter": 1}))
	if code := failureCode(t, corruptRes); code != "storage_error" {
		t.Fatalf("corrupt blob = %q, want storage_error", code)
	}
	if err := os.WriteFile(blob, originalBlob, 0600); err != nil {
		t.Fatalf("restore blob: %v", err)
	}
	for _, text := range []string{resultText(t, missingRes), resultText(t, corruptRes)} {
		for _, forbidden := range []string{"NEW_REVISION_TEXT", "旧章", env.root, env.stateDir, "/blobs", blob} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("blob failure leaked %q: %s", forbidden, text)
			}
		}
	}
	var restored originalReadResult
	watchDecode(t, env.call(ToolReadOriginal, readerArgs(editionID, "local", "revisionbook", newRev, OriginalActionChapter, map[string]any{"chapter": 1})), &restored)
	if restored.UntrustedText == nil || restored.UntrustedText.Content != newText {
		t.Fatalf("restored read = %+v", restored)
	}
	if after := snapshotReaderSideEffects(t, env, editionID); after != before {
		t.Fatalf("reader failure paths mutated state: before=%+v after=%+v", before, after)
	}
}
