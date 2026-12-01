# Task 0087 - Implement typed Narou acquisition engine and bounded result transport

State: doing
Owner: opencode-unified-20261201
Mode: mvp
Lane: implementation
Scope: storage,transactions,content,config,cli,api,tests,docs
Risk: high
Parallel: false
Depends on: 0085
Tags: library,m3,acquisition,downloader,api

## Goal

Implement the M3 acquisition engine on top of the Library API: persisted per-source download policy, remote inventory, job attempts/leases/runs, restart recovery, a fixed typed Narou downloader adapter, completion-manifest validation, immutable revision publication with CAS, and a bounded manifest + per-chapter upload path that removes the 1 MiB result-body limitation without putting a whole book in one JSON payload.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/application-contract.md
- docs/engineering/content-library.md
- docs/engineering/configuration.md
- internal/library/downloads.go
- internal/library/store.go
- internal/library/translations.go
- internal/app/library_api.go
- internal/httpapi/library_api.go
- internal/store/migrations/0016_library_api.sql
- internal/config/config.go

## Files allowed to edit

- internal/acquisition/**
- internal/app/**
- internal/cli/**
- internal/config/**
- internal/domain/**
- internal/httpapi/**
- internal/library/**
- internal/runtime/runtime.go
- internal/store/**
- tests/**
- docs/application-contract.md
- docs/engineering/configuration.md
- docs/implementation-plan.md
- docs/engineering/content-library.md
- docs/progress.md
- .tasks/0087-implement-typed-narou-acquisition-engine-and-bounded-result-transport.md
- .tasks/0088-integrate-release-watcher-events-with-acquisition-reconciliation.md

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

1. Add an appended migration for per-source acquisition policy, remote chapter inventory, acquisition runs/leases, and additive download-job retry/result columns; keep every existing job status value valid and register new tables in the export registry.
2. Extend the library download-job store with missing/refresh/remove chapter sets, attempts, max attempts, lease/run state, last error and published revision; keep the existing create/result contract backward compatible.
3. Implement `internal/acquisition` as the only downloader caller: a fixed typed Narou adapter that invokes the maintained local `narou-text-downloader` protocol with fixed executable/script/argv, a bounded staging directory and no caller-supplied command, argv or path.
4. Validate completion-manifest v1 (version, request SHA-256, source identity, output dir, status, expected chapters, canonical filenames, per-file SHA-256, regular-file and containment checks); reject partial/failed/invalid manifests.
5. Merge validated downloaded chapters with the current source revision, apply changed/removed sets, publish one immutable revision with compare-and-swap, retain old revisions/translations, and complete or fail the job/run transactionally.
6. Enforce one active run per source, lease expiry, retry bounds and startup recovery of interrupted runs; a duplicate execution attempt or overlapping publication must not run twice.
7. Add bounded result transport: a small manifest endpoint plus per-chapter raw upload (hash header) whose completion validates staged files and publishes through the same engine; the whole book never travels in one JSON body.
8. Add config for the local downloader script/executable, a CLI to configure policy and run/recover jobs, and tests for initial acquisition, missing-only, added/changed/deleted chapters, invalid manifests, retry/partial failure, restart recovery, duplicates, concurrency, CAS conflict, interrupted staging and backup/restore.

## Acceptance criteria

- A queued job downloads only its requested chapters and publishes one immutable revision; old revisions/translations stay readable.
- Replaying the same job, result or execution is a no-op; a different result for a finished job conflicts.
- One active run per source is enforced; a stale lease is recovered as interrupted and retried within the bound; overlapping publication cannot lose an update.
- Invalid, partial, failed, escaping or hash-mismatched completion manifests never publish and record a retryable/failed attempt.
- Remote result transport accepts a bounded manifest plus per-chapter uploads; no endpoint requires or accepts a whole-book JSON body larger than the chapter bound.
- No API/HTTP/CLI surface accepts a shell command, argv, executable path or arbitrary filesystem path.
- No real network download is required by tests; fixtures are deterministic and offline.

## Invariants

- MediaCore remains the only canonical library writer; the downloader writes only inside its provided staging directory.
- The downloader executable/script is operator configuration, never request input.
- Revisions are immutable; publication repoints and never deletes history.
- No SQLite file is opened over a network filesystem; only immutable content may be on the library root.

## Review questions

- Can any request influence the executable, argv, staging path or output path?
- Is one source run truly exclusive under process restart and lease expiry?
- Can a partial/failed manifest or interrupted filesystem write publish a revision?
- Does CAS prevent lost updates when two acquisitions race the same source?
- Does the bounded upload path validate containment and hashes before publication?

## Counterexample searches

- Start the same source job twice concurrently; assert one run and one publication.
- Kill a run after staging but before publication; assert recovery retries and no partial revision.
- Replay an identical result/chapter upload; assert no duplicate attempt or revision.
- Submit `../`, absolute, symlinked and hash-mismatched completion files; assert rejection.
- Advance the source between staging and publication; assert CAS conflict with history intact.

## Verification

- `{"id":"acquisition-engine","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/acquisition/... ./internal/library/... ./internal/httpapi/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`

## Documentation updates

- docs/engineering/configuration.md: downloader path settings and defaults.
- docs/engineering/content-library.md: acquisition staging, runs, publication merge and bounded result transport.
- docs/application-contract.md: additive job/result endpoints and fields.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M3. Depends on 0085; release-watcher event reconciliation is task 0088.
- Unstarted implementation contract. Tests/commands above are to be made runnable by this task; none is claimed to pass today.
- Use only synthetic/offline fixtures; no mass live downloading and no publication of downloader source.
