# Task 0135 - Activate the qualified acquisition path on the existing NAS

State: todo
Owner: none
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0117,0134,0133,0161
Tags: uml,w1,p0

## Goal

After positive admission only, recheck paired backup, verify RW 0041 evidence and pin compatible MC with a known migration plan, reuse verified downloader or stage approved replacement. Exercise one limited permitted book from phone, repeat sync and recover. No TA.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- deploy/media-core-acquire.service
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/nas-acquisition.md
- .tasks/0135-activate-the-qualified-acquisition-path-on-the-existing-nas.md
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

1. Read deploy/media-core-acquire.service at ExecStart. A fixture provider does not prove the installed route or access to Safe.
2. After positive admission only, recheck paired backup, verify RW 0041 evidence and pin compatible MC with a known migration plan, reuse verified downloader or stage approved replacement. Exercise one limited permitted book from phone, repeat sync and recover. No TA.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Install or verify the approved MC build including reader and 0127. Show the original on a phone with the worker disabled. Rehearse the matched rollback before activation.
- One watch and initial inventory
- new allowed chapters appear once on Safe
- No translation process
- Permission error stops and rolls back changes without data deletion
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for one watch and initial inventory / new allowed chapters appear once on Safe / no translation process / permission error stops and rolls back changes without data deletion

## Review questions

- Does the change resolve this observable gap? A fixture provider does not prove the installed route or access to Safe.

## Counterexample searches

- one watch and initial inventory / new allowed chapters appear once on Safe / no translation process / permission error stops and rolls back changes without data deletion

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/nas-acquisition.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/nas-acquisition.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/nas-acquisition.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. After positive admission only, recheck paired backup, verify RW 0041 evidence and pin compatible MC with a known migration plan, reuse verified downloader or stage approved replacement. Exercise one limited permitted book from phone, repeat sync and recover. No TA. Verify one watch and initial inventory, new allowed chapters appear once on Safe, no translation process, permission error stops and rolls back changes without data deletion. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/nas-acquisition.md"}`

## Documentation updates

- Record nasw1 outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/nas-acquisition.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: release-watcher:0041. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/nas-acquisition.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
