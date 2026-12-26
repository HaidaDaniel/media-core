# Task 0172 - Expose read only readiness and redacted operational status

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web
Risk: medium
Parallel: true
Depends on: 0113,0157
Tags: uml,w5,p1

## Goal

Report configured mount and capacity risk, queue age, last successful tick, watcher lag, last verified pair and disabled versus unavailable worker. Reuse doctor and session status without probing real services on page load.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/cli/doctor.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/app/automation*.go
- internal/cli/doctor*.go
- internal/app/health*.go
- internal/httpapi/browser_library*.go
- internal/httpapi/health*.go
- web/src/content/ContentPage.tsx
- web/src/content/Health*
- web/e2e/health*.ts
- .tasks/0172-expose-read-only-readiness-and-redacted-operational-status.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/cli/doctor.go at diagnoseState. Catalog health alone hides missing Safe storage and stale worker or watcher checkpoints.
2. Report configured mount and capacity risk, queue age, last successful tick, watcher lag, last verified pair and disabled versus unavailable worker. Reuse doctor and session status without probing real services on page load.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- Provide a bounded scheduling guard on low capacity and show its state to the operator.
- Missing root does not initialize it
- no private paths or tokens in UI
- paused TA is healthy disabled
- Storage alarm prevents scheduling
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for missing root does not initialize it / no private paths or tokens in UI / paused TA is healthy disabled / storage alarm prevents scheduling

## Review questions

- Does the change resolve this observable gap? Catalog health alone hides missing Safe storage and stale worker or watcher checkpoints.

## Counterexample searches

- missing root does not initialize it / no private paths or tokens in UI / paused TA is healthy disabled / storage alarm prevents scheduling

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/cli ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record health outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/cli/doctor*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
