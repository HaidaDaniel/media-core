# Task 0174 - Rehearse upgrades and restore the integrated NAS installation

State: todo
Owner: none
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0172,0159,0171,0117,0180
Tags: uml,w5,p1

## Goal

At the approved window prove offline backup and empty-target restore of current data including old editions, selections, corrections, anchors and paused requests. Verify RW recovery evidence. Drill mount absence, order, LAN clients and matched rollback. No real dispatch.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/integrated-recovery.md
- docs/engineering/deployment.md
- .tasks/0174-rehearse-upgrades-and-restore-the-integrated-nas-installation.md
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

1. Read docs/engineering/deployment.md at Upgrading. W1 only tested the existing catalog and initial storage state before new ledgers and positions.
2. At the approved window prove offline backup and empty-target restore of current data including old editions, selections, corrections, anchors and paused requests. Verify RW recovery evidence. Drill mount absence, order, LAN clients and matched rollback. No real dispatch.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Rotate the externally held restoration epoch and worker credentials before reconnect. Prove pre-restore claims and results rejected even when the DB has the same attempt number. Reconcile before reissue.
- Restored hash inventory and positions match
- Old binary refuses newer schema
- Service restart stays paused through reconciliation
- Operator can revert using documented steps
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for restored hash inventory and positions match / old binary refuses newer schema / service restart stays paused through reconciliation / operator can revert using documented steps

## Review questions

- Does the change resolve this observable gap? W1 only tested the existing catalog and initial storage state before new ledgers and positions.

## Counterexample searches

- restored hash inventory and positions match / old binary refuses newer schema / service restart stays paused through reconciliation / operator can revert using documented steps

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/integrated-recovery.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/integrated-recovery.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/integrated-recovery.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. At the approved window prove offline backup and empty-target restore of current data including old editions, selections, corrections, anchors and paused requests. Verify RW recovery evidence. Drill mount absence, order, LAN clients and matched rollback. No real dispatch. Verify restored hash inventory and positions match, old binary refuses newer schema, service restart stays paused through reconciliation, operator can revert using documented steps. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/integrated-recovery.md"}`

## Documentation updates

- Record upgrade outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/integrated-recovery.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity complex · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: release-watcher:0041. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/integrated-recovery.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
