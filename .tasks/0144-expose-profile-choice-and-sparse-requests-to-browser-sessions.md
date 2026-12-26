# Task 0144 - Expose profile choice and sparse requests to browser sessions

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: true
Depends on: 0140,0138,0143
Tags: uml,w2,p0

## Goal

List safe capability projections and expiry. Preview explicit keys, span or whole book against a revision including gaps and existing manual choices. Confirm with nonce and expected revision. Offer paged per-key status and controls.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/httpapi/browser_library.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/httpapi/browser_library*.go
- internal/httpapi/translation_requests*.go
- internal/app/translation_request*.go
- .tasks/0144-expose-profile-choice-and-sparse-requests-to-browser-sessions.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/httpapi/browser_library.go at registerBrowserLibraryRoutes. A web-created draft does not select chapters or start a run.
2. List safe capability projections and expiry. Preview explicit keys, span or whole book against a revision including gaps and existing manual choices. Confirm with nonce and expected revision. Offer paged per-key status and controls.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Honor TA sample approval when required. Show waiting and rejection. Bind explicit approval to snapshot and profile digest. Drift invalidates approval. Disable whole-book launch without support and never continue on timeout.
- strict session and CSRF enforced
- No endpoint data leaks
- Preview becomes stale on change
- Unsupported profile denied
- Lost response replays one intent
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for strict session and CSRF enforced / no endpoint data leaks / preview becomes stale on change / unsupported profile denied / lost response replays one intent

## Review questions

- Does the change resolve this observable gap? A web-created draft does not select chapters or start a run.

## Counterexample searches

- strict session and CSRF enforced / no endpoint data leaks / preview becomes stale on change / unsupported profile denied / lost response replays one intent

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record requestuiapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/httpapi/browser_library*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
