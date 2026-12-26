package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/runtime"
)

func init() {
	runtime.RegisterCommand("restore", runRestore)
}

const restoreUsage = "usage: media-core restore <archive> [--state-dir <dir>] [--force] | media-core restore <archive> --stage-pair <new-dir>"

// restoreArgs is one archive restore request. The state dir flag selects
// the destination state directory, not a source.
type restoreArgs struct {
	stateDir  string
	stagePair string
	archive   string
	force     bool
}

func parseRestoreArgs(args []string) (*restoreArgs, error) {
	a := &restoreArgs{}
	var rest []string
	var hasStateDir bool
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--stage-pair":
			if a.stagePair != "" || i+1 >= len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "--") {
				return nil, fmt.Errorf("media-core restore: --stage-pair requires one new directory")
			}
			i++
			a.stagePair = args[i]
		case "--state-dir":
			hasStateDir = true
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return nil, fmt.Errorf("media-core restore: --state-dir requires a value")
			}
			i++
			a.stateDir = args[i]
		case "--force":
			a.force = true
		default:
			rest = append(rest, args[i])
		}
	}
	if len(rest) != 1 || (a.stagePair != "" && (a.force || hasStateDir)) {
		return nil, fmt.Errorf("media-core restore: %s", restoreUsage)
	}
	a.archive = rest[0]
	return a, nil
}

// runRestore restores one validated archive into the destination state
// directory and prints the restore envelope. It never opens the
// destination database first: catalog replacement takes an exclusive
// maintenance lock, and paired staging only accepts a new path.
func runRestore(args []string, out io.Writer) error {
	a, err := parseRestoreArgs(args)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	// Offline pairing never selects or opens the configured live state.
	if a.stagePair != "" {
		payload, err := app.StagePair(context.Background(), a.archive, a.stagePair)
		if err != nil {
			return writeEnvelope(out, nil, libTyped(err))
		}
		return writeEnvelope(out, payload, nil)
	}
	cfg, err := config.Resolve(config.Options{StateDir: a.stateDir})
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	payload, err := app.Restore(context.Background(), app.RestoreRequest{
		Archive:  a.archive,
		StateDir: cfg.StateDir,
		Force:    a.force,
	})
	if err != nil {
		return writeEnvelope(out, nil, libTyped(err))
	}
	return writeEnvelope(out, payload, nil)
}
