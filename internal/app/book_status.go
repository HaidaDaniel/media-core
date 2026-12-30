package app

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

// Bounds keep one get_book_status answer compact and avoid unbounded
// Watcher or translation fan-out. Continuations point to detail tools for
// anything omitted.
const (
	MaxBookStatusChoices      = 20
	MaxBookStatusSources      = 16
	MaxBookStatusTranslations = 32
	maxTranslationChecks      = 2048
	maxTranslationBytes       = 32 << 20
)

// BookStatusRequest selects one work or one exact edition.
type BookStatusRequest struct {
	WorkID    string
	EditionID string
}

// BookStatusChoice is one exact edition choice returned instead of guessing
// when a work has several editions.
type BookStatusChoice struct {
	EditionID string             `json:"edition_id"`
	Kind      domain.EditionKind `json:"kind"`
	Language  *string            `json:"language"`
	Revision  int64              `json:"revision"`
}

// BookLocalAvailability describes downloaded chapters for one bound
// content source. Chapter count, last number, contiguous coverage and gaps
// are separate facts; no value is guessed from another count.
type BookLocalAvailability struct {
	Key               string  `json:"key"`
	Provider          string  `json:"provider"`
	SourceID          string  `json:"source_id"`
	Language          string  `json:"language"`
	Title             string  `json:"title,omitempty"`
	CurrentRevision   *string `json:"current_revision"`
	PublishedChapters *int    `json:"published_chapters"`
	LocalChapters     int     `json:"local_chapters"`
	LastChapter       *int    `json:"last_chapter"`
	ContiguousThrough int     `json:"contiguous_through"`
	Gaps              bool    `json:"gaps"`
	GapCount          int     `json:"gap_count"`
}

// BookUpstreamStatus is the Watcher-backed upstream latest active chapter.
// A missing subscription, an unavailable producer and a removed watch are
// explicitly different states; the chapter and timestamp stay null when
// unconfirmed.
type BookUpstreamStatus struct {
	SourceKey         string          `json:"source_key"`
	EditionID         string          `json:"edition_id"`
	Language          string          `json:"language"`
	State             string          `json:"state"`
	InventoryState    string          `json:"inventory_state,omitempty"`
	LastActiveChapter *int64          `json:"last_active_chapter"`
	LastActiveTitle   *string         `json:"last_active_title"`
	ObservedAt        *time.Time      `json:"observed_at"`
	Issue             watcher.Failure `json:"issue,omitempty"`
	Failed            bool            `json:"failed,omitempty"`
	RemovedAt         *time.Time      `json:"removed_at,omitempty"`
	CheckedAt         *time.Time      `json:"checked_at,omitempty"`
	NextAt            *time.Time      `json:"next_at,omitempty"`
}

// BookProgressEntry is one personal progress observation in its own unit.
type BookProgressEntry struct {
	ID         string    `json:"id"`
	Unit       string    `json:"unit"`
	Position   string    `json:"position"`
	Total      *string   `json:"total"`
	ObservedAt time.Time `json:"observed_at"`
}

// BookProgress keeps every unit separate; an absent observation is null,
// never zero.
type BookProgress struct {
	Chapter *BookProgressEntry `json:"chapter"`
	Volume  *BookProgressEntry `json:"volume"`
	Episode *BookProgressEntry `json:"episode"`
	Page    *BookProgressEntry `json:"page"`
	Percent *BookProgressEntry `json:"percent"`
}

// BookTranslationAvailability reports one translation version's status and
// verified coverage against its source. Published is true only for the
// current choice or legacy publication metadata where no selection history exists.
// Verified means no missing or stale chapters
// against the current source revision and readable translation files.
// A local source is never a published translation.
type BookTranslationAvailability struct {
	VersionID          string `json:"version_id"`
	Language           string `json:"language"`
	Status             string `json:"status"`
	Origin             string `json:"origin"`
	SourceID           string `json:"source_id"`
	SourceKey          string `json:"source_key,omitempty"`
	SourceRevision     string `json:"source_revision"`
	TotalChapters      int    `json:"total_chapters"`
	TranslatedChapters int    `json:"translated_chapters"`
	MissingChapters    int    `json:"missing_chapters"`
	StaleChapters      int    `json:"stale_chapters"`
	ApprovedChapters   int    `json:"approved_chapters"`
	LastChapter        *int   `json:"last_chapter"`
	ContiguousThrough  int    `json:"contiguous_through"`
	Gaps               bool   `json:"gaps"`
	GapCount           int    `json:"gap_count"`
	LegacyPublication  bool   `json:"legacy_publication,omitempty"`
	SelectedChapters   int    `json:"selected_chapters"`
	Published          bool   `json:"published"`
	Verified           bool   `json:"verified"`
	VerificationIssue  string `json:"verification_issue,omitempty"`
}

