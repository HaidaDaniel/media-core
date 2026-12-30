# Task 0207 - Show global and per-work change history

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0206
Tags: history,w6,INTERACTIVE

## Goal

Build a responsive «История изменений» screen and a scoped work link, separate from scan history and personal activity.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/activity/ActivityPage.tsx
- web/src/activity/activityApi.ts
- web/src/work/WorkPage.tsx
- web/src/shell/Shell.tsx
- web/src/App.tsx
- web/src/api/client.ts

## Files allowed to edit

- web/src/history/HistoryPage.tsx
- web/src/history/HistoryPage.test.tsx
- web/src/history/historyApi.ts
- web/src/history/history.css
- web/src/App.tsx
- web/src/shell/Shell.tsx
- web/src/work/WorkPage.tsx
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

1. Read the relevant handoff section and completed dependency evidence (0206). Reproduce the case below in an isolated fixture before editing implementation.
2. Implement filters and shareable work/edition links using the 0206 response. Retain the active filters on back navigation and abort stale requests.
3. Show local time, channel and actor, status, changed fields, operation groups and links to targets. Expand on demand, use text-safe rendering, provide keyboard controls and explain unsupported undo.
4. Cover loading, empty, truncated, unavailable, retry, expired login and archived target states. Preserve the existing Activity and #watch paths.

## Acceptance criteria

- On a narrow screen the user can distinguish a 42 → 142 correction, an archive, and a pending Watcher change. No edit occurs when viewing history.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Can an old result appear under a new filter or must a user infer who changed the record?

## Counterexample searches

- Navigate rapidly across two works while page two loads out of order. Test keyboard expansion and a long Japanese title at 360px.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/history","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0207-show-library-and-work-change-history.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
