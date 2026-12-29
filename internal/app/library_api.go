package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// LibrarySourceView is one bound source with its current inventory and
// revision summary, without chapter bodies.
type LibrarySourceView struct {
	Source           library.Source            `json:"source"`
	CurrentInventory *library.Inventory        `json:"current_inventory,omitempty"`
	Revisions        []library.RevisionSummary `json:"revisions"`
}

// LibraryEditionContent is an edition with its content sources, translation
// versions and aggregate translation progress.
type LibraryEditionContent struct {
	Edition             EditionView                  `json:"edition"`
	Sources             []LibrarySourceView          `json:"sources"`
	Translations        []library.TranslationVersion `json:"translations"`
	TranslationProgress library.TranslationProgress  `json:"translation_progress"`
}

// LibraryWorkContent is a work with content summaries for each edition.
type LibraryWorkContent struct {
	Work     WorkView                `json:"work"`
	Editions []LibraryEditionContent `json:"editions"`
}

// BindSourceRequest binds one external source identity to an edition.
type BindSourceRequest struct {
	Provider  string `json:"provider"`
	SourceID  string `json:"source_id"`
	EditionID string `json:"edition_id"`
	Language  string `json:"language"`
	Title     string `json:"title"`
}

// PublishChapter is one source chapter supplied inline.
type PublishChapter struct {
	Number       int    `json:"number"`
	Filename     string `json:"filename"`
	SourceSHA256 string `json:"source_sha256"`
	Title        string `json:"title"`
	Text         string `json:"text"`
}

// PublishProvenance describes where a revision came from.
type PublishProvenance struct {
	RequestSHA256   string   `json:"request_sha256"`
	Downloader      string   `json:"downloader"`
	SourceURL       string   `json:"source_url"`
	FetchedAt       string   `json:"fetched_at"`
	ReleaseEventIDs []string `json:"release_event_ids"`
	Publisher       string   `json:"publisher"`
}

// PublishRevisionRequest publishes one immutable source revision. An optional
// expected_current_revision pins the compare-and-swap base; an optional
// inventory_sha256 is verified against the canonical chapter inventory.
type PublishRevisionRequest struct {
	Provider                string            `json:"provider"`
	SourceID                string            `json:"source_id"`
	Language                string            `json:"language"`
	Title                   string            `json:"title"`
	ExpectedCurrentRevision *string           `json:"expected_current_revision"`
	InventorySHA256         string            `json:"inventory_sha256"`
	Chapters                []PublishChapter  `json:"chapters"`
	Provenance              PublishProvenance `json:"provenance"`
}

// CreateTranslationRequest starts one translation version.
type CreateTranslationRequest struct {
	EditionID       string `json:"edition_id"`
	Language        string `json:"language"`
	SourceID        string `json:"source_id"`
	SourceRevision  string `json:"source_revision"`
	TranslatorRunID string `json:"translator_run_id"`
}

// PutTranslationChapterRequest writes one translated chapter.
type PutTranslationChapterRequest struct {
	Number       int    `json:"number"`
	SourceSHA256 string `json:"source_sha256"`
	Text         string `json:"text"`
}

// CreateDownloadJobRequest is one typed acquisition request. Refresh chapters
// are fetched again because the producer reported a change; removed chapters
// are omitted from the next publication.
type CreateDownloadJobRequest struct {
	Provider        string `json:"provider"`
	SourceID        string `json:"source_id"`
	MissingChapters []int  `json:"missing_chapters"`
	RefreshChapters []int  `json:"refresh_chapters"`
	RemoveChapters  []int  `json:"remove_chapters"`
	Trigger         string `json:"trigger"`
	MaxAttempts     int    `json:"max_attempts"`
}

// AcquisitionPolicyRequest sets one per-source manual/automatic policy.
type AcquisitionPolicyRequest struct {
	Provider string `json:"provider"`
	SourceID string `json:"source_id"`
	Mode     string `json:"mode"`
	Enabled  *bool  `json:"enabled"`
}