// BookStatus is the bounded composed answer. Nullable fields distinguish an
// unknown answer from a confirmed zero or empty collection.
type BookStatus struct {
	WorkID                string                        `json:"work_id"`
	WorkTitle             string                        `json:"work_title,omitempty"`
	EditionID             string                        `json:"edition_id,omitempty"`
	EditionLanguage       *string                       `json:"edition_language"`
	Status                string                        `json:"status"`
	Ambiguous             bool                          `json:"ambiguous"`
	Choices               []BookStatusChoice            `json:"choices"`
	Local                 []BookLocalAvailability       `json:"local"`
	Upstreams             []BookUpstreamStatus          `json:"upstreams"`
	Translations          []BookTranslationAvailability `json:"translations"`
	PublishedTranslations []BookTranslationAvailability `json:"published_translations"`
	PublishedTranslation  *BookTranslationAvailability  `json:"published_translation"`
	Progress              BookProgress                  `json:"progress"`
	ImportedEvents        *int                          `json:"imported_events"`
	Partial               bool                          `json:"partial"`
	Issues                []string                      `json:"issues"`
}

func emptyBookStatus(workID, workTitle string) BookStatus {
	return BookStatus{
		WorkID:                workID,
		WorkTitle:             workTitle,
		Status:                "resolved",
		Choices:               []BookStatusChoice{},
		Local:                 []BookLocalAvailability{},
		Upstreams:             []BookUpstreamStatus{},
		Translations:          []BookTranslationAvailability{},
		PublishedTranslations: []BookTranslationAvailability{},
		Issues:                []string{},
	}
}

