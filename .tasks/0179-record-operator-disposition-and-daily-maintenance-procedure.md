# Task 0179 - Record operator disposition and daily maintenance procedure

State: todo
Owner: none
Mode: mvp
Lane: audit
Type: audit
Scope: docs
Risk: high
Parallel: false
Depends on: 0178
Tags: uml,w5,p1

## Goal

Present matched SHAs, stage reports, rollback and restore instructions, source and profile restrictions, incident contacts and cadence to the owner. Record only their explicit disposition. Leave unapproved automation disabled.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/engineering/deployment.md
- docs/unified-media-library/evidence/operator.md
- .tasks/0179-record-operator-disposition-and-daily-maintenance-procedure.md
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

1. Read docs/engineering/deployment.md at Retention. Technical tests cannot grant an operator decision or establish maintenance ownership.
2. Present matched SHAs, stage reports, rollback and restore instructions, source and profile restrictions, incident contacts and cadence to the owner. Record only their explicit disposition. Leave unapproved automation disabled.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Owner can locate backup and stop scheduling from documented surfaces
- Unresolved limitations listed with owners
- No inferred approval
- Final verdict linked to exact deployed artifacts
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for owner can locate backup and stop scheduling from documented surfaces / unresolved limitations listed with owners / no inferred approval / final verdict linked to exact deployed artifacts

## Review questions

- Does the change resolve this observable gap? Technical tests cannot grant an operator decision or establish maintenance ownership.

## Counterexample searches

- owner can locate backup and stop scheduling from documented surfaces / unresolved limitations listed with owners / no inferred approval / final verdict linked to exact deployed artifacts

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/engineering/deployment.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/engineering/deployment.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/engineering/deployment.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Present matched SHAs, stage reports, rollback and restore instructions, source and profile restrictions, incident contacts and cadence to the owner. Record only their explicit disposition. Leave unapproved automation disabled. Verify owner can locate backup and stop scheduling from documented surfaces, unresolved limitations listed with owners, no inferred approval, final verdict linked to exact deployed artifacts. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/deployment.md"}`

## Documentation updates

- Record accept outcomes, command results, versions and outstanding limitations in docs/engineering/deployment.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity medium · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/engineering/deployment.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