// DownloadChapterInput is one chapter supplied in a downloader result.
type DownloadChapterInput struct {
	Number       int    `json:"number"`
	Filename     string `json:"filename"`
	SourceSHA256 string `json:"source_sha256"`
	Text         string `json:"text"`
}

// SubmitDownloadResultRequest is one downloader completion manifest.
type SubmitDownloadResultRequest struct {
	Status   string                 `json:"status"`
	Error    string                 `json:"error"`
	Chapters []DownloadChapterInput `json:"chapters"`
}

func (s *Service) libraryStore() (*library.Store, error) {
	if s.libraryRoot == "" {
		return nil, NewAppError(ErrConfigError, "the content library is not configured")
	}
	st, err := s.libraryMount.NewStore(s.db.DB(), s.libraryRoot)
	if err != nil {
		return nil, mapLibraryError(err)
	}
	return st, nil
}

func (s *Service) libraryReadStore() (*library.Store, error) {
	if s.libraryRoot == "" {
		return nil, NewAppError(ErrConfigError, "the content library is not configured")
	}
	st, err := s.libraryMount.OpenExisting(s.db.DB(), s.libraryRoot)
	if err != nil {
		return nil, mapLibraryError(err)
	}
	return st, nil
}

// mapLibraryError maps a library failure to a stable application error. Unsafe
// paths are reported without echoing the caller's input.
func mapLibraryError(err error) *AppError {
	switch {
	case errors.Is(err, library.ErrMountUnavailable):
		return NewAppError(ErrStorageError, "content storage unavailable")
	case errors.Is(err, library.ErrUnsafePath):
		return NewAppError(ErrUnsafePath, "the request names an unsafe path or identity")
	case errors.Is(err, library.ErrRevisionConflict):
		return NewAppError(ErrRevisionConflict, "the source revision changed; reload before retrying")
	case errors.Is(err, library.ErrNotReady):
		return NewAppError(ErrNotReady, "the version or revision is not ready")
	case errors.Is(err, library.ErrInvalidInput):
		return NewAppError(ErrInvalidArgument, err.Error())
	case errors.Is(err, library.ErrEditionNotFound):
		return NewAppError(ErrNotFound, "the requested edition was not found")
	case errors.Is(err, library.ErrSourceConflict):
		return NewAppError(ErrConflict, err.Error())
	case errors.Is(err, library.ErrSourceNotFound),
		errors.Is(err, library.ErrRevisionNotFound),
		errors.Is(err, library.ErrTranslationNotFound),
		errors.Is(err, library.ErrDownloadJobNotFound):
		return NewAppError(ErrNotFound, "the requested content was not found")
	case errors.Is(err, library.ErrTranslationConflict),
		errors.Is(err, library.ErrDownloadJobConflict):
		return NewAppError(ErrConflict, err.Error())
	default:
		return NewAppError(ErrStorageError, "library operation failed")
	}
}

// BindLibrarySource explicitly binds a source identity to an edition.
func (s *Service) BindLibrarySource(ctx context.Context, req BindSourceRequest) (library.Source, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.Source{}, err
	}
	src, err := st.BindSource(ctx, strings.TrimSpace(req.Provider), strings.TrimSpace(req.SourceID), req.EditionID, req.Language, req.Title)
	if err != nil {
		return library.Source{}, mapLibraryError(err)
	}
	return src, nil
}

