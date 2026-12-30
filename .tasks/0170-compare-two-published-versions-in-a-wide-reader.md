# Task 0170 - Compare two published versions in a wide reader

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: low
Parallel: true
Depends on: 0163
Tags: uml,w4,p3

## Goal

Add optional side-by-side view for the same verified key at wide widths and tab switching on small screens. Keep separate scroll state. Avoid inferred paragraph alignment. Offer distraction-free mode with exit.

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
- .tasks/0170-compare-two-published-versions-in-a-wide-reader.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/App.tsx at App. Readers need a simple way to inspect alternative translations after basic switching.
2. Add optional side-by-side view for the same verified key at wide widths and tab switching on small screens. Keep separate scroll state. Avoid inferred paragraph alignment. Offer distraction-free mode with exit.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- Mismatched key cannot compare
- Missing side labelled
- Keyboard exits fullscreen
- Comparison does not overwrite progress
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for mismatched key cannot compare / missing side labelled / keyboard exits fullscreen / comparison does not overwrite progress

## Review questions

- Does the change resolve this observable gap? Readers need a simple way to inspect alternative translations after basic switching.

## Counterexample searches

- mismatched key cannot compare / missing side labelled / keyboard exits fullscreen / comparison does not overwrite progress

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add optional side-by-side view for the same verified key at wide widths and tab switching on small screens. Keep separate scroll state. Avoid inferred paragraph alignment. Offer distraction-free mode with exit. Verify mismatched key cannot compare, missing side labelled, keyboard exits fullscreen, comparison does not overwrite progress. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record compare outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P3 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/reader/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
