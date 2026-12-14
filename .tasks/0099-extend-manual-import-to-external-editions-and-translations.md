# Task 0099 - Extend manual import to external editions and translations

State: doing
Owner: opencode-media-completion-20261214
Mode: mvp
Lane: implementation
Scope: library,cli,httpapi,web,store,tests,docs
Risk: high
Parallel: false
Depends on: 0098
Tags: m5,import,epub,pdf,translation

## Goal

Extend the manual ImportInbox so operators can import single-file works (EPUB, PDF, TXT) and external translations as first-class library content: preview, duplicate detection, confirmation, quarantine of rejects, and immutable publication. Imported external translations must bind only to operator-confirmed existing source revisions and be recorded with an origin column that distinguishes machine-generated translations from imported external editions.

## Context files

- AGENTS.md
- docs/project.md
- docs/scope.md
- docs/architecture.md
- docs/task-system.md
- internal/library/inbox.go
- internal/library/translations.go
- internal/store/migrations/0015_library.sql
- internal/store/migrations/0017_translation_version_identity.sql
- internal/app/export.go
- docs/decisions.md

## Files allowed to edit

- docs/progress.md
- .tasks/0099-extend-manual-import-to-external-editions-and-translations.md
- internal/library/inbox.go
- internal/library/inbox_test.go
- internal/library/translations.go
- internal/library/translations_test.go
- internal/library/import_external.go
- internal/library/import_external_test.go
- internal/library/types.go
- internal/store/migrations/0020_import_external_editions.sql
- internal/app/export.go
- internal/app/export_test.go
- internal/httpapi/browser_library.go
- internal/httpapi/browser_library_test.go
- internal/cli/library_content.go
- internal/cli/library_content_test.go
- internal/app/library_import.go
- internal/app/library_import_test.go
- web/src/content/ContentPage.tsx
- web/src/content/contentApi.ts
- web/src/content/content.test.tsx
- go.mod
- go.sum
- docs/decisions.md

## Files forbidden to edit