// PublishLibraryRevision validates and atomically publishes a source revision.
func (s *Service) PublishLibraryRevision(ctx context.Context, req PublishRevisionRequest) (library.PublishResult, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.PublishResult{}, err
	}
	if len(req.Chapters) == 0 {
		return library.PublishResult{}, NewAppError(ErrInvalidArgument, "at least one chapter is required")
	}
	seen := map[int]bool{}
	chapters := make([]library.InputChapter, 0, len(req.Chapters))
	identity := make([]library.Chapter, 0, len(req.Chapters))
	for _, chapter := range req.Chapters {
		if chapter.Number < 1 || seen[chapter.Number] {
			return library.PublishResult{}, NewAppError(ErrInvalidArgument, "chapter numbers must be positive and unique")
		}
		seen[chapter.Number] = true
		if len(chapter.Text) == 0 {
			return library.PublishResult{}, NewAppError(ErrInvalidArgument, fmt.Sprintf("chapter %d is empty", chapter.Number))
		}
		hash := library.SHA256([]byte(chapter.Text))
		if chapter.SourceSHA256 != "" && chapter.SourceSHA256 != hash {
			return library.PublishResult{}, NewAppError(ErrRevisionConflict, fmt.Sprintf("chapter %d source hash does not match its text", chapter.Number))
		}
		filename := chapter.Filename
		if filename == "" {
			filename = library.CanonicalFileName(chapter.Number)
		}
		if filename != library.CanonicalFileName(chapter.Number) {
			return library.PublishResult{}, NewAppError(ErrInvalidArgument, "chapter filename must be canonical")
		}
		chapters = append(chapters, library.InputChapter{Number: chapter.Number, Title: chapter.Title, Text: []byte(chapter.Text)})
		identity = append(identity, library.Chapter{Number: chapter.Number, Filename: filename, SourceSHA256: hash})
	}
	sort.Slice(identity, func(i, j int) bool { return identity[i].Number < identity[j].Number })
	digest, err := library.InventoryDigest(identity)
	if err != nil {
		return library.PublishResult{}, NewAppError(ErrStorageError, "could not compute the inventory hash")
	}
	if req.InventorySHA256 != "" && req.InventorySHA256 != digest {
		return library.PublishResult{}, NewAppError(ErrRevisionConflict, "the supplied inventory hash does not match the chapters")
	}
	res, err := st.PublishRevision(ctx, library.PublishRequest{
		Provider: req.Provider, SourceID: req.SourceID, Language: req.Language, Title: req.Title,
		Chapters:         chapters,
		ExpectedRevision: req.ExpectedCurrentRevision,
		Provenance: library.Provenance{
			RequestSHA256:   req.Provenance.RequestSHA256,
			Downloader:      req.Provenance.Downloader,
			SourceURL:       req.Provenance.SourceURL,
			FetchedAt:       req.Provenance.FetchedAt,
			ReleaseEventIDs: req.Provenance.ReleaseEventIDs,
			Publisher:       req.Provenance.Publisher,
		},
	})
	if err != nil {
		return library.PublishResult{}, mapLibraryError(err)
	}
	return res, nil
}

// LibrarySource returns one source with its current inventory and revisions.
func (s *Service) LibrarySource(ctx context.Context, provider, sourceID string) (LibrarySourceView, error) {
	st, err := s.libraryReadStore()
	if err != nil {
		return LibrarySourceView{}, err
	}
	src, err := st.Source(ctx, provider, sourceID)
	if err != nil {
		return LibrarySourceView{}, mapLibraryError(err)
	}
	view := LibrarySourceView{Source: src, Revisions: []library.RevisionSummary{}}
	if src.CurrentRevision != "" {
		inv, err := st.GetInventory(ctx, provider, sourceID, src.CurrentRevision)
		if err != nil {
			return LibrarySourceView{}, mapLibraryError(err)
		}
		view.CurrentInventory = &inv
	}
	revisions, err := st.ListSourceRevisions(ctx, provider, sourceID)
	if err != nil {
		return LibrarySourceView{}, mapLibraryError(err)
	}
	view.Revisions = revisions
	return view, nil
}

