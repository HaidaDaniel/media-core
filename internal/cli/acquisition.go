package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/HaidaDaniel/media-core/internal/importer"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/runtime"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

func init() {
	runtime.RegisterCommand("acquire", runAcquire)
}

const acquireUsage = "usage: media-core acquire policy <provider>/<source> --mode manual|automatic [--disabled] | policy-show <provider>/<source> | job <job-id> | sync --from <file|-> | tick [--limit N] | run [--job <id>] [--limit N] | recover | baseline <provider>/<source> --count N --yes"

type acquireArgs struct {
	stateDir    string
	libraryRoot string
	downloader  string
	nodeBin     string
	rest        []string
}

func (a *acquireArgs) parse(args []string) error {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--state-dir", "--library-root", "--downloader", "--node":
			if i+1 >= len(args) {
				return fmt.Errorf("media-core acquire: %s requires a value", args[i])
			}
			i++
			switch args[i-1] {
			case "--state-dir":
				a.stateDir = args[i]
			case "--library-root":
				a.libraryRoot = args[i]
			case "--downloader":
				a.downloader = args[i]
			case "--node":
				a.nodeBin = args[i]
			}
		default:
			a.rest = append(a.rest, args[i])
		}
	}
	return nil
}

func (a *acquireArgs) config() (*config.Config, error) {
	return config.Resolve(config.Options{
		StateDir: a.stateDir, LibraryRoot: a.libraryRoot,
		NarouDownloaderScript: a.downloader, NarouNodeBin: a.nodeBin,
	})
}

func (a *acquireArgs) engine(cfg *config.Config) (*acquisition.Engine, *library.Store, *app.Service, func(), error) {
	if cfg.LibraryRoot == "" {
		return nil, nil, nil, func() {}, fmt.Errorf("media-core acquire: library root is required")
	}
	db, err := runtime.OpenDatabase(cfg)
	if err != nil {
		return nil, nil, nil, func() {}, err
	}
	mount, err := library.PinMount(cfg.LibraryRoot, cfg.LibraryIdentity)
	if err != nil {
		db.Close()
		return nil, nil, nil, func() {}, err
	}
	lib, err := mount.NewStore(db.DB(), cfg.LibraryRoot)
	if err != nil {
		mount.Close()
		db.Close()
		return nil, nil, nil, func() {}, err
	}
	engine := runtime.AcquisitionEngine(cfg, lib)
	return engine, lib, app.NewService(db, app.WithMountedLibrary(cfg.LibraryRoot, mount), app.WithAcquisitionEngine(engine)), func() { mount.Close(); db.Close() }, nil
}

func runAcquire(args []string, out io.Writer) error {
	a := &acquireArgs{}
	if err := a.parse(args); err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	if len(a.rest) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire: missing subcommand; %s", acquireUsage)}
	}
	cfg, err := a.config()
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	engine, lib, svc, cleanup, err := a.engine(cfg)
	if err != nil {
		return libExitError(err)
	}
	defer cleanup()
	ctx := commandContext()
	switch a.rest[0] {
	case "policy":
		return acquirePolicy(ctx, lib, a.rest[1:], out)
	case "policy-show":
		return acquirePolicyShow(ctx, lib, a.rest[1:], out)
	case "job":
		return acquireJob(ctx, lib, a.rest[1:], out)
	case "run":
		return acquireRun(ctx, engine, a.rest[1:], out)
	case "sync":
		return acquireSync(domain.AsImport(ctx), engine, a.rest[1:], out)
	case "tick":
		return acquireTick(domain.AsAutomation(ctx), cfg, engine, svc, a.rest[1:], out)
	case "recover":
		n, err := engine.Recover(ctx)
		if err != nil {
			return writeEnvelope(out, nil, acqTyped(err))
		}
		return writeEnvelope(out, map[string]any{"recovered": n}, nil)
	case "baseline":
		return acquireBaseline(ctx, lib, a.rest[1:], out)
	default:
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire: unknown subcommand %q; %s", a.rest[0], acquireUsage)}
	}
}

func splitSource(value string) (string, string, error) {
	parts := strings.SplitN(value, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("source must be <provider>/<source-id>")
	}
	return parts[0], parts[1], nil
}

