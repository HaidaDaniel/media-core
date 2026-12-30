# Task 0171 - Verify mobile continuation and large books with isolated browsers

State: doing
Owner: codex-next
Mode: mvp
Lane: testing
Type: test
Scope: docs,tests,web
Risk: medium
Parallel: true
Depends on: 0165,0166
Tags: uml,w4,p1

## Goal

Seed at least 3000 synthetic entries plus long mixed-script paragraphs. Use two isolated sessions, throttle responses and compare request count, payload sizes and p95 to a recorded device baseline. Include auth renewal and access by keyboard.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/e2e/content.spec.ts
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- web/e2e/reader*.ts
- tests/acceptance/reader*_test.go
- docs/engineering/load-profile.md
- .tasks/0171-verify-mobile-continuation-and-large-books-with-isolated-browsers.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/e2e/content.spec.ts at content library. Unconfigured content smoke cannot prove usable reading on a slow NAS.
2. Seed at least 3000 synthetic entries plus long mixed-script paragraphs. Use two isolated sessions, throttle responses and compare request count, payload sizes and p95 to a recorded device baseline. Include auth renewal and access by keyboard.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- TOC requests stay page bounded
- Chapter switch never fetches the book
- Confirmed anchor survives restart and zoom
- No lost update across two sessions
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for TOC requests stay page bounded / chapter switch never fetches the book / confirmed anchor survives restart and zoom / no lost update across two sessions

## Review questions

- Does the change resolve this observable gap? Unconfigured content smoke cannot prove usable reading on a slow NAS.

## Counterexample searches

- TOC requests stay page bounded / chapter switch never fetches the book / confirmed anchor survives restart and zoom / no lost update across two sessions

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/acceptance","evidenceRef":"docs/engineering/load-profile.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/engineering/load-profile.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Seed at least 3000 synthetic entries plus long mixed-script paragraphs. Use two isolated sessions, throttle responses and compare request count, payload sizes and p95 to a recorded device baseline. Include auth renewal and access by keyboard. Verify TOC requests stay page bounded, chapter switch never fetches the book, confirmed anchor survives restart and zoom, no lost update across two sessions. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/load-profile.md"}`

## Documentation updates

- Record readperf outcomes, command results, versions and outstanding limitations in docs/engineering/load-profile.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P1 · complexity medium · lane H, integration and fault injection.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/e2e/reader*.ts and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
