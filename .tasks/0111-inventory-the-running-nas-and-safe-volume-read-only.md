# Task 0111 - Inventory the running NAS and Safe volume read only

State: doing
Owner: opencode-media-20261227
Mode: mvp
Lane: audit
Type: audit
Scope: docs
Risk: high
Parallel: false
Depends on: 0102
Tags: uml,w1,p0

## Goal

With read-only permission record installed binaries and hashes, active units and overrides, service UIDs, paths, local FS, mounted Safe identity and free space, last backup and restore target. Locate RW and possible downloader without invoking it. Redact output.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/nas-inventory.md
- .tasks/0111-inventory-the-running-nas-and-safe-volume-read-only.md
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

1. Read docs/engineering/deployment.md at Deployment qualification record. The owner already runs MC. The shipped paths diverge and the installed downloader is unknown.
2. With read-only permission record installed binaries and hashes, active units and overrides, service UIDs, paths, local FS, mounted Safe identity and free space, last backup and restore target. Locate RW and possible downloader without invoking it. Redact output.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Mount and service ownership confirmed or explicit stop
- no DB opening via auto-migrating tools
- No config values or user titles exposed
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for mount and service ownership confirmed or explicit stop / no DB opening via auto-migrating tools / no config values or user titles exposed

## Review questions

- Does the change resolve this observable gap? The owner already runs MC. The shipped paths diverge and the installed downloader is unknown.

## Counterexample searches

- mount and service ownership confirmed or explicit stop / no DB opening via auto-migrating tools / no config values or user titles exposed

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"test -s docs/unified-media-library/evidence/nas-inventory.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/nas-inventory.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/nas-inventory.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"report","instruction":"Operator authorization first. With read-only permission record installed binaries and hashes, active units and overrides, service UIDs, paths, local FS, mounted Safe identity and free space, last backup and restore target. Locate RW and possible downloader without invoking it. Redact output. Verify mount and service ownership confirmed or explicit stop, no DB opening via auto-migrating tools, no config values or user titles exposed. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/nas-inventory.md"}`

## Documentation updates

- Record nas outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/nas-inventory.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity small · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/nas-inventory.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- No mutation is authorized. End the inspection on uncertainty and retain a redacted observation.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
