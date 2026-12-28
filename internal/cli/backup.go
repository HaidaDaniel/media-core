package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/runtime"
)

func init() {
	runtime.RegisterCommand("backup", runBackup)
}

const backupUsage = "usage: media-core backup create [--dest <dir>] [--name <n>] [--force] [--with-library [--library-root <dir>]]"

// backupArgs is one snapshot archive creation request.
type backupArgs struct {
	libCommand
	dest   string
	name   string
	force  bool
	paired bool
	root   string
}

func parseBackupArgs(args []string) (*backupArgs, error) {
	a := &backupArgs{}
	rest, err := a.parseCommon(args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || rest[0] != "create" {
		return nil, fmt.Errorf("media-core backup: %s", backupUsage)
	}
	for i := 1; i < len(rest); i++ {
		needValue := func() (string, error) {
			if i+1 >= len(rest) {
				return "", fmt.Errorf("media-core backup: %s requires a value", rest[i])
			}
			i++
			return rest[i], nil
		}
		switch rest[i] {
		case "--dest":
			v, err := needValue()
			if err != nil {
				return nil, err
			}
			a.dest = v
		case "--name":
			v, err := needValue()
			if err != nil {
				return nil, err
			}
			a.name = v
		case "--with-library":
			a.paired = true
		case "--library-root":
			v, err := needValue()
			if err != nil {
				return nil, err
			}
			if v == "" {
				return nil, fmt.Errorf("media-core backup: empty --library-root")
			}
			a.root = v
		case "--force":
			a.force = true
		default:
			return nil, fmt.Errorf("media-core backup: unknown argument %q", rest[i])
		}
	}
	if a.dest == "" {
		return nil, fmt.Errorf("media-core backup: --dest is required; %s", backupUsage)
	}
	if a.root != "" && !a.paired {
		return nil, fmt.Errorf("media-core backup: --library-root requires --with-library")
	}
	return a, nil
}

// runBackup publishes one consistent snapshot archive of the state
// database and prints the archive envelope.
func runBackup(args []string, out io.Writer) error {
	a, err := parseBackupArgs(args)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	if a.paired {
		// Opening the ordinary service here would take a shared lock against ourselves.
		cfg, err := config.Resolve(config.Options{StateDir: a.stateDir, LibraryRoot: a.root})
		if err != nil {
			return libExitError(err)
		}
		if cfg.LibraryRoot == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core backup: --with-library requires --library-root or MEDIA_CORE_LIBRARY_ROOT")}
		}
		payload, err := app.CreatePairedBackup(context.Background(), cfg.StateDir, cfg.LibraryRoot, app.BackupRequest{LibraryIdentity: cfg.LibraryIdentity, DestDir: a.dest, Name: a.name, Overwrite: a.force})
		if err != nil {
			return writeEnvelope(out, nil, libTyped(err))
		}
		return writeEnvelope(out, payload, nil)
	}
	svc, db, err := a.service()
	if err != nil {
		return libExitError(err)
	}
	defer db.Close()
	payload, err := svc.CreateBackup(context.Background(), app.BackupRequest{
		DestDir:   a.dest,
		Name:      a.name,
		Overwrite: a.force,
	})
	if err != nil {
		return writeEnvelope(out, nil, libTyped(err))
	}
	return writeEnvelope(out, payload, nil)
}
