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
	// ErrTranslationNotFound reports an unknown translation version.
	ErrTranslationNotFound = errors.New("library: translation version not found")
	// ErrTranslationConflict reports an illegal translation lifecycle write.
	ErrTranslationConflict = errors.New("library: translation conflict")
	// ErrDownloadJobNotFound reports an unknown download job.
	ErrDownloadJobNotFound = errors.New("library: download job not found")
	// ErrDownloadJobConflict reports a duplicate or invalid result.
	ErrDownloadJobConflict = errors.New("library: download job conflict")
)
