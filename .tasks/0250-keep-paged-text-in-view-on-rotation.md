# Task 0250 - Keep paged text in view during mobile rotation

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: bugfix
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0235
Tags: web,reader

## Goal

Keep the selected passage visible when a phone changes orientation while the reading position is being saved. The packaged 0241 counterexample retains the right logical position but loses the viewport.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/implementation-plan.md
- web/src/reader/PagedText.tsx
- web/src/reader/PlainRenderer.tsx
- web/src/reader/Reader.tsx
- web/e2e/readerModes.spec.ts

## Files allowed to edit

- .tasks/0250-keep-paged-text-in-view-on-rotation.md
- docs/implementation-plan.md
- docs/progress.md
- web/src/reader/PagedText.tsx
- web/src/reader/PlainRenderer.tsx
- web/src/reader/Reader.tsx
- web/src/styles.css

## Files forbidden to edit

- .github/**
- .agentic/**
- deploy/**
- narou-transfer/**
- internal/**
- web/e2e/**
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Inspect the failing 0241 held-save case at 2fd831a. Reproduce the offscreen passage during rotation from 360×740 to 740×360.
2. Bring the current reading page back into the viewport after layout. Keep the same Unicode anchor, never issue an additional save and release observers on exit. Preserve the fallback and explicit navigation.
3. Run the unmodified held-save test through closing the first session, reopening on desktop and following its bookmark. Record the observed point and write counts.

## Acceptance criteria

- A rotation during a delayed save leaves the anchored character visible. The first session writes once and the second writes zero times.
- The original text renderer remains the default and ordinary scrolling and modal interaction still work.

## Invariants

- Isolated synthetic state and loopback only. Preserve content pinning, CSP and navigation intent.

## Review questions

- Can the resize handler cause a second save or interrupt an open dialog?

## Counterexample searches

- Use one unbroken paragraph of mixed Unicode text and change orientation while the POST is pending.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerModes.spec.ts -g 'held save' --workers=1","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record inventory and evidence in docs/implementation-plan.md and docs/progress.md.

## Notes

- Milestone: W8. Tests are planned and none is claimed to pass today. Leave the broader 0241 checks in their original task.
