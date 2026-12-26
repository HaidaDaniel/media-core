# Task 0176 - Witness stage B restart and replay on ten chapters

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0175
Tags: uml,w5,p1

## Goal

Authorize ten total chapters. Stop only the test worker at an acknowledged boundary and reconnect. Repeat the same event and request. Exercise one controlled temporary outage and inspect every receipt before enabling recovery.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/backup-restore.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/stage-b.md
- .tasks/0176-witness-stage-b-restart-and-replay-on-ten-chapters.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- internal/**
- web/**
- cmd/**

## Steps

1. Read docs/engineering/backup-restore.md at Restore contract. Duplicate work and interrupted writes are unproven on installed hardware.
2. Authorize ten total chapters. Stop only the test worker at an acknowledged boundary and reconnect. Repeat the same event and request. Exercise one controlled temporary outage and inspect every receipt before enabling recovery.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Ten unique readable keys
- Replay has no additional paid attempt
- Resume consumes only remaining budget
- Previous user data unchanged
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for ten unique readable keys / replay has no additional paid attempt / resume consumes only remaining budget / previous user data unchanged

## Review questions

- Does the change resolve this observable gap? Duplicate work and interrupted writes are unproven on installed hardware.

## Counterexample searches

- ten unique readable keys / replay has no additional paid attempt / resume consumes only remaining budget / previous user data unchanged

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/stage-b.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/stage-b.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/stage-b.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Authorize ten total chapters. Stop only the test worker at an acknowledged boundary and reconnect. Repeat the same event and request. Exercise one controlled temporary outage and inspect every receipt before enabling recovery. Verify ten unique readable keys, replay has no additional paid attempt, resume consumes only remaining budget, previous user data unchanged. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/stage-b.md"}`

## Documentation updates

- Record stageb outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/stage-b.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity medium · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/stage-b.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
