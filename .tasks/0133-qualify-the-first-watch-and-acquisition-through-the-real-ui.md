# Task 0133 - Qualify the first watch and acquisition through the real UI

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests,web
Risk: high
Parallel: true
Depends on: 0130,0127
Tags: uml,w1,p0

## Goal

Drive real RW MCP and MC with temporary state, injected provider and fixture downloader. Use explicit candidate paths, reject missing required binaries. UI add and confirm, acquire first inventory, advance provider then poll. Preserve existing 0101 limits.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- tests/integration/run-qualification.sh
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- tests/integration/qualification/*
- tests/integration/*watch*
- web/e2e/watch*.ts
- docs/engineering/integration-harness.md
- .tasks/0133-qualify-the-first-watch-and-acquisition-through-the-real-ui.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read tests/integration/run-qualification.sh at watcher-emit. 0101 bypasses browser actions and skips the initial five chapters.
2. Drive real RW MCP and MC with temporary state, injected provider and fixture downloader. Use explicit candidate paths, reject missing required binaries. UI add and confirm, acquire first inventory, advance provider then poll. Preserve existing 0101 limits.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- Interrupt between metadata and acquisition projections. Verify convergence after restart with no repeat job.
- Five then eight originals accessible with exact hashes
- Replay no duplicate
- Missing capability explicit
- Screenshots distinguish fixture source from real permission
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for five then eight originals accessible with exact hashes / replay no duplicate / missing capability explicit / screenshots distinguish fixture source from real permission

## Review questions

- Does the change resolve this observable gap? 0101 bypasses browser actions and skips the initial five chapters.

## Counterexample searches

- five then eight originals accessible with exact hashes / replay no duplicate / missing capability explicit / screenshots distinguish fixture source from real permission

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/integration","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Drive real RW MCP and MC with temporary state, injected provider and fixture downloader. Use explicit candidate paths, reject missing required binaries. UI add and confirm, acquire first inventory, advance provider then poll. Preserve existing 0101 limits. Verify five then eight originals accessible with exact hashes, replay no duplicate, missing capability explicit, screenshots distinguish fixture source from real permission. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/integration-harness.md"}`

## Documentation updates

- Record w1test outcomes, command results, versions and outstanding limitations in docs/engineering/integration-harness.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane H, integration and fault injection.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: release-watcher:0040. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/integration/qualification/* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
