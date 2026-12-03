package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/runtime"
)

func init() {
	runtime.RegisterCommand("library", runLibrary)
}

// runLibrary exposes read-only content-inventory inspection. The only
// subcommand in this milestone is `reconcile --dry-run`, which reports
// filesystem/database inconsistencies without adopting or repairing state.
func runLibrary(args []string, out io.Writer) error {
	if len(args) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: missing subcommand (expected reconcile or import)")}
	}
	subcommand := args[0]
	if subcommand != "reconcile" && subcommand != "import" {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: unknown subcommand %q", args[0])}
	}
	var stateDir, libraryRoot, name, provider, sourceID, language, title string
	var dryRun bool
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--state-dir", "--library-root", "--name", "--source", "--language", "--title":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: %s requires a value", args[i])}
			}
			i++
			switch args[i-1] {
			case "--state-dir":
				stateDir = args[i]
			case "--library-root":
				libraryRoot = args[i]
			case "--name":
				name = args[i]
			case "--source":
				provider, sourceID, _ = strings.Cut(args[i], "/")
			case "--language":
				language = args[i]
			case "--title":
				title = args[i]
			}
		case "--dry-run":
			dryRun = true
		case "--apply":
			dryRun = false
		default:
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: unknown argument %q", args[i])}
		}
	}
	cfg, err := config.Resolve(config.Options{StateDir: stateDir, LibraryRoot: libraryRoot})
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	if cfg.LibraryRoot == "" {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: --library-root or MEDIA_CORE_LIBRARY_ROOT is required")}
	}
	db, err := runtime.OpenDatabase(cfg)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	defer db.Close()
	store, err := library.New(db.DB(), cfg.LibraryRoot)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	if subcommand == "import" {
		if name == "" || provider == "" || sourceID == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import requires --name and --source <provider>/<id>")}
		}
		if language == "" || title == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import requires --language and --title")}
		}
		result, err := store.ImportInbox(context.Background(), library.InboxImportRequest{
			Name: name, Provider: provider, SourceID: sourceID,
			Language: language, Title: title, DryRun: dryRun,
		})
		if err != nil {
			return writeEnvelope(out, result, libraryImportError(err))
		}
		return writeEnvelope(out, result, nil)
	}
	report, err := store.Reconcile(context.Background())
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	return writeEnvelope(out, report, nil)
}

func libraryImportError(err error) *app.AppError {
	switch {
	case errors.Is(err, library.ErrUnsafePath):
		return app.NewAppError(app.ErrUnsafePath, err.Error())
	case errors.Is(err, library.ErrInvalidInput), errors.Is(err, library.ErrEditionNotFound):
		return app.NewAppError(app.ErrInvalidArgument, err.Error())
	case errors.Is(err, library.ErrRevisionConflict):
		return app.NewAppError(app.ErrRevisionConflict, err.Error())
	default:
		return app.NewAppError(app.ErrStorageError, err.Error())
	}
}
