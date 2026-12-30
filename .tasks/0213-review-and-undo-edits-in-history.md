# Task 0213 - Review and undo changes from the timeline

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0207,0212
Tags: history,w6,INTERACTIVE

## Goal

Offer «Отменить» on eligible rows and command groups with a visible before/after preview and durable result.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- web/src/activity/ActivityPage.tsx
- web/src/ui/Notifications.tsx
- web/src/api/client.ts
- web/src/work/WorkPage.tsx
- web/src/edition/EditionPage.tsx

## Files allowed to edit

- web/src/api/client.ts
- web/e2e/history.spec.ts
- web/src/history/HistoryPage.test.tsx
- web/src/history/UndoDialog.tsx
- web/src/history/UndoDialog.test.tsx
- web/src/history/HistoryPage.tsx
- web/src/history/historyApi.ts
- web/src/history/history.css
- docs/web-ui.md
- web/src/history/BatchEdit.tsx
- web/src/history/BatchEdit.test.tsx
- web/src/edition/EditionPage.tsx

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

1. Read the relevant handoff section and completed dependency evidence (0207, 0212). Reproduce the case below in an isolated fixture before editing implementation.
2. Show group membership, affected works, side effects, current and restored values. Display disabled reasons for legacy, unavailable, external or conflicting edits. Keep raw JSON out of the UI.
3. Confirm the exact preview from 0212. Use one request ID per intent, block double submits and distinguish an unknown outcome from a confirmed failure. Require a fresh preview after conflict.
4. Refresh history and visible work data after success. Link the new correction to the original. Preserve filters, keyboard focus and feedback on mobile. Ensure the batch endpoint from 0212 is also usable from the web with a two-field progress/rating example.

## Acceptance criteria

- Cancel changes nothing. A two-edit revert is understandable before confirming, and the timeline shows the actual result after reopening.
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

- Can the user accidentally undo an entire group from a single-field control?

## Counterexample searches

- Simulate a late preview after closing the dialog, lost response and a newer manual edit. Confirm there is no false success.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/history","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0213-review-and-undo-edits-in-history.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled before claim with 0212. Preserve the typed failure reason for the dialog and exercise the completed feature in the existing isolated history harness. Cover the timeline refresh in the history screen tests.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