// LibrarySourceRevisions lists a source's revisions.
func (s *Service) LibrarySourceRevisions(ctx context.Context, provider, sourceID string) ([]library.RevisionSummary, error) {
	st, err := s.libraryStore()
	if err != nil {
		return nil, err
	}
	revisions, err := st.ListSourceRevisions(ctx, provider, sourceID)
	if err != nil {
		return nil, mapLibraryError(err)
	}
	return revisions, nil
}

// ReadLibrarySourceChapter returns verified source chapter bytes.
func (s *Service) ReadLibrarySourceChapter(ctx context.Context, provider, sourceID, revision string, number int) ([]byte, library.Chapter, error) {
	st, err := s.libraryStore()
	if err != nil {
		return nil, library.Chapter{}, err
	}
	data, chapter, err := st.ReadChapter(ctx, provider, sourceID, revision, number)
	if err != nil {
		return nil, library.Chapter{}, mapLibraryError(err)
	}
	return data, chapter, nil
}

// LibraryWork returns a work with content summaries for each edition.
func (s *Service) LibraryWork(ctx context.Context, workID string) (LibraryWorkContent, error) {
	work, err := s.GetWork(ctx, workID)
	if err != nil {
		return LibraryWorkContent{}, err
	}
	out := LibraryWorkContent{Work: work, Editions: []LibraryEditionContent{}}
	for _, summary := range work.Editions {
		edition, err := s.LibraryEdition(ctx, summary.ID)
		if err != nil {
			return LibraryWorkContent{}, err
		}
		out.Editions = append(out.Editions, edition)
	}
	return out, nil
}

// LibraryEdition returns an edition with its sources and translations.
func (s *Service) LibraryEdition(ctx context.Context, editionID string) (LibraryEditionContent, error) {
	edition, err := s.GetEdition(ctx, editionID)
	if err != nil {
		return LibraryEditionContent{}, err
	}
	st, err := s.libraryReadStore()
	if err != nil {
		return LibraryEditionContent{}, err
	}
	sources, err := st.SourcesForEdition(ctx, editionID)
	if err != nil {
		return LibraryEditionContent{}, mapLibraryError(err)
	}
	out := LibraryEditionContent{
		Edition:      edition,
		Sources:      []LibrarySourceView{},
		Translations: []library.TranslationVersion{},
	}
	for _, src := range sources {
		view := LibrarySourceView{Source: src, Revisions: []library.RevisionSummary{}}
		if src.CurrentRevision != "" {
			inv, err := st.GetInventory(ctx, src.Identity.Provider, src.Identity.ID, src.CurrentRevision)
			if err != nil {
				return LibraryEditionContent{}, mapLibraryError(err)
			}
			view.CurrentInventory = &inv
		}
		revisions, err := st.ListSourceRevisions(ctx, src.Identity.Provider, src.Identity.ID)
		if err != nil {
			return LibraryEditionContent{}, mapLibraryError(err)
		}
		view.Revisions = revisions
		out.Sources = append(out.Sources, view)
	}
	translations, err := st.ListTranslationVersions(ctx, editionID)
	if err != nil {
		return LibraryEditionContent{}, mapLibraryError(err)
	}
	out.Translations = translations
	progress, err := st.EditionTranslationProgress(ctx, editionID)
	if err != nil {
		return LibraryEditionContent{}, mapLibraryError(err)
	}
	out.TranslationProgress = progress
	return out, nil
}

// LibraryTranslations lists an edition's translation versions.
func (s *Service) LibraryTranslations(ctx context.Context, editionID string) ([]library.TranslationVersion, error) {
	st, err := s.libraryReadStore()
	if err != nil {
		return nil, err
	}
	versions, err := st.ListTranslationVersions(ctx, editionID)
	if err != nil {
		return nil, mapLibraryError(err)
	}
	return versions, nil
}

// LibraryTranslation returns one version with chapters and progress.
func (s *Service) LibraryTranslation(ctx context.Context, editionID, versionID string) (library.TranslationDetail, error) {
	st, err := s.libraryReadStore()
	if err != nil {
		return library.TranslationDetail{}, err
	}
	detail, err := st.GetTranslation(ctx, editionID, versionID)
	if err != nil {
		return library.TranslationDetail{}, mapLibraryError(err)
	}
	return detail, nil
}

