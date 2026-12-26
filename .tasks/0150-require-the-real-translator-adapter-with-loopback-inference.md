# Task 0150 - Require the real Translator adapter with loopback inference

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests,web
Risk: high
Parallel: true
Depends on: 0149
Tags: uml,w2,p0

## Goal

Add separate mandatory exchange scenario with pinned TA checkout, verified module source, admitted test profile and loopback-only inference. Exercise raw snapshots, process recovery, receipt, UI selection. Fail on missing TA in this scenario only.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- tests/integration/run-qualification.sh
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- tests/integration/qualification/*
- tests/integration/*translation*
- web/e2e/translation*.ts
- docs/engineering/integration-harness.md
- .tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read tests/integration/run-qualification.sh at translator-mock. A green runner stage can hide entirely absent adapter support.
2. Add separate mandatory exchange scenario with pinned TA checkout, verified module source, admitted test profile and loopback-only inference. Exercise raw snapshots, process recovery, receipt, UI selection. Fail on missing TA in this scenario only.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- Requires separate owner permission even for an isolated TA process using MockProvider. No access to a live worker or experimental config. Honor TA sample approval when required. Show waiting and rejection. Bind explicit approval to snapshot and profile digest. Drift invalidates approval. Disable whole-book launch without support and never continue on timeout.
- Adapter and service participate
- Absent import fails strict mode
- Restart reuses run
- Wrong header fixture handled via snapshot contract
- No real model calls
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for adapter and service participate / absent import fails strict mode / restart reuses run / wrong header fixture handled via snapshot contract / no real model calls

## Review questions

- Does the change resolve this observable gap? A green runner stage can hide entirely absent adapter support.

## Counterexample searches

- adapter and service participate / absent import fails strict mode / restart reuses run / wrong header fixture handled via snapshot contract / no real model calls

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/integration","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add separate mandatory exchange scenario with pinned TA checkout, verified module source, admitted test profile and loopback-only inference. Exercise raw snapshots, process recovery, receipt, UI selection. Fail on missing TA in this scenario only. Verify adapter and service participate, absent import fails strict mode, restart reuses run, wrong header fixture handled via snapshot contract, no real model calls. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/integration-harness.md"}`

## Documentation updates

- Record joint outcomes, command results, versions and outstanding limitations in docs/engineering/integration-harness.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-E. Unified Media Library · media-core · P0 · complexity complex · lane H, integration and fault injection.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: pending:translator-agent:ta-conformance. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/integration/qualification/* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
