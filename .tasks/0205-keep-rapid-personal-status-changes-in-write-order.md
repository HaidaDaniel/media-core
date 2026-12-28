# Task 0205 - Keep rapid personal status changes in write order

State: doing
Owner: codex-daily-library
Mode: mvp
Lane: implementation
Type: fix
Scope: internal,docs
Risk: medium
Parallel: false
Depends on: 0195
Tags: daily,library

## Goal

Preserve the latest implicit consumption and intention when multiple changes to one edition share a stored millisecond.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/domain-model.md
- tests/acceptance/history_test.go
- internal/store/consumption.go
- internal/store/intention.go
- internal/store/consumption_test.go
- internal/store/intention_test.go

## Files allowed to edit

- .tasks/0205-keep-rapid-personal-status-changes-in-write-order.md
- docs/implementation-plan.md
- docs/progress.md
- internal/store/consumption.go
- internal/store/intention.go
- internal/store/consumption_test.go
- internal/store/intention_test.go
- docs/domain-model.md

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
2. Preserve the latest implicit consumption and intention when multiple changes to one edition share a stored millisecond.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- A fixed clock must reproduce the ordering hazard without a sleep. Check at least three sequential changes, the read model and catalog filters.
- Keep the original observed time and the documented tuple sort. Use the existing write transaction, random IDs and fixed precision. Do not migrate or rewrite history.
- Preserve explicit observations, corrections, no-op behavior and revision conflicts. Verify past-dated values never override newer ones.
- Run the unmodified history acceptance scenario repeatedly. Check independently saved intentions.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? A fixed clock must reproduce the ordering hazard without a sleep. Check at least three sequential changes, the read model and catalog filters.

## Counterexample searches

- Preserve explicit observations, corrections, no-op behavior and revision conflicts. Verify past-dated values never override newer ones.
- Run the unmodified history acceptance scenario repeatedly. Check independently saved intentions.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"store","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"history","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=20 ./tests/acceptance -run '^TestScenarioD$'","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
