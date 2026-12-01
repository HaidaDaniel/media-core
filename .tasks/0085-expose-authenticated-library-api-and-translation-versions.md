# Task 0085 - Expose authenticated Library API and translation versions

State: done
Owner: opencode-unified-20261201
Mode: mvp
Lane: implementation
Scope: api,security,content,translations,tests,docs
Risk: high
Parallel: false
Depends on: 0084
Tags: library,m1,api,auth,translations

## Goal

Expose the machine-facing Library API v1 on top of task 0084: scoped bearer authentication, source/revision/chapter reads, revision publish, source binding, multi-version translation create/put/finalize, translation progress, and typed download-job creation, with idempotency, path containment and no arbitrary command execution.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/application-contract.md
- docs/engineering/content-library.md
- docs/proposals/unified-media-library/api-contract.md
- internal/httpapi/routes.go
- internal/httpapi/security.go
- internal/app/contracts.go

## Files allowed to edit

- internal/httpapi/**
- internal/app/**
- internal/library/**
- internal/config/**
- internal/domain/**
- internal/store/**
- internal/cli/**
- internal/runtime/runtime.go
- tests/**
- docs/application-contract.md
- docs/engineering/content-library.md
- docs/progress.md
- .tasks/0085-expose-authenticated-library-api-and-translation-versions.md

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

1. Add scoped bearer API keys stored hashed at rest with `library:read`, `library:write`, `downloader:write`; constant-time comparison; audit entries.
2. Add read endpoints: work/edition content summary, source + revision inventory, chapter bytes with `X-Content-SHA256`, translation versions/progress.
3. Add write endpoints: bind source to edition, publish revision (idempotent by inventory hash), create/put/finalize translation version, create typed download job, accept downloader result.
4. Reuse the existing JSON envelope and error codes; add `revision_conflict`, `not_ready`, `unsafe_path` only.
5. Enforce path containment, TLS requirement off-loopback, body limits and scope checks; reject any caller-supplied command/argv/path escape.
6. Test auth matrix, idempotent replay, revision CAS, source-change translation conflict, traversal rejection, concurrent publish and concurrent finalize.

## Acceptance criteria

- Missing key returns 401; wrong scope 403; no data leak.
- Duplicate revision publish is a no-op; concurrent different publishes yield one winner and one `revision_conflict`.
- Translation chapter PUT conflicts when the bound source hash differs; finalize is idempotent.
- Every filesystem-backed request rejects `..`, absolute paths, control characters and symlink escapes.
- Download jobs accept only `{provider, source_id, missing_chapters}`; no arbitrary execution surface exists.

## Invariants

- The Library API never opens another application's DB and never executes caller-supplied commands.
- media-core and release-watcher keep working with translator-agent and DEV offline.
- Translation versions are append-only and independently addressable; stale chapters are never silently overwritten.

## Review questions

- Can a bearer key escape its scope or be compared non-constant-time?
- Can a publish request write outside the library root or follow a symlink?
- Does CAS actually prevent lost updates under concurrency?
- Does source-hash mismatch always mark/deny a stale translation write?
- Is any arbitrary command or path reachable from the download endpoint?

## Counterexample searches

- Replay identical revision and translation writes; assert no duplicates.
- Race two revisions; assert one success and one conflict with no corruption.
- Submit `../../etc/passwd`, absolute paths and symlinked staging; assert rejection.
- Use expired/absent/wrong-scope keys against every route.
- Change a source chapter then retry an old translation PUT; assert conflict.

## Verification

- `{"id":"library-api","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/httpapi/... ./internal/library/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`

## Documentation updates

- docs/application-contract.md: Library API namespace, auth scopes, error additions.
- docs/engineering/content-library.md: API-to-storage mapping.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M1. Builds on task 0084; Release Watcher acquisition integration was subsequently implemented by tasks 0087/0088.
- Completed M1 Library API contract. The historical registration note said the tests/commands were not yet runnable; final implementation, regression tests, independent review and APK gate passed at candidate commits `a1cc511`, `a70481d` (schema later advanced by 0016+ migrations).
- No built-in reader or remote translation job queue is added.
