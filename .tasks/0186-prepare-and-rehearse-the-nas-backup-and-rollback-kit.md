# Task 0186 - Prepare and rehearse the NAS backup and rollback kit

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: testing
Type: docs
Scope: docs
Risk: medium
Parallel: false
Depends on: 0185
Tags: uml,w1,preparation

## Goal

Prepare for backup before rollout on vdndisk without stopping services. Keep a private operator kit in ~/.local/share/media-core-staging/predeploy-cb38b0a with verified previous and candidate binaries and an isolated rehearsal. Document the remaining backup and restore gates.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/backup-restore.md
- docs/engineering/deployment.md
- docs/unified-media-library/evidence/nas-inventory.md
- docs/unified-media-library/evidence/nas-staging.md
- docs/unified-media-library/audit/nas-and-operations.md
- .tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md

## Files allowed to edit

- .tasks/0186-prepare-and-rehearse-the-nas-backup-and-rollback-kit.md
- docs/implementation-plan.md
- docs/progress.md
- docs/unified-media-library/evidence/predeploy-backup.md

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- deploy/**
- web/**
- narou-transfer/**

## Steps

1. Confirm the deployed and candidate identities and latest available backup evidence
2. Build an offline operator kit without private runtime data
3. Test both restores and migrations and corrupted copies with synthetic records
4. Document exact backup coverage and the separate maintenance decision

## Acceptance criteria

- Identical known binaries and checksums for both versions of each application
- Restore original synthetic records and migrate only separate copies
- Corrupted samples must not publish destinations
- Document what is still unverified without recording sensitive values

## Invariants

- No live DB access or production data copies or service actions or new grants
- Keep executables and operator settings outside Git
- Do not mark MC 0116 or RW 0041 complete

## Required evidence

- Sanitized summary of two nightly snapshot checks and guarded rehearsal results and operator steps

## Review questions

- Could rehearsal operate on live state or a wrong binary
- Could the record be misread as approval to deploy or proof of current RW recovery?

## Counterexample searches

- Damaged archive and incompatible schema
- Inherited runtime settings
- Missing or stale recovery evidence

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/predeploy-backup.md && git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/predeploy-backup.md"}`
- `{"id":"kit","type":"automated","required":true,"environment":"local","profile":"integration","command":"cd \"$HOME/.local/share/media-core-staging/predeploy-cb38b0a\" && echo '67ccfd1289ba052d4dfecf2f1dbcbb3acc792800f41457deb91c1230b4b0179a  SHA256SUMS' | sha256sum --strict -c - && sha256sum --strict -c SHA256SUMS && python3 -I -B rehearse.py","evidenceRef":"docs/unified-media-library/evidence/predeploy-backup.md"}`

## Documentation updates

- Record the predeploy backup checklist and scope
- Update inventory and progress

## Notes

- Milestone: W1. Preparation requested by operator. No downtime or production restore approved. Future tests only and none is claimed to pass today.