- .tasks/*.md other than 0099's own task file
- docs/implementation-plan.md
- internal/acquisition/**
- internal/runtime/**
- internal/backup/**
- scripts/check-planning.py

## Steps

1. Inventory current ImportInbox behavior (canonical NNNN.txt directory mode) and translation_versions identity constraints; record findings in the task Notes.
2. Add migration 0020: an origin column (or small origin table) on translation_versions distinguishing `machine` (existing default) from `imported`, plus any import-audit metadata the inbox needs (preview token, quarantine record). Register every new table/column in exportTableRegistry in internal/app/export.go (migration 0020 tables must be exported explicitly, the reason 0095 deferred its audit table).
3. Implement single-file import mode in the inbox alongside (not replacing) the canonical directory mode: staging directory scan, format sniffing (.epub via archive/zip + encoding/xml, .pdf via the chosen extractor, .txt plain), preview extraction (title, author, detected language, chapter/section count estimates), and duplicate detection keyed on normalized title+author with existing library works and with other staged items.
4. Implement confirmation and publication: operator confirms preview -> immutable publication into works/editions/revisions with preserved work/source/edition/version identity; rejects (unparseable, duplicate without override) land in quarantine with a reason, never silently dropped.
5. Implement external-translation binding: an imported external translation attaches only to an operator-confirmed existing source revision (FK on (source_id, source_revision) as migration 0015/0017 establish); never fabricate source alignment; set the new origin to `imported`. Machine-generated translation paths keep `machine`.
6. Expose through the browser-session boundary: httpapi routes and CLI subcommands for stage -> preview -> confirm/quarantine listing; no machine bearer credentials, session cookie flow only, consistent with the existing library browser endpoints.
7. Wire the /content UI affordances this task adds (import panel actions) through web/src/content/* and contentApi.ts; keep published/downloaded/translated/read chapter counts distinct in any new UI state.
8. If PDF text extraction requires a new pure-Go dependency, record it in docs/decisions.md before go.mod changes; otherwise use stdlib only.
9. Write focused regression tests: migration up/down, duplicate detection, quarantine paths, origin column semantics, export registry inclusion, browser-session auth on new routes.

## Acceptance criteria

- Single-file .epub, .pdf and .txt imports reach immutable publication through preview -> confirm with identity preservation; canonical NNNN.txt directory mode behavior is unchanged (existing tests pass untouched).
- Duplicate detection surfaces collisions with the library and with staged items; operator can override or quarantine.
- Rejected imports are listed in quarantine with a machine-readable reason.
- Imported external translations bind only to confirmed existing source revisions and carry origin `imported`; machine translations are distinguishable in queries and exports.
- New tables/columns are covered by exportTableRegistry and pass the app export tests.
- New httpapi routes require the browser session; no bearer-token path added.

## Invariants

- Published content is immutable; corrections are new revisions.
- Imported content never fabricates source alignment or rewrites existing revision history.
- Machine and imported translations remain distinguishable (origin column), and published/downloaded/translated/read counts stay distinct.

## Review questions

- Does any code path let an imported translation attach without a confirmed existing source revision?
- Is canonical directory-mode import provably untouched (no behavioral drift in existing tests)?
- Are all new persisted tables registered for export?
- Do all new routes enforce the browser session without a machine-credential bypass?

## Counterexample searches

- Search for INSERT paths into translation_versions that do not set origin.
- Search for inbox staging writes that bypass quarantine on parse failure.
- Search for new SQL tables missing from exportTableRegistry.

## Verification

- `{"id":"go-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/library/... ./internal/cli/... ./internal/httpapi/... ./internal/app/... ./tests/migrations/..."}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"web-checks","type":"automated","required":true,"environment":"local","profile":"report","command":"pnpm --dir web typecheck && pnpm --dir web test"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/decisions.md: record the PDF extraction dependency decision (only if a dependency is added).
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M5. Extends the manual import path from the M2/M3 canonical chapter-text flow to the M5 external-edition and external-translation requirements.
- Scope expansion (2026-12-14, recorded per the task-scope rule): internal/library/types.go joins the allowed files. TranslationVersion carries the new Origin field surfaced by migration 0020, and the library store types must expose it; the change is additive (one struct field plus its scan) and no consumer semantics change.
- Scope expansion (2026-12-14, recorded per the task-scope rule): internal/app/library_import.go and its test join the allowed files. The browser routes delegate every service call through app.Service (the transport owns only session, Origin and CSRF per ADR-0025), so the new preview/import/external-translation services need a same-package app passthrough; contracts.go itself stays untouched and the passthrough lives in a new file.
- Pre-verification baseline: translation_versions FK (source_id,source_revision) -> content_revisions per migration 0015; identity index with COALESCE(translator_run_id,'') per migration 0017; migrations auto-discover via go:embed migrations/*.sql and schema stands at 0019, so 0020 is free (0095 deferred its audit-table migration and had to defer registration in the explicit exportTableRegistry in internal/app/export.go). EPUB parsing is planned on stdlib archive/zip + encoding/xml.
- Regression tests are to be created by this task; none is claimed to pass today.
- Implementation record (2026-12-14): migration 0020 adds `translation_versions.origin` ('machine'|'imported', default 'machine') and rebuilds the identity index (migration 0017) to include origin, so a machine draft and an imported translation coexist on one revision. No new tables, so exportTableRegistry needs no new entry; exportTableRows uses SELECT * and the origin column exports automatically (pinned by TestExportRegistryCoversSchema). EPUB extraction uses stdlib archive/zip + encoding/xml with zip-bomb bounds; PDF extraction uses github.com/ledongthuc/pdf (ADR-0026, now a direct dependency after go mod tidy).
- Duplicate detection keys on domain.SearchKey(title) against active work_titles joined to non-archived works, plus a bounded scan of other staged inbox entries (txt first line, EPUB metadata title). Imported translation chapters store an empty source_sha256 as the explicit no-source-alignment marker and bypass PutTranslationChapter (which requires an expected source hash) via a direct insert in ImportExternalTranslation; the binding requires an existing content revision.
- InboxImportRequest gains OverrideDuplicates; single-file (.txt/.epub/.pdf) entries dispatch to the new importInboxSingleFile path while directory entries keep byte-identical canonical behavior (existing inbox tests pass untouched). Quarantine now supports single files by moving them into a timestamped quarantine directory with reason.txt. A missing inbox entry is classified ErrInvalidInput so the browser routes return 400/404 instead of 500.
- Browser routes: POST /api/v1/library-browser/import-preview and POST /api/v1/library-browser/translations/import, both session+CSRF gated with strict decode, delegating through app.Service passthroughs in internal/app/library_import.go (ADR-0025); no machine bearer credentials involved. CLI gains `library import-preview` and `library import-translation` subcommands.
