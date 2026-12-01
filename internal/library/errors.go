package library

import "errors"

// Typed library errors mapped to stable API codes by the application layer.
var (
	// ErrUnsafePath reports a source identity, revision id, chapter name or
	// root path that could escape the library root or follow a symlink.
	ErrUnsafePath = errors.New("library: unsafe path")
	// ErrRevisionConflict reports a failed compare-and-swap on a source's
	// current revision, or a translation bound to a superseded revision.
	ErrRevisionConflict = errors.New("library: revision conflict")
	// ErrNotReady reports an incomplete or not-yet-finalizable publication.
	ErrNotReady = errors.New("library: not ready")
	// ErrInvalidInput reports a malformed client request that is not a path
	// safety problem (for example a missing language or an empty chapter).
	ErrInvalidInput = errors.New("library: invalid input")
	// ErrEditionNotFound reports a missing catalog edition on explicit binding.
	ErrEditionNotFound = errors.New("library: edition not found")
	// ErrSourceConflict reports a source already bound to another edition.
	ErrSourceConflict = errors.New("library: source conflict")
	// ErrTranslationNotFound reports an unknown translation version.
	ErrTranslationNotFound = errors.New("library: translation version not found")
	// ErrTranslationConflict reports an illegal translation lifecycle write.
	ErrTranslationConflict = errors.New("library: translation conflict")
	// ErrDownloadJobNotFound reports an unknown download job.
	ErrDownloadJobNotFound = errors.New("library: download job not found")
	// ErrDownloadJobConflict reports a duplicate or invalid result.
	ErrDownloadJobConflict = errors.New("library: download job conflict")
	// ErrJobBusy reports an already-running acquisition for the source.
	ErrJobBusy = errors.New("library: acquisition already running")
	// ErrJobExhausted reports a job whose retry bound is spent.
	ErrJobExhausted = errors.New("library: acquisition attempts exhausted")
	// ErrRunStale reports a completion for a run that is no longer running.
	ErrRunStale = errors.New("library: acquisition run is stale")
)
