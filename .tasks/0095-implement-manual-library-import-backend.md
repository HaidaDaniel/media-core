# Task 0095 - Implement manual library inbox import backend

State: done
Owner: opencode-media-core-import-20261202
Mode: mvp
Lane: implementation
Scope: library,cli,store,tests,docs
Risk: high
Parallel: true
Depends on: 0091
Tags: m5,import,inbox,quarantine

## Goal

Add an explicit manual library import command that ingests named entries from the library root's `inbox/` only, reuses the immutable revision publication path from task 0084, and moves invalid input into `quarantine/` with a reason file. No path is accepted from the caller and nothing is scanned implicitly.

## Context files

- AGENTS.md
- docs/engineering/content-library.md
- docs/proposals/unified-media-library/filesystem-contract.md
- internal/library/store.go
- internal/library/path.go
- internal/cli/library_content.go
- .tasks/0084-build-immutable-source-revision-store-and-library-root.md

## Files allowed to edit

- internal/library/inbox.go
- internal/library/inbox_test.go
- internal/cli/library_content.go
- internal/cli/library_content_test.go
- internal/store/migrations/0020_inbox_import.sql
- internal/store/migrations_test.go
- docs/engineering/content-library.md
- docs/progress.md
- .tasks/0095-implement-manual-library-import-backend.md

## Files forbidden to edit

- internal/httpapi/**
- web/**
- internal/app/**
- internal/acquisition/**
- internal/config/**
- deploy/**
- cmd/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- docs/proposals/**
- docs/architecture.md
- docs/decisions.md

## Steps

1. Add `media-core library import --name <entry> [--source <provider>/<id>] [--dry-run] [--apply]`. The name is resolved strictly inside `<library-root>/inbox`; absolute paths, `..`, symlinks and nested directories are rejected.
2. Validate the entry as a manual source: one or more canonical `NNNN.txt` regular files, UTF-8 text, bounded count/size, no symlinks and no extra files. Read bytes only from the resolved inbox path.
3. Reuse the existing staged publication and immutable revision path so unchanged chapters are content-addressed once and republication by the same inventory hash is a no-op. Bind the source explicitly; never infer identity from a title or file name.
4. On validation failure, move the entire named entry into `<library-root>/quarantine/<transaction-id>/` with a bounded reason file, and leave the database unchanged. Nothing is ever served from quarantine.
5. Add an append-only import audit table in append-only migration 0020 with deterministic export registration, or record the decision in Notes if no migration is required. Keep the migration ledger append-only.
6. Add tests for traversal, symlink, duplicate, partial entry, invalid chapter name, idempotent replay, dry-run and quarantine reason.

## Acceptance criteria

- An explicit named import publishes a source revision with stable `(source, number)` chapter identity and canonical filenames.
- A repeat import of the same inventory is a no-op without a new revision or duplicate blobs.
- A traversal, symlink or invalid entry never reads outside `inbox/` and never mutates the database.
- Invalid input is moved to quarantine with a reason; quarantine content is never published or served.
- Existing library, catalog, acquisition and browser-session behavior is unchanged.
- `media-core library reconcile --dry-run` still reports a clean layout after a successful import.

## Invariants

- The caller never supplies an arbitrary filesystem path.
- The database remains authoritative; content publication is staged, validated and atomic.
- No network fetch, remote command or translation execution is performed by import.
- No browser-facing route or bearer-key change is part of this task.

## Review questions

- Can a crafted `--name` escape `inbox/` through separators, symlinks or case tricks?
- Does a failed import leave a partial revision/blob or an unrecorded quarantine?
- Is the import idempotent under concurrent invocations?
- Does the migration remain append-only and export-registered?

## Counterexample searches

- `--name ../state/owner-secret` and an absolute path; assert rejection.
- Replace a chapter with a symlink to a file outside the library root; assert rejection and quarantine.
- Import the same entry twice concurrently; assert one revision and one audit row.
- Submit an entry with a valid chapter plus an extra unexpected file; assert quarantine with reason.

## Verification

- `{"id":"library-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/library/... ./internal/cli/... -race"}`
- `{"id":"migration-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./tests/migrations/..."}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/content-library.md: manual import command, quarantine rules and audit behavior.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M5. Backend half of the proposal's MC-0087, which was never filed under that ID.
- No new migration was added: the immutable revision manifest and existing audit surfaces already record publication, and a new table would require editing internal/app/export.go, which is outside this task's allowed files. A dedicated import audit table is deferred to a future task with export-registration ownership.
- Candidate 96cf251bf4a5f5983315b33de8781d2c571d805e: all required checks passed; independent review passed. See .agentic/evidence.jsonl for candidate-bound evidence.
- Browser-session routes and screens belong to task 0096 and are deliberately outside this contract.
