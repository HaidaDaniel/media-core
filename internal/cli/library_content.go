package cli

import (
	"github.com/HaidaDaniel/media-core/internal/domain"

	"encoding/json"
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

// runLibrary exposes content-inventory inspection and the manual import
// flow. Subcommands: `reconcile --dry-run` reports filesystem/database
// inconsistencies; `import-preview` inspects one inbox entry (single file
// or canonical directory) without publishing; `import` publishes or
// quarantines one entry; `import-translation` binds an imported external
// translation to a confirmed existing source revision.
func runLibrary(args []string, out io.Writer) error {
	if len(args) == 0 {
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: missing subcommand (expected reconcile, import-preview, import or import-translation)")}
	}
	subcommand := args[0]
	switch subcommand {
	case "reconcile", "import-preview", "import", "import-translation":
	default:
		return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library: unknown subcommand %q", args[0])}
	}
	var stateDir, libraryRoot, name, provider, sourceID, language, title string
	var editionID, sourceRevision string
	var chaptersRaw string
	var dryRun, overrideDuplicates bool
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--state-dir", "--library-root", "--name", "--source", "--language", "--title",
			"--edition", "--revision", "--chapters":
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
			case "--edition":
				editionID = args[i]
			case "--revision":
				sourceRevision = args[i]
			case "--chapters":
				chaptersRaw = args[i]
			}
		case "--dry-run":
			dryRun = true
		case "--apply":
			dryRun = false
		case "--override-duplicates":
			overrideDuplicates = true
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
	mount, err := library.PinMount(cfg.LibraryRoot, cfg.LibraryIdentity)
	if err != nil {
		return &runtime.ExitCodeError{Exit: 1, Err: err}
	}
	defer mount.Close()
	store, err := mount.NewStore(db.DB(), cfg.LibraryRoot)
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	switch subcommand {
	case "import-preview":
		if name == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import-preview requires --name")}
		}
		preview, err := store.PreviewInboxImport(commandContext(), name)
		if err != nil {
			return writeEnvelope(out, preview, libraryImportError(err))
		}
		return writeEnvelope(out, preview, nil)
	case "import-translation":
		if editionID == "" || provider == "" || sourceID == "" || sourceRevision == "" || language == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import-translation requires --edition, --source, --revision and --language")}
		}
		chapters, err := parseTranslationChapters(chaptersRaw)
		if err != nil {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: err}
		}
		version, err := store.ImportExternalTranslation(domain.AsImport(commandContext()), library.ImportExternalTranslationRequest{
			EditionID: editionID, Provider: provider, SourceID: sourceID,
			SourceRevision: sourceRevision, Language: language, Chapters: chapters,
		})
		if err != nil {
			return writeEnvelope(out, version, libraryImportError(err))
		}
		return writeEnvelope(out, version, nil)
	case "import":
		if name == "" || provider == "" || sourceID == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import requires --name and --source <provider>/<id>")}
		}
		if language == "" || title == "" {
			return &runtime.ExitCodeError{Exit: ExitUsage, Err: fmt.Errorf("media-core library import requires --language and --title")}
		}
		result, err := store.ImportInbox(domain.AsImport(commandContext()), library.InboxImportRequest{
			Name: name, Provider: provider, SourceID: sourceID,
			Language: language, Title: title, DryRun: dryRun,
			OverrideDuplicates: overrideDuplicates,
		})
		if err != nil {
			return writeEnvelope(out, result, libraryImportError(err))
		}
		return writeEnvelope(out, result, nil)
	}
	report, err := store.Reconcile(commandContext())
	if err != nil {
		return &runtime.ExitCodeError{Exit: ExitError, Err: err}
	}
	return writeEnvelope(out, report, nil)
}

// parseTranslationChapters reads --chapters as JSON: either a list of
// {number, text} objects or a list of plain strings numbered in order.
func parseTranslationChapters(raw string) ([]library.InputChapter, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("media-core library import-translation requires --chapters")
	}
	var objects []struct {
		Number int    `json:"number"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal([]byte(raw), &objects); err == nil && len(objects) > 0 {
		chapters := make([]library.InputChapter, 0, len(objects))
		for i, o := range objects {
			number := o.Number
			if number < 1 {
				number = i + 1
			}
			chapters = append(chapters, library.InputChapter{Number: number, Text: []byte(o.Text)})
		}
		return chapters, nil
	}
	var texts []string
	if err := json.Unmarshal([]byte(raw), &texts); err != nil {
		return nil, fmt.Errorf("media-core library import-translation: --chapters must be a JSON array of strings or {number, text} objects: %w", err)
	}
	chapters := make([]library.InputChapter, 0, len(texts))
	for i, text := range texts {
		chapters = append(chapters, library.InputChapter{Number: i + 1, Text: []byte(text)})
	}
	return chapters, nil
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
