# Task 0084 - Build immutable source revision store and library root

State: done
Owner: opencode-unified-20261201
Mode: mvp
Lane: implementation
Scope: storage,content,config,tests,docs
Risk: high
Parallel: false
Depends on: 0083
Tags: library,m1,storage,content

## Goal

Implement the M1 foundation from ADR-0023: a configurable library root, stable source/chapter identity, immutable content-addressed source revisions, inventory hashes, staged validated atomic publication, idempotency, filesystem/DB reconciliation and recovery, without migrating real user books.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/application-contract.md
- docs/domain-model.md
- docs/engineering/content-library.md
- docs/engineering/configuration.md
- docs/engineering/backup-restore.md
- internal/config/config.go
- internal/store/database.go
- internal/store/migrations.go

## Files allowed to edit

- internal/config/**
- internal/domain/**
- internal/store/**
- internal/library/**
- internal/app/**
- internal/cli/**
- tests/**
- docs/engineering/content-library.md
- docs/engineering/configuration.md
- docs/progress.md
- .tasks/0084-build-immutable-source-revision-store-and-library-root.md

## Files forbidden to edit

- AGENTS.md
- .agentic/config.json
- web/**
- deploy/**
- .github/workflows/**
- release/**
- go.mod
- go.sum
- docs/proposals/**

## Steps

1. Add `MEDIA_CORE_LIBRARY_ROOT` resolution with absolute path, symlink refusal and a same-filesystem staging requirement; keep the DB on local disk.
2. Add domain types for Source, Chapter identity, SourceRevision, TranslationVersion and TranslationChapter and store them with an appended migration using the existing migration ledger.
3. Implement canonical hashing and the content-addressed store: blobs/<aa>/<sha256>, revisions/<inventory_sha256>/{inventory.json,provenance.json}, current pointer.
4. Implement staged publication: fresh staging, per-file and inventory hashes, fsync, blob reuse for unchanged chapters, atomic rename, atomic current replace, DB transaction last.
5. Implement idempotent republication by inventory hash and revision rollback by repointing current.
6. Implement reconcile: fail closed on missing revision/blob, report untrusted orphans, and a read-only `library reconcile --dry-run` CLI.
7. Add synthetic fixture tests for identity, de-duplication, changed/deleted chapters, interrupted staging, concurrent publish and rollback/recovery.

## Acceptance criteria

- A new revision adds only new blobs; unchanged chapters are not duplicated.
- A changed chapter yields a new blob and new revision; deleted chapters remain historically addressable.
- Interrupted publication never changes `current` and never serves a partial revision.
- Reconcile detects both DB→filesystem and filesystem→DB inconsistencies without auto-adopting orphans.
- Existing catalog behavior and migrations are unaffected; no real user books are read or migrated.

## Invariants

- The DB is never opened over a network filesystem; only immutable content may be on the library root.
- Revisions and blobs are immutable; rollback repoints, never deletes history.
- Chapter identity is `(source, number)`; filenames are canonical and subtitle-independent.
- No LLM, Python, translation pipeline or arbitrary command execution is introduced.

## Review questions

- Can a crash between blob write, revision rename, current replace and DB commit corrupt visible state?
- Is idempotent republication truly a no-op by inventory hash?
- Are unchanged chapters actually de-duplicated rather than copied?
- Does reconcile ever silently adopt an untrusted directory?
- Does any new path escape the library root via traversal or symlink?

## Counterexample searches

- Interrupt after each publication step and assert the previous `current` still serves.
- Publish the same inventory twice and assert one revision and no duplicate blobs.
- Change one chapter and delete one; assert correct new revision and retained history.
- Point `current` at a missing revision and assert fail-closed reconcile.
- Attempt `../`, absolute and symlinked library paths; assert rejection.

## Verification

- `{"id":"library-store","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/library/... ./internal/store/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`

## Documentation updates

- docs/engineering/content-library.md: exact implemented layout and reconciliation behavior.
- docs/engineering/configuration.md: `MEDIA_CORE_LIBRARY_ROOT`.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M1. Foundation only; the HTTP Library API is task 0085.
- Unstarted implementation contract. Tests/commands above are to be made runnable by this task; none is claimed to pass today.
- Use only synthetic fixtures and isolated temporary state.