// GetBookStatus composes the existing catalog, library, translation and
// Watcher read use cases into one bounded answer. It never writes, scans,
// fetches source websites or returns chapter bodies.
func (s *Service) GetBookStatus(ctx context.Context, c *watcher.Client, req BookStatusRequest) (BookStatus, error) {
	workID := strings.TrimSpace(req.WorkID)
	editionID := strings.TrimSpace(req.EditionID)
	if (workID == "") == (editionID == "") {
		return BookStatus{}, NewAppError(ErrInvalidArgument, "provide exactly one of work_id or edition_id")
	}

	var work WorkView
	var edition EditionView
	if editionID != "" {
		resolved, err := s.GetEdition(ctx, editionID)
		if err != nil {
			return BookStatus{}, err
		}
		parent, err := s.GetWork(ctx, resolved.WorkID)
		if err != nil {
			return BookStatus{}, err
		}
		edition, work = resolved, parent
	} else {
		resolved, err := s.GetWork(ctx, workID)
		if err != nil {
			return BookStatus{}, err
		}
		work = resolved
		title := bookPreferredTitle(work)
		if len(work.Editions) == 0 {
			out := emptyBookStatus(work.ID, title)
			out.Status = "no_editions"
			return out, nil
		}
		if len(work.Editions) > 1 {
			out := emptyBookStatus(work.ID, title)
			out.Status = "ambiguous"
			out.Ambiguous = true
			limit := min(len(work.Editions), MaxBookStatusChoices)
			if len(work.Editions) > limit {
				out.Partial = true
				out.Issues = append(out.Issues, "choice_limit_reached")
			}
			for _, summary := range work.Editions[:limit] {
				out.Choices = append(out.Choices, BookStatusChoice{
					EditionID: summary.ID, Kind: summary.Kind,
					Language: summary.Language, Revision: summary.Revision,
				})
			}
			return out, nil
		}
		resolvedEdition, err := s.GetEdition(ctx, work.Editions[0].ID)
		if err != nil {
			return BookStatus{}, err
		}
		edition = resolvedEdition
	}

	out := emptyBookStatus(work.ID, bookPreferredTitle(work))
	out.EditionID = edition.ID
	out.EditionLanguage = edition.Language
	out.Progress = bookProgressFrom(edition.Progress)

	releases, err := s.ListReleases(ctx, ReleaseQuery{EditionID: edition.ID, Limit: 1})
	if err != nil {
		return BookStatus{}, err
	}
	imported := int(releases.Total)
	out.ImportedEvents = &imported

	content, err := s.LibraryEdition(ctx, edition.ID)
	if err != nil {
		if ctx.Err() != nil {
			return BookStatus{}, ctx.Err()
		}
		var appErr *AppError
		if errors.As(err, &appErr) {
			switch appErr.Code {
			case ErrConfigError:
				addBookIssue(&out, "library_unconfigured")
				return out, nil
			case ErrStorageError, ErrUnsafePath:
				addBookIssue(&out, "library_unavailable")
				return out, nil
			}
		}
		return BookStatus{}, err
	}

	sourceViews := content.Sources
	if len(sourceViews) > MaxBookStatusSources {
		sourceViews = sourceViews[:MaxBookStatusSources]
		addBookIssue(&out, "source_limit_reached")
	}
	sourceKeys := map[string]string{}
	watchCtx, cancel := context.WithTimeout(ctx, 22*time.Second)
	defer cancel()
	for _, source := range sourceViews {
		local := bookLocalAvailabilityFrom(source)
		out.Local = append(out.Local, local)
		sourceKeys[source.Source.SourceID] = local.Key
		if source.Source.Identity.Provider != "narou" {
			continue
		}
		history, err := s.WatchHistory(watchCtx, c, edition.ID, source.Source.Identity.ID)
		if ctx.Err() != nil {
			return BookStatus{}, ctx.Err()
		}
		if watchCtx.Err() != nil {
			history, err = WatchHistory{Issue: watcher.Unavailable}, nil
		}
		if err != nil {
			var appErr *AppError
			if errors.As(err, &appErr) && appErr.Code == ErrNotFound {
				out.Upstreams = append(out.Upstreams, BookUpstreamStatus{
					SourceKey: local.Key, EditionID: edition.ID,
					Language: local.Language, State: "unlinked",
				})
				continue
			}
			return BookStatus{}, err
		}
		upstream := bookUpstreamFrom(history, local.Key, edition.ID, local.Language)
		out.Upstreams = append(out.Upstreams, upstream)
		if history.Issue != "" {
			addBookIssue(&out, string(history.Issue))
		}
		switch history.InventoryState {
		case "incomplete", "missing", "unavailable":
			addBookIssue(&out, "watch_inventory_"+history.InventoryState)
		}
	}

	versions := content.Translations
	if len(versions) > MaxBookStatusTranslations {
		versions = versions[:MaxBookStatusTranslations]
		addBookIssue(&out, "translation_limit_reached")
	}
	if len(versions) == 0 {
		return out, nil
	}
	st, err := s.libraryReadStore()
	if err != nil {
		addBookIssue(&out, "library_unavailable")
		return out, nil
	}
	counts, err := s.selectedChapters(ctx, edition.ID, versions)
	if err != nil {
		return BookStatus{}, mapStoreError(err, MutationBase{})
	}
	budget := translationCheckBudget{files: maxTranslationChecks, bytes: maxTranslationBytes}
	allPublishedChecked := len(versions) == len(content.Translations)
	for _, version := range versions {
		detail, err := st.GetTranslation(ctx, edition.ID, version.ID)
		if err != nil {
			return BookStatus{}, mapLibraryError(err)
		}
		availability := bookTranslationAvailabilityFrom(detail, sourceKeys)
		coverage := counts[version.ID]
		availability.SelectedChapters = coverage.selected
		availability.LegacyPublication = !coverage.hasHistory && detail.Status == "published"
		availability.Published = availability.LegacyPublication || availability.SelectedChapters > 0
		if availability.Verified {
			availability.VerificationIssue = budget.check(ctx, st, detail.Chapters)
			if ctx.Err() != nil {
				return BookStatus{}, ctx.Err()
			}
			if availability.VerificationIssue != "" {
				availability.Verified = false
				addBookIssue(&out, availability.VerificationIssue)
				if availability.Published {
					allPublishedChecked = false
				}
			}
		}
		out.Translations = append(out.Translations, availability)
		if availability.Published && availability.Verified && (availability.LegacyPublication || availability.SelectedChapters == availability.TotalChapters) {
			out.PublishedTranslations = append(out.PublishedTranslations, availability)
		}
	}
	if allPublishedChecked && len(out.PublishedTranslations) == 1 {
		published := out.PublishedTranslations[0]
		out.PublishedTranslation = &published
	}
	return out, nil
}

