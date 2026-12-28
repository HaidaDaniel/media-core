# Task 0206 - Exercise advanced source details during offline Watcher qualification

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: test
Scope: web,docs
Risk: low
Parallel: false
Depends on: 0200
Tags: daily,library

## Goal

Keep the isolated two-process browser scenario on the current Content controls. Open the advanced lookup and expand the real revision details.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- web/e2e/watchQualification.ts
- web/e2e/contentDownloads.spec.ts
- tests/integration/run-watch-qualification.sh

## Files allowed to edit

- .tasks/0206-exercise-advanced-source-details-during-offline-watcher-qualification.md
- docs/implementation-plan.md
- docs/progress.md
- web/e2e/watchQualification.ts

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Reproduce the first case on a disposable catalog and add a regression test.
2. Keep the isolated two-process browser scenario on the current Content controls. Open the advanced lookup and expand the real revision details.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Run the existing browser path against a disposable catalog. Confirm the new source field starts collapsed and both revision assertions still require visible text.
- Use the previously qualified Release Watcher 78b05059f5683b4d9ff28a54b66fc129b058f1a3 as a read-only dependency. Use the protocol fixture and loopback only.
- Check the first five chapters, restart, three new chapters, idempotent replay and the degraded capability state. Preserve assertions on jobs, receipts, revisions and reader text.
- Do not change runtime code, bypass the qualification runner or modify another repository. Report any missing hardware or external evidence separately.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Run the existing browser path against a disposable catalog. Confirm the new source field starts collapsed and both revision assertions still require visible text.

## Counterexample searches

- Check the first five chapters, restart, three new chapters, idempotent replay and the degraded capability state. Preserve assertions on jobs, receipts, revisions and reader text.
- Do not change runtime code, bypass the qualification runner or modify another repository. Report any missing hardware or external evidence separately.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"qualification","type":"automated","required":true,"environment":"local","profile":"integration","command":"bash tests/integration/run-watch-qualification.sh \"$PWD/tmp/apk/qualification-input\" \"$(git rev-parse HEAD)\" 78b05059f5683b4d9ff28a54b66fc129b058f1a3","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
- Before verification, stage the exact Release Watcher dependency in ignored tmp/apk/qualification-input. Populate the Go build cache in advance. The qualification runner disables module downloads.