// ReadLibraryTranslationChapter returns verified translated bytes.
func (s *Service) ReadLibraryTranslationChapter(ctx context.Context, editionID, versionID string, number int) ([]byte, library.TranslationChapter, error) {
	st, err := s.libraryStore()
	if err != nil {
		return nil, library.TranslationChapter{}, err
	}
	data, chapter, err := st.ReadTranslationChapter(ctx, editionID, versionID, number)
	if err != nil {
		return nil, library.TranslationChapter{}, mapLibraryError(err)
	}
	return data, chapter, nil
}

// LibraryTranslationProgress returns an edition's aggregate progress.
func (s *Service) LibraryTranslationProgress(ctx context.Context, editionID string) (library.TranslationProgress, error) {
	st, err := s.libraryReadStore()
	if err != nil {
		return library.TranslationProgress{}, err
	}
	progress, err := st.EditionTranslationProgress(ctx, editionID)
	if err != nil {
		return library.TranslationProgress{}, mapLibraryError(err)
	}
	return progress, nil
}

// CreateLibraryTranslation creates one draft translation version.
func (s *Service) CreateLibraryTranslation(ctx context.Context, req CreateTranslationRequest) (library.TranslationVersion, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.TranslationVersion{}, err
	}
	v, err := st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{
		EditionID: req.EditionID, Language: req.Language, SourceID: req.SourceID,
		SourceRevision: req.SourceRevision, TranslatorRunID: req.TranslatorRunID,
	})
	if err != nil {
		return library.TranslationVersion{}, mapLibraryError(err)
	}
	return v, nil
}

// PutLibraryTranslationChapter writes one translated chapter.
func (s *Service) PutLibraryTranslationChapter(ctx context.Context, editionID, versionID string, req PutTranslationChapterRequest) (library.TranslationChapter, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.TranslationChapter{}, err
	}
	detail, err := st.GetTranslation(ctx, editionID, versionID)
	if err != nil {
		return library.TranslationChapter{}, mapLibraryError(err)
	}
	if detail.EditionID != editionID {
		return library.TranslationChapter{}, NewAppError(ErrNotFound, "the requested content was not found")
	}
	chapter, err := st.PutTranslationChapter(ctx, versionID, req.Number, []byte(req.Text), req.SourceSHA256)
	if err != nil {
		return library.TranslationChapter{}, mapLibraryError(err)
	}
	return chapter, nil
}

// FinalizeLibraryTranslation finalizes one translation version.
func (s *Service) FinalizeLibraryTranslation(ctx context.Context, editionID, versionID string) (library.TranslationVersion, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.TranslationVersion{}, err
	}
	v, err := st.FinalizeTranslationVersion(ctx, editionID, versionID)
	if err != nil {
		return library.TranslationVersion{}, mapLibraryError(err)
	}
	return v, nil
}

// CreateLibraryDownloadJob creates one typed acquisition job.
func (s *Service) CreateLibraryDownloadJob(ctx context.Context, req CreateDownloadJobRequest, requestedBy string) (library.DownloadJob, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.DownloadJob{}, err
	}
	job, err := st.CreateAcquisitionJob(ctx, library.DownloadJobInput{
		Provider: req.Provider, SourceID: req.SourceID, MissingChapters: req.MissingChapters,
		RefreshChapters: req.RefreshChapters, RemoveChapters: req.RemoveChapters,
		RequestedBy: requestedBy, Trigger: req.Trigger, MaxAttempts: req.MaxAttempts,
	})
	if err != nil {
		return library.DownloadJob{}, mapLibraryError(err)
	}
	return job, nil
}