// A single request shares the budget across all versions. Stop on a
// missing chapter or exhausted budget instead of claiming full coverage.
type translationCheckBudget struct {
	files int
	bytes int64
}

func (b *translationCheckBudget) check(ctx context.Context, st *library.Store, chapters []library.TranslationChapter) string {
	if len(chapters) > b.files {
		return "translation_check_limit"
	}
	for _, chapter := range chapters {
		if b.bytes <= 0 || ctx.Err() != nil {
			return "translation_check_limit"
		}
		b.files--
		n, err := st.VerifyTranslationBlob(chapter, b.bytes)
		b.bytes -= n
		if err != nil {
			return "translation_content_unverified"
		}
	}
	return ""
}

func bookPreferredTitle(work WorkView) string {
	for _, title := range work.Titles {
		if title.Preferred {
			return title.Text
		}
	}
	if len(work.Titles) > 0 {
		return work.Titles[0].Text
	}
	return ""
}

func addBookIssue(out *BookStatus, issue string) {
	if issue == "" {
		return
	}
	out.Partial = true
	for _, existing := range out.Issues {
		if existing == issue {
			return
		}
	}
	out.Issues = append(out.Issues, issue)
}

func bookProgressFrom(progress ProgressByUnit) BookProgress {
	convert := func(record *ProgressRecord) *BookProgressEntry {
		if record == nil {
			return nil
		}
		return &BookProgressEntry{
			ID: record.ID, Unit: string(record.Unit), Position: record.Position,
			Total: record.Total, ObservedAt: record.ObservedAt,
		}
	}
	return BookProgress{
		Chapter: convert(progress.Chapter),
		Volume:  convert(progress.Volume),
		Episode: convert(progress.Episode),
		Page:    convert(progress.Page),
		Percent: convert(progress.Percent),
	}
}

func bookLocalAvailabilityFrom(view LibrarySourceView) BookLocalAvailability {
	numbers := []int{}
	if view.CurrentInventory != nil {
		for _, chapter := range view.CurrentInventory.Chapters {
			numbers = append(numbers, chapter.Number)
		}
	}
	last, count, contiguous, gaps, gapCount := bookChapterCoverage(numbers)
	status := BookLocalAvailability{
		Key:      view.Source.Identity.Provider + "/" + view.Source.Identity.ID,
		Provider: view.Source.Identity.Provider, SourceID: view.Source.Identity.ID,
		Language: view.Source.Language, Title: view.Source.Title,
		LocalChapters: count, LastChapter: last,
		ContiguousThrough: contiguous, Gaps: gaps, GapCount: gapCount,
	}
	if view.Source.CurrentRevision != "" {
		revision := view.Source.CurrentRevision
		status.CurrentRevision = &revision
		for _, summary := range view.Revisions {
			if summary.RevisionID == revision {
				published := summary.ChapterCount
				status.PublishedChapters = &published
				break
			}
		}
	}
	return status
}

func bookUpstreamFrom(history WatchHistory, sourceKey, editionID, language string) BookUpstreamStatus {
	out := BookUpstreamStatus{
		SourceKey: sourceKey, EditionID: editionID, Language: language,
		State: "unknown", Issue: history.Issue, InventoryState: history.InventoryState,
		Failed: history.Failed, RemovedAt: history.Removed,
		CheckedAt: history.LastCheck, NextAt: history.Next,
	}
	switch {
	case history.Issue != "":
		out.State = "unknown"
	case history.Removed != nil:
		out.State = "removed"
	case history.Enabled:
		out.State = "active"
	default:
		out.State = "paused"
	}
	if history.Chapter != nil {
		number := history.Chapter.Number
		out.LastActiveChapter = &number
		if history.Chapter.Title != "" {
			title := history.Chapter.Title
			out.LastActiveTitle = &title
		}
		if !history.Chapter.Observed.IsZero() {
			observed := history.Chapter.Observed
			out.ObservedAt = &observed
		}
	}
	return out
}

