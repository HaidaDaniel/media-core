package cli

import (
	"context"
	"fmt"
	"io"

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
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: missing subcommand (expected reconcile)")}
	}
	if args[0] != "reconcile" {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: unknown subcommand %q", args[0])}
	}
	var stateDir, libraryRoot string
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--state-dir", "--library-root":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: %s requires a value", args[i])}
			}
			i++
			if args[i-1] == "--state-dir" {
				stateDir = args[i]
			} else {
				libraryRoot = args[i]
			}
		case "--dry-run":
			// reconcile is read-only in this milestone; the flag is explicit.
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
	report, err := store.Reconcile(context.Background())
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	return writeEnvelope(out, report, nil)
}
