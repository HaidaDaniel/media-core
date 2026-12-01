# Task 0088 - Integrate Release Watcher events with acquisition reconciliation

State: doing
Owner: opencode-unified-20261201
Mode: mvp
Lane: implementation
Scope: integration,content,api,cli,tests,docs
Risk: high
Parallel: false
Depends on: 0087
Tags: library,m3,release-watcher,acquisition

## Goal

Connect the existing Release Watcher version 1.0 event contract to the M3 acquisition engine: normalize flat and nested event payloads, persist a reconciled remote chapter inventory, detect missing/changed/removed chapters and initial baseline gaps, apply per-source manual/automatic policy, create deduplicated typed jobs, and expose manual update requests without changing the producer's event protocol incompatibly.

## Context files

- AGENTS.md
- docs/application-contract.md
- docs/engineering/content-library.md
- docs/integration-contract.md
- docs/progress.md
- internal/importer/decode.go
- internal/store/imports.go
- internal/store/releases.go
- internal/library/downloads.go
- internal/app/library_api.go
- internal/cli/imports.go

## Files allowed to edit

- internal/library/downloads.go
- internal/app/library_api.go
- internal/acquisition/**
- internal/app/**
- internal/cli/**
- internal/httpapi/**
- internal/importer/**
- internal/library/**
- internal/store/**
- tests/**
- docs/application-contract.md
- docs/engineering/content-library.md
- docs/integration-contract.md
- docs/progress.md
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

1. Extend the importer additively to understand the current v1.0 nested event shape (`work`, `publication`, `release_ids`, `releases`, counts, detection time) while still accepting the existing flat fixtures; preserve unknown fields and the event_id dedupe rule.
2. Map a bound source identity (`ncode:N…`/`naro`) to the canonical MediaCore source and edition; never infer identity from a title, and leave unbound events pending without creating jobs.
3. Persist a remote chapter inventory per source, updating additions, title/url changes and authoritative removals idempotently; derive initial baseline gaps for Narou count-only/initial events without assuming non-Narou numbering.
4. Reconcile remote inventory against the current local revision and create one deduplicated typed job containing missing, changed/refresh and removed chapter sets; duplicate/out-of-order events must not create duplicate jobs.
5. Apply a per-source `manual` or `automatic` policy: manual leaves jobs queued for an explicit request; automatic executes the job through the acquisition engine after creation.
6. Expose manual download/update requests through additive CLI and Library API boundaries, and keep the existing create-job/result routes compatible.
7. Test initial acquisition, ten chapters followed by three new chapters, missing-only, duplicate/out-of-order events, baseline with empty local content, changed/deleted chapters, unbound sources, manual/automatic policy, concurrent syncs and job deduplication with deterministic offline fixtures.

## Acceptance criteria

- A v1.0 event with one or many nested releases normalizes deterministically; flat legacy fixtures still import.
- Duplicate/replayed/out-of-order events never create a duplicate job or corrupt remote inventory.
- Initial baseline with no local content produces the bounded job needed to acquire the whole Narou work; later events fetch only new/changed chapters.
- Changed and removed chapters are reflected in the next published revision without deleting old revisions or translations.
- Unbound publications stay pending; no edition/source is inferred from a title.
- Manual policy keeps execution explicit; automatic policy runs through the same engine and remains restart-safe.
- Existing release import/binding, catalog, artwork, progress, backup and translation behavior is unchanged.

## Invariants

- Release Watcher remains independent; its database is never opened and its event protocol is not broken.
- MediaCore is the only canonical writer; acquisition reuses the single publication path.
- Event idempotency is by event_id and job idempotency is by the canonical source/chapter request.

## Review questions

- Can a malformed or out-of-order event create a wrong chapter set or duplicate job?
- Is the initial baseline bounded and provider-safe rather than arbitrary?
- Does manual policy ever execute implicitly or automatic policy bypass the engine?
- Are unbound or replaced publication bindings handled without guessing identity?

## Counterexample searches

- Import the same multi-chapter event twice and in reverse order; assert one job and stable inventory.
- Explicit Narou baseline acquisition for count 10 with an empty local store; assert a 10-chapter request (Release Watcher baseline is silent, so it is not synthesized from a count-only event).
- Then event with chapters 11-13; assert only 11-13 are requested and the revision keeps 1-10.
- Remove a chapter and update another; assert the new revision omits/refreshes exactly those numbers.
- Two concurrent syncs of one event; assert one job and no duplicate run.

## Verification

- `{"id":"release-acquisition","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/acquisition/... ./internal/importer/... ./internal/app/... ./tests/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`

## Documentation updates

- docs/application-contract.md: additive manual acquisition surface.
- docs/engineering/content-library.md: event-to-inventory-to-job reconciliation.
- docs/integration-contract.md: consumed v1.0 event shape and replay/cursor rules.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M3. Depends on 0087.
- Unstarted implementation contract. Tests/commands above are to be made runnable by this task; none is claimed to pass today.
- Do not modify the release-watcher repository or publish downloader source; tests are offline fixtures.
