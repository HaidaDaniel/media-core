# Task 0149 - Prove a complete browser round trip with a fixture worker

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests,web
Risk: high
Parallel: true
Depends on: 0147
Tags: uml,w2,p0

## Goal

Run a strict fixture worker against production-shaped MC and drive the real UI from preview through receipt and selection. Check output hashes, auth boundaries, restart, stale return and manual override. No TA dependency.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- tests/integration/qualification/translator_mock.py
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- tests/integration/*translation*
- tests/integration/qualification/*
- web/e2e/translation*.ts
- docs/engineering/integration-harness.md
- .tasks/0149-prove-a-complete-browser-round-trip-with-a-fixture-worker.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read tests/integration/qualification/translator_mock.py at TranslationJob. The current smoke reads a local path and never sends a result back.
2. Run a strict fixture worker against production-shaped MC and drive the real UI from preview through receipt and selection. Check output hashes, auth boundaries, restart, stale return and manual override. No TA dependency.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- With translation disabled, manual, timer and stale replay before and after restart produce zero executable assignments and zero outbound worker calls.
- One requested subset readable via service
- Swapped source refused
- Post-restart replay has one receipt
- Fixture result explicitly labelled synthetic
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for one requested subset readable via service / swapped source refused / post-restart replay has one receipt / fixture result explicitly labelled synthetic

## Review questions

- Does the change resolve this observable gap? The current smoke reads a local path and never sends a result back.

## Counterexample searches

- one requested subset readable via service / swapped source refused / post-restart replay has one receipt / fixture result explicitly labelled synthetic

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/integration","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/engineering/integration-harness.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Run a strict fixture worker against production-shaped MC and drive the real UI from preview through receipt and selection. Check output hashes, auth boundaries, restart, stale return and manual override. No TA dependency. Verify one requested subset readable via service, swapped source refused, post-restart replay has one receipt, fixture result explicitly labelled synthetic. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/integration-harness.md"}`

## Documentation updates

- Record fake outcomes, command results, versions and outstanding limitations in docs/engineering/integration-harness.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-B. Unified Media Library · media-core · P0 · complexity medium · lane H, integration and fault injection.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to tests/integration/*translation* and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
