# Task 0169 - Offer book exports and targeted retranslation from Reader

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0168,0163,0148
Tags: uml,w4,p2

## Goal

Offer previewed EPUB and TXT choices with missing chapter disclosure and explicit retranslation request for the current key. Preserve current anchor and manual edition on completion.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/App.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/reader/**
- web/e2e/reader*.ts
- .tasks/0169-offer-book-exports-and-targeted-retranslation-from-reader.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/App.tsx at App. Available actions are detached from the reading position.
2. Offer previewed EPUB and TXT choices with missing chapter disclosure and explicit retranslation request for the current key. Preserve current anchor and manual edition on completion.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Cancel downloads nothing
- Filenames safe on phone
- Retranslation is opt-in and never replaces a manual choice
- Interrupted export retry stable
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for cancel downloads nothing / filenames safe on phone / retranslation is opt-in and never replaces a manual choice / interrupted export retry stable

## Review questions

- Does the change resolve this observable gap? Available actions are detached from the reading position.

## Counterexample searches

- cancel downloads nothing / filenames safe on phone / retranslation is opt-in and never replaces a manual choice / interrupted export retry stable

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Offer previewed EPUB and TXT choices with missing chapter disclosure and explicit retranslation request for the current key. Preserve current anchor and manual edition on completion. Verify cancel downloads nothing, filenames safe on phone, retranslation is opt-in and never replaces a manual choice, interrupted export retry stable. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record extra outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P2 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/reader/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
