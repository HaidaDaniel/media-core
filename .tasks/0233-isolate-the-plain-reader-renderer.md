# Task 0233 - Isolate a renderer interface around the working text reader

State: doing
Owner: opencode-work-20261229
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0194
Tags: reader,w8,INTERACTIVE

## Goal

Separate the current paragraph renderer from navigation and data access so it remains a reliable fallback for future engines.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/src/reader/OriginalLinks.tsx
- web/e2e/reader.spec.ts
- internal/app/reader.go

## Files allowed to edit

- web/src/reader/Reader.tsx
- web/src/reader/Reader.test.tsx
- web/src/reader/ReaderFrame.tsx
- web/src/reader/renderer.ts
- web/src/reader/PlainRenderer.tsx
- web/src/reader/PlainRenderer.test.tsx
- web/e2e/reader.spec.ts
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

1. Read the relevant handoff section and completed dependency evidence (0194). Reproduce the case below in an isolated fixture before editing implementation.
2. Characterize the current original chapter path, TOC, adjacent navigation, keyboard shortcuts, focus, theme presets and retry. Preserve routes and exact revision checks.
3. Define a small renderer contract for verified chapter sections, previous/next, settings, stable logical location, visible location change and cleanup. Specify offset units aligned with 0164 and test mixed scripts. Keep source access, progress and requests outside the renderer.
4. Move the existing safe React paragraph view behind this interface. Preserve empty lines for position mapping. Document the current reader and distinguish functioning preferences from future resume.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.

## Acceptance criteria

- Existing reader tests pass with no new dependency. A simple fake can replace the plain renderer. Switching chapter unmounts old handlers and ignores late callbacks.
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

- Can a renderer be replaced without changing stored position, chapter fetching or app navigation?

## Counterexample searches

- Render Japanese ruby-like text as literal text, blank lines, emoji and a very long paragraph. Retry a missing revision while the route changes.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/reader.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0233-isolate-the-plain-reader-renderer.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
