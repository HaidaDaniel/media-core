# Task 0236 - Resume verified originals before translation work is ready

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0164,0233
Tags: reader,w8,INTERACTIVE

## Goal

Fix the confirmed chapter-two restart on original sources using 0164. Leave published-version continuation and deliberate completion to 0165.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/src/reader/OriginalLinks.tsx
- web/src/work/WorkPage.tsx
- web/e2e/reader.spec.ts
- .tasks/0164-persist-a-revisioned-reading-anchor-across-devices.md
- .tasks/0165-continue-reading-on-a-second-device-after-a-closed-session.md

## Files allowed to edit

- web/src/reader/Reader.tsx
- web/src/reader/OriginalLinks.tsx
- web/src/reader/PlainRenderer.tsx
- web/src/reader/anchor.ts
- web/src/reader/anchor.test.ts
- web/src/reader/Reader.test.tsx
- web/e2e/readerResume.spec.ts
- docs/web-ui.md
- web/src/reader/renderer.ts

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- narou-transfer/**
- go.mod
- go.sum
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0164, 0233). Reproduce the case below in an isolated fixture before editing implementation.
2. Reproduce with a synthetic long RU source at 390×844. Open chapter two, scroll halfway, reload and reopen from the work. Assert the visible paragraph, not a pixel coordinate.
3. Load and compare-and-swap the server anchor keyed by edition, source, revision, chapter key and digest. Debounce intentional movement. Attempt flush on navigation and page hide with a visible saved, pending, failed or conflicting state. Avoid overwriting during initial layout.
4. Offer «Продолжить» and «С начала». Respect explicit deep links. Changed digest needs explicit relocation. Reuse an existing 0165 client if present and share one save path.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.

## Acceptance criteria

- Close the first session, reopen on a second viewport with another font and resume the sentence. A stale tab cannot overwrite newer progress. Manual progress and chapter completion remain deliberate.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Preserve the immutable source, key and digest. No implicit progress on open, scroll initialization or prefetch. Keep chapter text out of logs.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Does the exact sentence survive refresh without storing chapter text or book identity in preference storage?

## Counterexample searches

- Drop the last response and open a stale tab, then replace the verified revision. Assert clear status and no false saved acknowledgement.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerResume.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0236-resume-original-chapters-across-devices.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
