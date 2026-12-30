# Task 0241 - Qualify mobile reading, fallback and exported books

State: doing
Owner: codex-next
Mode: mvp
Lane: testing
Type: test
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0235,0237,0238,0240,0170,0171
Tags: reader,w8,INTERACTIVE

## Goal

Extend the existing 0171 baseline to the qualified renderer, renderer switching and external export while keeping tests isolated.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/e2e/reader.spec.ts
- web/playwright.config.ts
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- .tasks/0171-verify-mobile-continuation-and-large-books-with-isolated-browsers.md

## Files allowed to edit

- web/e2e/readerModes.spec.ts
- docs/engineering/reader-acceptance.md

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

1. Read the relevant handoff section and completed dependency evidence (0235, 0237, 0238, 0240, 0170, 0171). Reproduce the case below in an isolated fixture before editing implementation.
2. Reuse 0171 fixture sizes and measured budget, record device emulation and browser version. Exercise 360/390px and desktop, both modes, mixed scripts, long paragraphs, 3,000+ entries, touch, keyboard and reflow.
3. Read mid-chapter, close the session and resume on a second viewport. Reopen a bookmark, change translation, compare two published versions, request verified export and simulate renderer failure.
4. Inspect request counts and loaded content, load time, memory trend and p95 against plain. Report regressions and the exact fallback switch. Check exported ordering and readability in an independent offline reader if available, otherwise explicitly record the gap.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.

## Acceptance criteria

- Both renderers return to the same logical location. No duplicate saves, hidden network dependencies or draft display. Block default promotion if measured limits or fallback fail.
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

- Does the new renderer improve the reading workflow without tying data to a third-party coordinate?

## Counterexample searches

- Throttle navigation, rotate during a save and load a very long unbroken sentence. Compare visible offsets with the anchor and verify cleanup.

## Verification

- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerModes.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0241-qualify-renderers-and-cross-device-reading.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
