# Task 0187 - Open guarded library paths under systemd hardening

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0181
Tags: uml,w1,storage

## Goal

Keep guard semantics under systemd 255 RestrictSUIDSGID which returns ENOSYS for openat2 on vdndisk. Preserve the current device and inode and marker format.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/configuration.md
- docs/engineering/deployment.md
- internal/library/mount.go
- internal/library/mount_linux.go
- internal/library/mount_test.go
- deploy/media-core.service

## Files allowed to edit

- .tasks/0187-open-guarded-library-paths-under-systemd-hardening.md
- docs/implementation-plan.md
- docs/progress.md
- docs/engineering/configuration.md
- docs/engineering/deployment.md
- internal/library/mount_linux.go
- internal/library/mount_linux_test.go

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- web/**
- narou-transfer/**

## Steps

1. Reject symlinks on every component of the absolute root
2. Validate the marker on the same pinned mount before consuming it
3. Exercise actual unit restrictions with temporary fixtures
4. Document the compatibility requirement

## Acceptance criteria

- Existing mount tests pass including interrupted writers and identity reuse
- Reject ancestor and marker links and foreign mount IDs
- Demonstrate valid storage with RestrictSUIDSGID and rejection of invalid storage
- No deployment or unit change in this task

## Invariants

- Keep hardening and guard enforcement
- No new dependencies or production data
- No live system action

## Required evidence

- Local Go checks and isolated systemd checks with release artifact

## Review questions

- Can links or another mount be followed before marker checks
- Does a malformed path leak a descriptor or weaken the storage guard

## Counterexample searches

- Symlinked parent or marker
- Missing mount id or changed storage
- Hardlinks and nonregular files
- Changed root under active writer

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"mount","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/config ./internal/runtime ./internal/backup ./internal/acquisition ./internal/app ./internal/cli ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"sandbox","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Use isolated data and installed systemd restrictions to check the old failure and new success, with invalid storage identity rejected before initialization. Build a release and exercise the production binary under the same restrictions. Do not touch services.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update configuration and deployment guidance
- Update planning and progress

## Notes

- Milestone: W1. Independent review required before a separate rollout under 0117.