// SetAcquisitionPolicy stores one explicit source policy.
func (s *Service) SetAcquisitionPolicy(ctx context.Context, req AcquisitionPolicyRequest) (library.AcquisitionPolicy, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.AcquisitionPolicy{}, err
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	policy, err := st.SetAcquisitionPolicy(ctx, req.Provider, req.SourceID, req.Mode, enabled)
	if err != nil {
		return library.AcquisitionPolicy{}, mapLibraryError(err)
	}
	return policy, nil
}

// GetAcquisitionPolicy reads one source policy or the default manual policy.
func (s *Service) GetAcquisitionPolicy(ctx context.Context, provider, sourceID string) (library.AcquisitionPolicy, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.AcquisitionPolicy{}, err
	}
	policy, err := st.GetAcquisitionPolicy(ctx, provider, sourceID)
	if err != nil {
		return library.AcquisitionPolicy{}, mapLibraryError(err)
	}
	return policy, nil
}

func (s *Service) requireAcquisitionEngine() (*acquisition.Engine, error) {
	if s.acquisition == nil {
		return nil, NewAppError(ErrConfigError, "the acquisition engine is not configured")
	}
	if err := s.libraryMount.Check(); err != nil {
		return nil, mapLibraryError(err)
	}
	return s.acquisition, nil
}

// RecoverAcquisitions recovers expired source runs.
func (s *Service) RecoverAcquisitions(ctx context.Context) (int, error) {
	engine, err := s.requireAcquisitionEngine()
	if err != nil {
		return 0, err
	}
	n, err := engine.Recover(ctx)
	if err != nil {
		return 0, mapLibraryError(err)
	}
	return n, nil
}

// RunLibraryDownloadJob executes one queued job through the fixed adapter.
func (s *Service) RunLibraryDownloadJob(ctx context.Context, jobID string) (acquisition.RunResult, error) {
	engine, err := s.requireAcquisitionEngine()
	if err != nil {
		return acquisition.RunResult{}, err
	}
	result, err := engine.RunJob(ctx, jobID)
	if err != nil {
		return acquisition.RunResult{}, mapAcquisitionError(err)
	}
	return result, nil
}

// RunQueuedAcquisitions executes queued jobs up to a bound.
func (s *Service) RunQueuedAcquisitions(ctx context.Context, limit int) ([]acquisition.RunResult, error) {
	engine, err := s.requireAcquisitionEngine()
	if err != nil {
		return nil, err
	}
	results, err := engine.RunQueued(ctx, limit)
	if err != nil {
		return results, mapAcquisitionError(err)
	}
	return results, nil
}

// UploadLibraryDownloadChapter stages one bounded remote chapter upload.
func (s *Service) UploadLibraryDownloadChapter(ctx context.Context, jobID string, number int, data []byte, expectedSHA string) (string, error) {
	engine, err := s.requireAcquisitionEngine()
	if err != nil {
		return "", err
	}
	hash, err := engine.UploadChapter(ctx, jobID, number, data, expectedSHA)
	if err != nil {
		return "", mapAcquisitionError(err)
	}
	return hash, nil
}

// CompleteLibraryDownloadJob validates a bounded manifest and publishes the
// merged revision from previously uploaded chapters.
func (s *Service) CompleteLibraryDownloadJob(ctx context.Context, jobID string, manifest acquisition.CompletionManifest) (acquisition.RunResult, error) {
	engine, err := s.requireAcquisitionEngine()
	if err != nil {
		return acquisition.RunResult{}, err
	}
	result, err := engine.CompleteStagedJob(ctx, jobID, manifest)
	if err != nil {
		return acquisition.RunResult{}, mapAcquisitionError(err)
	}
	return result, nil
}

