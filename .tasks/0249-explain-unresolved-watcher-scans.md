# Task 0249 - Explain unresolved Watcher scans before another explicit check

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: bugfix
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0205,0247
Tags: web,watcher

## Goal

After 0205 the packaged browser calls a readback a new scan. Show the outstanding lost scan after refresh and explain the next action.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/implementation-plan.md
- internal/app/watch_control.go
- internal/library/watch_changes.go
- internal/store/migrations/0032_watch_changes.sql
- web/src/content/WatchSources.tsx
- web/e2e/watch.spec.ts

## Files allowed to edit

- .tasks/0249-explain-unresolved-watcher-scans.md
- docs/implementation-plan.md
- docs/progress.md
- internal/app/watch.go
- internal/app/watch_control.go
- internal/httpapi/watch_changes_test.go
- web/src/content/WatchSources.tsx
- web/src/content/watchApi.ts
- web/e2e/watch.spec.ts

## Files forbidden to edit

- .github/**
- .agentic/**
- deploy/**
- narou-transfer/**
- internal/store/**
- internal/library/**

## Steps

1. Reproduce the single dispatch after the second click in browser run verify-1798627043651-w7ykay.
2. Surface a lost unresolved scan in status. Give the readback a separate label, keep the outcome unknown, then allow an explicit new check after refresh.
3. Check the exact scanner counts before and after acknowledgement and preserve concurrent-click, cooldown and disconnect assertions.

## Acceptance criteria

- A lost reply survives refresh without a second dispatch. A newly requested check after readback dispatches exactly once.
- No false success, no implicit command on a status read.

## Invariants

- Isolated synthetic state only. Preserve mutation semantics, revision guards, authentication, cooldowns and server permissions.

## Review questions

- Can a lost reply be mistaken for a new check or a successful scan?

## Counterexample searches

- Check old revisions, duplicate taps, offline reads and the next legitimate check.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"api","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"types","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/watch.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record inventory and behavior in docs/implementation-plan.md and docs/progress.md.

## Notes

- Milestone: W6. Tests are planned and none is claimed to pass today. Preserve 0205 and the existing command contract.
