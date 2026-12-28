# Task 0185 - Stage the private Safe library and offline Narou package

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: high
Parallel: false
Depends on: 0111,0184
Tags: uml,w1,staging

## Goal

Record the separately authorized preparation on vdndisk. Create a new private media-core library at /srv/nas/safe/media-core/library on the verified volume and stage the transferred Narou package under a dedicated versioned /opt/narou-text-downloader path. Keep settings private and inactive under ~/.local/share/media-core-staging.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/configuration.md
- docs/engineering/deployment.md
- docs/engineering/downloader-packaging.md
- docs/unified-media-library/evidence/nas-inventory.md
- docs/unified-media-library/evidence/source-admission.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- .tasks/0185-stage-the-private-safe-library-and-offline-narou-package.md
- docs/progress.md
- docs/implementation-plan.md
- docs/unified-media-library/evidence/nas-staging.md

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- deploy/**
- web/**
- narou-transfer/**

## Steps

1. Confirm approved scope and recheck mount identity and free space and destination absence
2. Provision only new paths and verify private storage marker and package identity
3. Record negative case and verify existing services and timers stayed unchanged

## Acceptance criteria

- New library owned by media-core mode 0700 and no book data or SQLite stored yet
- Selected private package matches fe03821 transfer byte for byte with pinned Node and script
- Settings outside live config and services untouched

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- No change to working services or timers and no automatic grants or provider access
- No migration or live DB access or replacement of existing files
- Keep sensitive values and transferred source out of Git

## Required evidence

- Sanitized operational observations and inactive settings paths in docs/unified-media-library/evidence/nas-staging.md

## Review questions

- Does the staging evidence cover the authorized changes without assuming deployment approval?

## Counterexample searches

- Wrong volume or existing target
- Package mismatch or service state change
- Private identities accidentally committed

## Verification

- `{"id":"staging-report","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/nas-staging.md && git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/nas-staging.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Record the mount and directory checks, identity marker access, transfer and staged package verification, inactive settings and unchanged running units. Stop on an existing path or identity mismatch. No cutover, source requests, grant, migration, real DB or service action.","evidenceRef":"docs/unified-media-library/evidence/nas-staging.md"}`

## Documentation updates

- Record the staging scope and outcome and next live gates
- Update inventory and progress

## Notes

- Milestone: W1. Operator approved staging only on vdndisk. No closure of 0116 or 0117 or 0135 or RW 0041. Future tests only and none is claimed to pass today.