func acquirePolicy(ctx context.Context, lib *library.Store, args []string, out io.Writer) error {
	if len(args) < 1 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire policy requires one <provider>/<source>")}
	}
	provider, sourceID, err := splitSource(args[0])
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	mode := library.PolicyManual
	enabled := true
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--mode":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--mode requires a value")}
			}
			i++
			mode = args[i]
		case "--disabled":
			enabled = false
		default:
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("unknown argument %q", args[i])}
		}
	}
	policy, err := lib.SetAcquisitionPolicy(ctx, provider, sourceID, mode, enabled)
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	return writeEnvelope(out, policy, nil)
}

func acquirePolicyShow(ctx context.Context, lib *library.Store, args []string, out io.Writer) error {
	if len(args) != 1 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire policy-show requires one <provider>/<source>")}
	}
	provider, sourceID, err := splitSource(args[0])
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	policy, err := lib.GetAcquisitionPolicy(ctx, provider, sourceID)
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	return writeEnvelope(out, policy, nil)
}

func acquireJob(ctx context.Context, lib *library.Store, args []string, out io.Writer) error {
	if len(args) != 1 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire job requires one job id")}
	}
	job, err := lib.GetDownloadJob(ctx, args[0])
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	runs, err := lib.ListAcquisitionRuns(ctx, args[0])
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	return writeEnvelope(out, map[string]any{"job": job, "runs": runs}, nil)
}

func acquireRun(ctx context.Context, engine *acquisition.Engine, args []string, out io.Writer) error {
	var jobID string
	limit := 100
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--job", "--limit":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("%s requires a value", args[i])}
			}
			i++
			if args[i-1] == "--job" {
				jobID = args[i]
			} else {
				n, err := strconv.Atoi(args[i])
				if err != nil || n < 1 || n > 500 {
					return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--limit must be between 1 and 500")}
				}
				limit = n
			}
		default:
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("unknown argument %q", args[i])}
		}
	}
	if jobID != "" {
		result, err := engine.RunJob(ctx, jobID)
		if err != nil {
			return writeEnvelope(out, nil, acqTyped(err))
		}
		return writeEnvelope(out, result, nil)
	}
	results, err := engine.RunQueued(ctx, limit)
	if err != nil {
		return writeEnvelope(out, results, acqTyped(err))
	}
	return writeEnvelope(out, map[string]any{"runs": results}, nil)
}

func acquireSync(ctx context.Context, engine *acquisition.Engine, args []string, out io.Writer) error {
	from := ""
	for i := 0; i < len(args); i++ {
		if args[i] != "--from" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("unknown argument %q", args[i])}
		}
		if i+1 >= len(args) {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--from requires a value")}
		}
		i++
		from = args[i]
	}
	if from == "" {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire sync requires --from <file|->")}
	}
	var raw []byte
	var err error
	if from == "-" {
		raw, err = io.ReadAll(io.LimitReader(os.Stdin, importer.DefaultEnvelopeBytes+1))
	} else {
		f, openErr := os.Open(from)
		if openErr != nil {
			return &runtime.ExitCodeError{Exit: ExitError, Err: openErr}
		}
		raw, err = io.ReadAll(io.LimitReader(f, importer.DefaultEnvelopeBytes+1))
		_ = f.Close()
	}
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	decoded, err := importer.DecodeBytes(raw, importer.DefaultEnvelopeBytes, importer.DefaultMaxEvents)
	if err != nil {
		return writeEnvelope(out, nil, app.NewAppError(app.ErrInvalidArgument, "event decode: "+err.Error()))
	}
	report, err := engine.SyncEvents(ctx, decoded.Events)
	if err != nil {
		return writeEnvelope(out, report, acqTyped(err))
	}
	return writeEnvelope(out, report, nil)
}

type acquireCursor struct {
	LastEventID string `json:"last_event_id"`
}

