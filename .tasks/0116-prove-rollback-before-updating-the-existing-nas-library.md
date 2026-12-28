# Task 0116 - Prove rollback before updating the existing NAS library

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0111,0115
Tags: uml,w1,p0

## Goal

With the approved window freeze writers and timers, capture the installed version and matching data with supported tools to another medium. Verify restore on empty private paths. Establish Safe subfolder and previous path rollback without changing production pointers.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/backup-restore.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/nas-restore.md
- .tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md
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

1. Read docs/engineering/backup-restore.md at Restore contract. Installed version may predate content backups and no restore on Safe has been witnessed.
2. With the approved window freeze writers and timers, capture the installed version and matching data with supported tools to another medium. Verify restore on empty private paths. Establish Safe subfolder and previous path rollback without changing production pointers.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Record capacity and mount checks
- Compare schema counts and sampled hashes and private configuration custody
- Resume original service after rehearsal
- Abort on any difference
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for record capacity and mount checks / compare schema counts and sampled hashes and private configuration custody / resume original service after rehearsal / abort on any difference

## Review questions

- Does the change resolve this observable gap? Installed version may predate content backups and no restore on Safe has been witnessed.

## Counterexample searches

- record capacity and mount checks / compare schema counts and sampled hashes and private configuration custody / resume original service after rehearsal / abort on any difference

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/nas-restore.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/nas-restore.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/nas-restore.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. With the approved window freeze writers and timers, capture the installed version and matching data with supported tools to another medium. Verify restore on empty private paths. Establish Safe subfolder and previous path rollback without changing production pointers. Verify record capacity and mount checks, compare schema counts and sampled hashes and private configuration custody, resume original service after rehearsal, abort on any difference. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/nas-restore.md"}`

## Documentation updates

- Record nasbackup outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/nas-restore.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/nas-restore.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
