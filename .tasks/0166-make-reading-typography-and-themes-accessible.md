# Task 0166 - Make reading typography and themes accessible

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: web
Risk: medium
Parallel: true
Depends on: 0161
Tags: uml,w4,p1

## Goal

Add bounded font size, line height, content width and light or dark overrides scoped to Reader. Remember non-sensitive device preferences. Preserve keyboard focus, screen reader headings, zoom and safe areas.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/styles.css
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/user-journeys.md

## Files allowed to edit

- web/src/reader/**
- web/src/styles.css
- web/e2e/reader*.ts
- .tasks/0166-make-reading-typography-and-themes-accessible.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/styles.css at body. The admin dark theme lacks reading-specific controls.
2. Add bounded font size, line height, content width and light or dark overrides scoped to Reader. Remember non-sensitive device preferences. Preserve keyboard focus, screen reader headings, zoom and safe areas.
3. Exercise with Playwright against a seeded temporary service and assert persistence after reload. Include component error and empty states.

## Acceptance criteria

- 200 percent zoom remains navigable
- Focus visible in both themes
- large Japanese and Russian paragraphs wrap
- Reset restores defaults
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers; no browser bearer or filesystem paths

## Required evidence

- Candidate SHA and sanitized proof for 200 percent zoom remains navigable / focus visible in both themes / large Japanese and Russian paragraphs wrap / reset restores defaults

## Review questions

- Does the change resolve this observable gap? The admin dark theme lacks reading-specific controls.

## Counterexample searches

- 200 percent zoom remains navigable / focus visible in both themes / large Japanese and Russian paragraphs wrap / reset restores defaults

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-3","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add bounded font size, line height, content width and light or dark overrides scoped to Reader. Remember non-sensitive device preferences. Preserve keyboard focus, screen reader headings, zoom and safe areas. Verify 200 percent zoom remains navigable, focus visible in both themes, large Japanese and Russian paragraphs wrap, reset restores defaults. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record comfort outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P1 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to web/src/reader/** and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