func cursorString(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

// readAcquireCursor reads the tick cursor. A missing file is an empty
// cursor. A corrupt or unreadable file resets to an empty cursor and
// reports an observable reset reason instead of failing every later tick:
// a full resync is safe because acquisition_event_state dedupes by event id,
// and the next successful write replaces the corrupt content.
func readAcquireCursor(path string) (acquireCursor, string) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return acquireCursor{}, ""
	}
	if err != nil {
		return acquireCursor{}, fmt.Sprintf("cursor unreadable: %v", err)
	}
	var cursor acquireCursor
	if err := json.Unmarshal(raw, &cursor); err != nil {
		return acquireCursor{}, fmt.Sprintf("cursor invalid: %v", err)
	}
	return cursor, ""
}

func writeAcquireCursor(path string, cursor acquireCursor) error {
	data, err := json.Marshal(cursor)
	if err != nil {
		return err
	}
	// A unique temporary name keeps concurrent ticks from interleaving
	// partial content through one shared .tmp path.
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func eventID(ev importer.Event) string {
	return ev.EventID
}

func acquireTickEvents(ctx context.Context, cfg *config.Config, cursor acquireCursor) ([]importer.Event, string, error) {
	if cfg.AcquireSyncCommand != "" {
		args := []string{"events", "--json", "--after", cursor.LastEventID}
		cmd := exec.CommandContext(ctx, cfg.AcquireSyncCommand, args...)
		raw, err := cmd.Output()
		if err != nil {
			return nil, "", fmt.Errorf("release-watcher events: %w", err)
		}
		decoded, err := importer.DecodeBytes(raw, importer.DefaultEnvelopeBytes, importer.DefaultMaxEvents)
		if err != nil {
			return nil, "", fmt.Errorf("event decode: %w", err)
		}
		return decoded.Events, cursorString(decoded.NextCursor), nil
	}
	f, err := os.Open(cfg.AcquireSyncSource)
	if err != nil {
		return nil, "", err
	}
	raw, err := io.ReadAll(io.LimitReader(f, importer.DefaultEnvelopeBytes+1))
	_ = f.Close()
	if err != nil {
		return nil, "", err
	}
	decoded, err := importer.DecodeBytes(raw, importer.DefaultEnvelopeBytes, importer.DefaultMaxEvents)
	if err != nil {
		return nil, "", fmt.Errorf("event decode: %w", err)
	}
	return decoded.Events, cursorString(decoded.NextCursor), nil
}

func acquireTick(ctx context.Context, cfg *config.Config, engine *acquisition.Engine, svc *app.Service, args []string, out io.Writer) error {
	limit := 100
	for i := 0; i < len(args); i++ {
		if args[i] != "--limit" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("unknown argument %q", args[i])}
		}
		if i+1 >= len(args) {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--limit requires a value")}
		}
		i++
		n, err := strconv.Atoi(args[i])
		if err != nil || n < 1 || n > 500 {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--limit must be between 1 and 500")}
		}
		limit = n
	}
	if cfg.AcquireTickInterval <= 0 {
		return writeEnvelope(out, map[string]any{"tick": "disabled"}, nil)
	}
	if cfg.AcquireSyncMCP {
		client, err := watcher.New(cfg.Watcher)
		if err != nil {
			return writeEnvelope(out, nil, app.NewAppError(app.ErrConfigError, "watcher configuration unavailable"))
		}
		recovered, err := engine.Recover(ctx)
		if err != nil {
			return writeEnvelope(out, nil, acqTyped(err))
		}
		sync, err := svc.ReplayWatches(ctx, client)
		if err != nil {
			return writeEnvelope(out, nil, app.NewAppError(app.ErrStorageError, "watch replay interrupted"))
		}
		drain, err := engine.RunScheduled(ctx, limit)
		if err != nil {
			return writeEnvelope(out, nil, acqTyped(err))
		}
		return writeEnvelope(out, map[string]any{"watches": sync, "recovered": recovered, "runs": drain.Runs, "dispatch": drain.Summary, "completed_at": time.Now().UTC().Format(time.RFC3339)}, nil)
	}
	cursor, cursorReset := readAcquireCursor(cfg.AcquireCursor)
	events, nextCursor, err := acquireTickEvents(ctx, cfg, cursor)
	if err != nil {
		return writeEnvelope(out, nil, app.NewAppError(app.ErrStorageError, err.Error()))
	}
	fresh := events[:0]
	for _, ev := range events {
		if cursor.LastEventID != "" && eventID(ev) == cursor.LastEventID {
			continue
		}
		fresh = append(fresh, ev)
	}
	report, err := engine.PlanEvents(ctx, fresh)
	if err != nil {
		return writeEnvelope(out, report, acqTyped(err))
	}
	recovered, err := engine.Recover(ctx)
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	drain, err := engine.RunScheduled(ctx, limit)
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	if nextCursor == "" && len(events) > 0 {
		nextCursor = eventID(events[len(events)-1])
	}
	if nextCursor != "" {
		if err := writeAcquireCursor(cfg.AcquireCursor, acquireCursor{LastEventID: nextCursor}); err != nil {
			return writeEnvelope(out, nil, app.NewAppError(app.ErrStorageError, err.Error()))
		}
	}
	sum := sha256.Sum256([]byte(nextCursor))
	tick := map[string]any{
		"sync": report, "recovered": recovered, "runs": drain.Runs, "dispatch": drain.Summary,
		"cursor": nextCursor, "cursor_sha256": hex.EncodeToString(sum[:]),
		"completed_at": time.Now().UTC().Format(time.RFC3339),
	}
	if cursorReset != "" {
		tick["cursor_reset"] = cursorReset
	}
	return writeEnvelope(out, tick, nil)
}

