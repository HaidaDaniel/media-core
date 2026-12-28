# Task 0165 - Continue reading on a second device after a closed session

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0164,0163
Tags: uml,w4,p1

## Goal

Debounce saves with visible acknowledgement, flush on navigation and visibility change. Resume from the server on another device. Offer conflict resolution and deliberate chapter completion. Handle lost final request honestly.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/App.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/styles.css
- web/src/reader/**
- web/src/work/WorkPage.tsx
- web/src/library/*.tsx
- web/e2e/reader*.ts
- .tasks/0165-continue-reading-on-a-second-device-after-a-closed-session.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/App.tsx at App. A chapter number does not resume the same paragraph after browser close.
2. Debounce saves with visible acknowledgement, flush on navigation and visibility change. Resume from the server on another device. Offer conflict resolution and deliberate chapter completion. Handle lost final request honestly.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Phone close then desktop restores last acknowledged anchor
- Stale tab cannot rewind invisibly
- Changed text prompts chapter start
- No progress on preload
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for phone close then desktop restores last acknowledged anchor / stale tab cannot rewind invisibly / changed text prompts chapter start / no progress on preload

## Review questions

- Does the change resolve this observable gap? A chapter number does not resume the same paragraph after browser close.

## Counterexample searches

- phone close then desktop restores last acknowledged anchor / stale tab cannot rewind invisibly / changed text prompts chapter start / no progress on preload

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Debounce saves with visible acknowledgement, flush on navigation and visibility change. Resume from the server on another device. Offer conflict resolution and deliberate chapter completion. Handle lost final request honestly. Verify phone close then desktop restores last acknowledged anchor, stale tab cannot rewind invisibly, changed text prompts chapter start, no progress on preload. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record resume outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Use the original-resume controls from 0197 when present. Extend their behavior to published translations and conflicts. One client and one anchor contract should serve both paths.
- Milestone: W4. Unified Media Library · media-core · P1 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/reader/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
