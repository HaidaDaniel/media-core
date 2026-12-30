# Task 0234 - Qualify a pinned Foliate.js adapter on synthetic chapters

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: high
Parallel: false
Depends on: 0233
Tags: reader,w8

## Goal

Validate Foliate.js as a replaceable embedded renderer with no production default change. Treat the upstream interface as version-sensitive.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/reader/Reader.tsx
- web/src/reader/ReaderFrame.tsx
- web/package.json
- web/vite.config.ts
- internal/httpapi/security.go
- web/e2e/reader.spec.ts
- docs/decisions.md

## Files allowed to edit

- web/package.json
- web/pnpm-lock.yaml
- web/src/reader/renderer.ts
- web/src/reader/foliateAdapter.ts
- web/src/reader/foliateAdapter.test.ts
- web/src/reader/foliateTypes.d.ts
- web/e2e/readerFoliate.spec.ts
- docs/decisions.md
- docs/engineering/reader-qualification.md
- .tasks/0234-qualify-a-pinned-foliate-renderer.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- narou-transfer/**
- go.mod
- go.sum
- package.json
- pnpm-lock.yaml
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0233). Reproduce the case below in an isolated fixture before editing implementation.
2. Inspect the exact upstream revision, license, shipped modules and transitive imports. Record dependency, immutable pin, license and rollback in decisions.md before adding it. No floating dependency, CDN, remote JavaScript or unnecessary EPUB packaging.
3. Adapt verified text to the book sections/load/unload interface, request only current and bounded neighbor sections and release object URLs and listeners. Build text nodes, permit no embedded executable book content and retain existing CSP.
4. Run both modes in the packaged Playwright fixture with RU/JA, vertical and narrow displays, resize, keyboard, touch, dark theme and logical location round-trip. Measure load, memory trend, request count and artifact size against plain. Document a go/no-go and upstream revision.
5. Run the packaged browser fixture locally on disposable data. Record viewport, browser build and the observed behavior.

## Acceptance criteria

- Pass requires identical text and logical position after reflow, an offline build with no third-party requests and bounded resource use. If evidence fails, retain plain and report the constraint before any rollout.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Preserve the immutable source, key and digest. No implicit progress on open, scroll initialization or prefetch. Keep chapter text out of logs.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Is the evidence sufficient to enable the engine in 0235 without weakening the web security contract?

## Counterexample searches

- Cancel an in-flight section, switch modes repeatedly, supply literal HTML-looking text and simulate a CSP refusal. Check cleanup, script isolation and readable fallback.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/reader","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/readerFoliate.spec.ts --workers=1","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W8. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