func bookTranslationAvailabilityFrom(detail library.TranslationDetail, sourceKeys map[string]string) BookTranslationAvailability {
	numbers := make([]int, 0, len(detail.Chapters))
	for _, chapter := range detail.Chapters {
		numbers = append(numbers, chapter.Number)
	}
	last, count, contiguous, gaps, gapCount := bookChapterCoverage(numbers)
	progress := detail.Progress
	out := BookTranslationAvailability{
		VersionID: detail.ID, Language: detail.Language, Status: detail.Status,
		Origin: detail.Origin, SourceID: detail.SourceID,
		SourceKey: sourceKeys[detail.SourceID], SourceRevision: detail.SourceRevision,
		TotalChapters: progress.Total, TranslatedChapters: progress.Translated,
		MissingChapters: progress.Missing, StaleChapters: progress.Stale,
		ApprovedChapters: progress.Approved, LastChapter: last,
		ContiguousThrough: contiguous, Gaps: gaps, GapCount: gapCount,
	}
	// The count from stored chapters and the progress translated count
	// should agree; retain the explicit progress counters and coverage of
	// the stored numbers. Verified requires complete, non-stale coverage.
	out.Verified = progress.Total > 0 && progress.Translated == progress.Total &&
		progress.Missing == 0 && progress.Stale == 0 && count == progress.Translated
	return out
}

// bookChapterCoverage separates the highest chapter number, the number of
// stored chapters, the contiguous prefix from 1, and the positive gap count.
func bookChapterCoverage(numbers []int) (last *int, count, contiguous int, gaps bool, gapCount int) {
	if len(numbers) == 0 {
		return nil, 0, 0, false, 0
	}
	unique := make([]int, 0, len(numbers))
	seen := map[int]bool{}
	for _, number := range numbers {
		if number < 1 || seen[number] {
			continue
		}
		seen[number] = true
		unique = append(unique, number)
	}
	if len(unique) == 0 {
		return nil, 0, 0, false, 0
	}
	sort.Ints(unique)
	highest := unique[len(unique)-1]
	expected := 1
	for _, number := range unique {
		if number == expected {
			contiguous = expected
			expected++
			continue
		}
		if number > expected {
			break
		}
	}
	gapCount = highest - len(unique)
	if gapCount < 0 {
		gapCount = 0
	}
	return &highest, len(unique), contiguous, gapCount > 0, gapCount
}

type publicationCoverage struct {
	selected   int
	hasHistory bool
}

// Publication is per chapter. A legacy version status or completion of a
// translation job cannot make a version readable. Count current choices for
// this exact language, edition and source against the current original.
func (s *Service) selectedChapters(ctx context.Context, edition string, versions []library.TranslationVersion) (map[string]publicationCoverage, error) {
	// One snapshot for the bounded candidate list. Two concurrent changes
	// cannot make two different versions current for the same chapter.
	args := []any{edition}
	for _, v := range versions {
		args = append(args, v.ID)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(versions)), ",")
	rows, err := s.db.DB().QueryContext(ctx, `SELECT v.id,EXISTS(SELECT 1 FROM chapter_publications prior WHERE prior.source_id=v.source_id AND prior.edition_id=v.edition_id AND prior.language=v.language),
 (SELECT count(*) FROM chapter_publications p
 JOIN content_sources s ON s.id=p.source_id AND s.edition_id=p.edition_id
 JOIN content_chapters c ON c.source_id=s.id AND c.revision_id=s.current_revision AND c.number=p.number AND c.source_sha256=p.source_sha256
 WHERE p.edition_id=v.edition_id AND p.version_id=v.id
 AND NOT EXISTS(SELECT 1 FROM chapter_publications newer WHERE newer.edition_id=p.edition_id
 AND newer.source_id=p.source_id AND newer.chapter_key=p.chapter_key AND newer.language=p.language AND newer.seq>p.seq)
 ) FROM translation_versions v WHERE v.edition_id=? AND v.id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]publicationCoverage, len(versions))
	for rows.Next() {
		var id string
		var n publicationCoverage
		if err := rows.Scan(&id, &n.hasHistory, &n.selected); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}
