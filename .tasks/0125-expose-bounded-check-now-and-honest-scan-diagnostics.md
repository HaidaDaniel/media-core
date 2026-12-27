# Task 0125 - Expose bounded check now and honest scan diagnostics

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web
Risk: medium
Parallel: true
Depends on: 0124,0128
Tags: uml,w1,p1

## Goal

Invoke scan_watch only for the active bound ID. Surface next permitted time, partial results and last successful scan. Suppress repeated clicks and reconcile timeout via status.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/httpapi/browser_library.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/watcher/*.go
- internal/httpapi/watch*.go
- internal/app/watch*.go
- web/src/content/Watch*.tsx
- web/src/content/watch*.ts
- web/e2e/watch*.ts
- .tasks/0125-expose-bounded-check-now-and-honest-scan-diagnostics.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/httpapi/browser_library.go at registerBrowserLibraryRoutes. Current event import cannot request immediate refresh.
2. Invoke scan_watch only for the active bound ID. Surface next permitted time, partial results and last successful scan. Suppress repeated clicks and reconcile timeout via status.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- One accepted request per bound watch
- Lost connection shows unknown then recovers
- Paused or unsupported stays disabled
- No page reload required
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for one accepted request per bound watch / lost connection shows unknown then recovers / paused or unsupported stays disabled / no page reload required

## Review questions

- Does the change resolve this observable gap? Current event import cannot request immediate refresh.

## Counterexample searches

- one accepted request per bound watch / lost connection shows unknown then recovers / paused or unsupported stays disabled / no page reload required

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/watcher ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record scan outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P1 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: release-watcher:0039. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/watcher/*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
