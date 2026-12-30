# Task 0235 - Offer switchable paged and scrolling reading

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0234,0236
Tags: reader,w8,INTERACTIVE

## Goal

Offer «Страницы» and «Прокрутка» within the working plain renderer with one shared saved position. Keep scrolling as the default. The 0234 no-go blocks Foliate rollout.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/src/reader/ReaderFrame.test.tsx
- web/e2e/reader.spec.ts

## Files allowed to edit

- web/src/reader/anchor.ts
- web/src/reader/anchor.test.ts
- web/src/reader/PagedText.tsx
- web/e2e/readerModes.spec.ts
- docs/decisions.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/src/reader/renderer.ts
- web/src/reader/foliateAdapter.ts
- web/src/reader/PlainRenderer.tsx
- web/src/reader/ReaderFrame.test.tsx
- web/src/reader/Reader.test.tsx
- web/src/styles.css
- web/e2e/readerFoliate.spec.ts
- docs/web-ui.md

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

1. Read the relevant handoff section and completed dependency evidence (0234, 0236). Reproduce the case below in an isolated fixture before editing implementation.
2. Read docs/engineering/reader-qualification.md and ADR-0031. Use a browser-native layout module loaded lazily only in the reader. Keep a working plain path when storage, rendering or layout fails and let the user switch back at any time.
3. Map theme, font, line spacing, width, tap/keyboard navigation, TOC and previous/next controls. Avoid duplicate keyboard handlers, accidental chapter turns while selecting text and hidden exit controls.
4. Transfer the same stable paragraph and offset on reflow, change of mode and device rotation. Store only the engine preference locally. Avoid synthetic page turns updating manual consumption.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.

## Acceptance criteria

- Reading can continue at the same sentence after a mode switch, including offline fallback. Catalog startup does not load book rendering code.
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

- Will a future engine migration preserve server anchors and allow rollback without a database conversion?

## Counterexample searches

- Rapidly rotate at the final paragraph and fail the module load while changing chapters. Verify no unrequested navigation, duplicate saves or blank page.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerFoliate.spec.ts e2e/readerModes.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0235-integrate-switchable-paged-reading.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Replanned after 0234 no-go, as required by the work plan. Keep the existing plain renderer and CSP. Qualify an optional, lazily loaded CSS column layout on the same text. Keep the Foliate trial isolated, preserve its refusal test and require a full acceptance run in 0241 before promotion.
- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