func mapAcquisitionError(err error) error {
	var completion *acquisition.CompletionError
	switch {
	case errors.Is(err, acquisition.ErrDownloaderUnavailable):
		return NewAppError(ErrNotReady, "Narou downloader is not configured")
	case errors.Is(err, acquisition.ErrTextPermission):
		return NewAppError(ErrNotReady, "Narou text permission is unavailable for this source")
	case errors.As(err, &completion):
		return NewAppError(ErrInvalidArgument, completion.Error())
	case errors.Is(err, library.ErrJobBusy):
		return NewAppError(ErrConflict, "an acquisition is already running for this source")
	case errors.Is(err, library.ErrJobExhausted):
		return NewAppError(ErrConflict, "the acquisition attempt bound is exhausted")
	case errors.Is(err, library.ErrRunStale):
		return NewAppError(ErrConflict, "the acquisition run is stale")
	default:
		return mapLibraryError(err)
	}
}

// LibraryDownloadJob returns one job.
func (s *Service) LibraryDownloadJob(ctx context.Context, id string) (library.DownloadJob, error) {
	st, err := s.libraryReadStore()
	if err != nil {
		return library.DownloadJob{}, err
	}
	job, err := st.GetDownloadJob(ctx, id)
	if err != nil {
		return library.DownloadJob{}, mapLibraryError(err)
	}
	return job, nil
}

// SubmitLibraryDownloadResult validates and stores one downloader result.
func (s *Service) SubmitLibraryDownloadResult(ctx context.Context, id string, req SubmitDownloadResultRequest) (library.DownloadJob, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.DownloadJob{}, err
	}
	chapters := make([]library.DownloadChapterInput, 0, len(req.Chapters))
	for _, chapter := range req.Chapters {
		chapters = append(chapters, library.DownloadChapterInput{
			Number: chapter.Number, Filename: chapter.Filename,
			SourceSHA256: chapter.SourceSHA256, Text: []byte(chapter.Text),
		})
	}
	job, err := st.SubmitDownloadJobResult(ctx, id, library.DownloadJobResultInput{
		Status: req.Status, Error: req.Error, Chapters: chapters,
	})
	if err != nil {
		return library.DownloadJob{}, mapLibraryError(err)
	}
	return job, nil
}

// CreateAPIKey creates one scoped machine credential.
func (s *Service) CreateAPIKey(ctx context.Context, name string, scopes []string) (store.APIKeySecret, error) {
	secret, err := s.db.CreateAPIKey(ctx, name, scopes)
	if err != nil {
		if errors.Is(err, store.ErrInvalidScope) {
			return store.APIKeySecret{}, NewAppError(ErrInvalidArgument, err.Error())
		}
		return store.APIKeySecret{}, NewAppError(ErrStorageError, "could not create the api key")
	}
	return secret, nil
}

// ListAPIKeys lists machine credentials.
func (s *Service) ListAPIKeys(ctx context.Context) ([]store.APIKey, error) {
	keys, err := s.db.ListAPIKeys(ctx)
	if err != nil {
		return nil, NewAppError(ErrStorageError, "could not list api keys")
	}
	return keys, nil
}

// RevokeAPIKey revokes one credential.
func (s *Service) RevokeAPIKey(ctx context.Context, id string) (store.APIKey, error) {
	key, err := s.db.RevokeAPIKey(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrAPIKeyNotFound) {
			return store.APIKey{}, NewAppError(ErrNotFound, "api key not found")
		}
		return store.APIKey{}, NewAppError(ErrStorageError, "could not revoke the api key")
	}
	return key, nil
}

// AuthenticateAPIKey resolves a bearer token.
func (s *Service) AuthenticateAPIKey(ctx context.Context, token string) (*store.APIKey, error) {
	key, err := s.db.AuthenticateAPIKey(ctx, token)
	if err != nil {
		return nil, NewAppError(ErrStorageError, "could not verify the api key")
	}
	return key, nil
}

// RecordAPIAudit appends one Library API audit row.
func (s *Service) RecordAPIAudit(ctx context.Context, in store.APIAuditInput) error {
	return s.db.RecordAPIAudit(ctx, in)
}
