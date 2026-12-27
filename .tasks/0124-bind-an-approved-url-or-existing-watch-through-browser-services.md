# Task 0124 - Bind an approved URL or existing watch through browser services

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: high
Parallel: true
Depends on: 0122,0123
Tags: uml,w1,p0

## Goal

Resolve supported URL locally, preview duplicate matches and metadata available with permission. Separate confirmation from discovery. Reuse catalog addition, bind existing or create watch and persist desired state. Offer status, interval, pause, resume and disconnect with strict owner checks.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/httpapi/browser_library.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/httpapi/browser_library*.go
- internal/httpapi/watch*.go
- internal/app/watch*.go
- internal/watcher/*.go
- internal/runtime/runtime*.go
- .tasks/0124-bind-an-approved-url-or-existing-watch-through-browser-services.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/httpapi/browser_library.go at registerBrowserLibraryRoutes. Users must know provider and edition IDs and cannot control RW.
2. Resolve supported URL locally, preview duplicate matches and metadata available with permission. Separate confirmation from discovery. Reuse catalog addition, bind existing or create watch and persist desired state. Offer status, interval, pause, resume and disconnect with strict owner checks.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Test an accepted add with a lost reply and an existing watch beyond page 200. Require explicit ID on truncation, never infer absence or retry the mutation blindly.
- malformed or ambiguous URL writes nothing
- Replay after lost add response reuses one binding
- Adopted watch cannot be stopped silently
- CSRF and wrong edition denied
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for malformed or ambiguous URL writes nothing / replay after lost add response reuses one binding / adopted watch cannot be stopped silently / CSRF and wrong edition denied

## Review questions

- Does the change resolve this observable gap? Users must know provider and edition IDs and cannot control RW.

## Counterexample searches

- malformed or ambiguous URL writes nothing / replay after lost add response reuses one binding / adopted watch cannot be stopped silently / CSRF and wrong edition denied

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/app ./internal/watcher ./internal/runtime","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Resolve supported URL locally, preview duplicate matches and metadata available with permission. Separate confirmation from discovery. Reuse catalog addition, bind existing or create watch and persist desired state. Offer status, interval, pause, resume and disconnect with strict owner checks. Verify malformed or ambiguous URL writes nothing, replay after lost add response reuses one binding, adopted watch cannot be stopped silently, CSRF and wrong edition denied. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record watchapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/httpapi/browser_library*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
