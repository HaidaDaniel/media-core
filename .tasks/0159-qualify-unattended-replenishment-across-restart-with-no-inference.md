# Task 0159 - Qualify unattended replenishment across restart with no inference

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests,web
Risk: high
Parallel: true
Depends on: 0158,0149
Tags: uml,w3,p1

## Goal

Use isolated services with fixture worker and controlled catalog. Advance reading, lose a reply, restart between stages, change source during translation and replay event. Prove bounded demand by inspecting receipts.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- tests/acceptance/acquire_tick_test.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- tests/acceptance/*automation*.go
- tests/integration/*automation*
- web/e2e/automation*.ts
- docs/engineering/integration-harness.md
- .tasks/0159-qualify-unattended-replenishment-across-restart-with-no-inference.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read tests/acceptance/acquire_tick_test.go at TestAcquireTickDisabledByDefault. Current tick smoke does not prove a complete automated book lifecycle.
2. Use isolated services with fixture worker and controlled catalog. Advance reading, lose a reply, restart between stages, change source during translation and replay event. Prove bounded demand by inspecting receipts.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- With translation disabled, manual, timer and stale replay before and after restart produce zero executable assignments and zero outbound worker calls.
- 30 slot limit respected through restart
- Duplicate events cost no second run
- Changed key held
- One stalled book isolated
- Pause stops claims
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for 30 slot limit respected through restart / duplicate events cost no second run / changed key held / one stalled book isolated / pause stops claims

## Review questions

- Does the change resolve this observable gap? Current tick smoke does not prove a complete automated book lifecycle.

## Counterexample searches

- 30 slot limit respected through restart / duplicate events cost no second run / changed key held / one stalled book isolated / pause stops claims

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/acceptance ./tests/integration","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Use isolated services with fixture worker and controlled catalog. Advance reading, lose a reply, restart between stages, change source during translation and replay event. Prove bounded demand by inspecting receipts. Verify 30 slot limit respected through restart, duplicate events cost no second run, changed key held, one stalled book isolated, pause stops claims. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/integration-harness.md"}`

## Documentation updates

- Record autoaccept outcomes, command results, versions and outstanding limitations in docs/engineering/integration-harness.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane H, integration and fault injection.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/acceptance/*automation*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
