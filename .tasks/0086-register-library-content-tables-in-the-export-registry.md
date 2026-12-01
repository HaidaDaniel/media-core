# Task 0086 - Register library content tables in the export registry

State: done
Owner: opencode-unified-20261201
Mode: mvp
Lane: reliability
Scope: export,storage,tests,docs
Risk: medium
Parallel: false
Depends on: 0084
Tags: library,m1,export,regression

## Goal

Register the five library content tables added by migration 0015 in the readable export registry so the full-suite export coverage check passes and the readable export remains a complete projection of the schema.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/application-contract.md
- internal/app/export.go
- internal/app/export_test.go
- internal/store/migrations/0015_library.sql

## Files allowed to edit

- internal/app/export.go
- internal/app/export_test.go
- docs/progress.md
- .tasks/0086-register-library-content-tables-in-the-export-registry.md

## Files forbidden to edit

- AGENTS.md
- .agentic/config.json
- web/**
- deploy/**
- .github/workflows/**
- release/**
- go.mod
- go.sum
- internal/store/migrations/**

## Steps

1. Reproduce the failure: `go test ./internal/app -run TestExportRegistryCoversSchema` reports the missing library tables.
2. Add content_sources, content_revisions, content_chapters, translation_versions and translation_chapters to the export registry with stable total row orders.
3. Re-run the export coverage test and confirm every live table is registered and every ORDER BY column exists.
4. Confirm no other schema/backup behavior changed.

## Acceptance criteria

- Every live table is present in the export registry, including the five library tables.
- Each ORDER BY column exists in the live schema.
- The readable export remains a complete, stable projection; no restore semantics change.

## Invariants

- Export stays distinct from the backup archive and is never restore input.
- No migration, runtime behavior or task evidence is altered.

## Review questions

- Are all five tables registered with a deterministic total order?
- Does the schema-coverage test pass without weakening it?
- Did the change avoid touching migrations or unrelated tables?

## Counterexample searches

- Drop one registry entry and confirm the coverage test fails.
- Compare registry table names against live tables and require equality.

## Verification

- `{"id":"export-registry","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/app -run TestExportRegistryCoversSchema -count=1"}`

## Documentation updates

- docs/progress.md: record the follow-up fix when the task changes lifecycle.

## Notes

- Milestone: M1. Follow-up discovered by full-suite verification after task 0084.
- Tests/commands above are to be made runnable by this task; none is claimed to pass today.