func acquireBaseline(ctx context.Context, lib *library.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire baseline requires <provider>/<source> --count N --yes")}
	}
	provider, sourceID, err := splitSource(args[0])
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
	}
	count := 0
	confirmed := false
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--count":
			if i+1 >= len(args) {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--count requires a value")}
			}
			i++
			count, err = strconv.Atoi(args[i])
			if err != nil || count < 1 {
				return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("--count must be a positive integer")}
			}
		case "--yes":
			confirmed = true
		default:
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("unknown argument %q", args[i])}
		}
	}
	if count < 1 || !confirmed {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core acquire baseline requires --count N and --yes")}
	}
	if provider != "narou" {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("baseline chapter ranges are only supported for provider narou")}
	}
	numbers := make([]int, count)
	for i := range numbers {
		numbers[i] = i + 1
	}
	job, err := lib.CreateAcquisitionJob(ctx, library.DownloadJobInput{
		Provider: provider, SourceID: sourceID, MissingChapters: numbers,
		RequestedBy: "operator", Trigger: "baseline", MaxAttempts: 3,
	})
	if err != nil {
		return writeEnvelope(out, nil, acqTyped(err))
	}
	return writeEnvelope(out, job, nil)
}

func acqTyped(err error) *app.AppError {
	var completion *acquisition.CompletionError
	var appErr *app.AppError
	switch {
	case errors.As(err, &appErr):
		return appErr
	case errors.As(err, &completion):
		return app.NewAppError(app.ErrInvalidArgument, completion.Error())
	case errors.Is(err, library.ErrJobBusy):
		return app.NewAppError(app.ErrConflict, "an acquisition is already running for this source")
	case errors.Is(err, library.ErrJobExhausted):
		return app.NewAppError(app.ErrConflict, "the acquisition attempt bound is exhausted")
	case errors.Is(err, library.ErrRunStale):
		return app.NewAppError(app.ErrConflict, "the acquisition run is stale")
	case errors.Is(err, library.ErrUnsafePath):
		return app.NewAppError(app.ErrUnsafePath, "the request names an unsafe path or identity")
	case errors.Is(err, library.ErrRevisionConflict):
		return app.NewAppError(app.ErrRevisionConflict, "the source revision changed; retry the acquisition")
	case errors.Is(err, library.ErrNotReady):
		return app.NewAppError(app.ErrNotReady, err.Error())
	case errors.Is(err, library.ErrSourceNotFound), errors.Is(err, library.ErrDownloadJobNotFound):
		return app.NewAppError(app.ErrNotFound, "the requested content was not found")
	case errors.Is(err, library.ErrInvalidInput), errors.Is(err, library.ErrTranslationConflict), errors.Is(err, library.ErrDownloadJobConflict):
		return app.NewAppError(app.ErrInvalidArgument, err.Error())
	default:
		return app.NewAppError(app.ErrStorageError, "acquisition operation failed")
	}
}
