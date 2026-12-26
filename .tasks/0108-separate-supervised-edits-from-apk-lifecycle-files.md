# Task 0108 - Separate supervised edits from APK lifecycle files

State: doing
Owner: codex-w2-apk
Mode: mvp
Lane: implementation
Scope: tooling,docs
Risk: low
Parallel: false
Depends on: 0107
Tags: tooling,apk,w2

## Goal

Keep Media Core planning checks compatible with the exact worker file list required by Orchestrator while preserving explicit ownership of each task and progress entry.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/implementation-plan.md
- docs/progress.md
- scripts/check-planning.py

## Files allowed to edit

- scripts/check-planning.py
- scripts/test_check_planning.py
- docs/task-system.md
- docs/implementation-plan.md
- docs/progress.md
- .tasks/0108-separate-supervised-edits-from-apk-lifecycle-files.md

## Files forbidden to edit

- cmd/**
- internal/**
- web/**
- .github/**
- .agentic/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Require an explicit lifecycle section for exact INTERACTIVE tags
2. Keep the card and progress in the lifecycle section and reject worker access to either
3. Preserve the original checks for other tasks
4. Add positive and negative regression cases and document how to register an opted-in card
5. Refresh inventory and the APK version reference

## Acceptance criteria

- Existing contracts still pass without changes
- Exact INTERACTIVE contracts have one to 64 distinct literal worker outputs and exactly two lifecycle paths
- Missing or unrelated metadata and globs are rejected
- Inventory covers the new tooling task

## Invariants

- No application or deployment change
- Keep all historical cards and the existing graph checks
- No new dependencies

## Review questions

- Can an ordinary task evade its own card requirement?
- Can a worker write lifecycle metadata?

## Counterexample searches

- A substring tag looks interactive
- An allowed path is a glob or a task path
- The lifecycle list points to another card

## Verification

- `{"id":"contracts","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/test_check_planning.py"}`
- `{"id":"inventory","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py"}`
- `{"id":"whitespace","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"git diff --check HEAD~1 HEAD"}`

## Documentation updates

- Record the scope split in docs/task-system.md
- Update docs/progress.md and R17 planning inventory

## Notes

- Milestone: M4. Candidate checks are prospective and none is claimed to pass today.
