# Task 0113 - Unify service paths and refuse an absent library mount

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: deploy,docs,tests
Risk: high
Parallel: true
Depends on: 0102
Tags: uml,w1,p0

## Goal

Provide opt-in drop-ins for an operator-selected existing volume. Align state and binary paths for serve, tick and backup. Assert mount identity before writes and keep stock catalog-only mode.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- deploy/media-core-acquire.service
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- deploy/media-core-backup.service.d/*.conf
- deploy/media-core-acquire.service.d/*.conf
- deploy/media-core*.service
- deploy/media-core-acquire.conf.example
- deploy/media-core.service.d/*.conf
- tests/packaging/deployment_test.go
- docs/engineering/deployment.md
- .tasks/0113-unify-service-paths-and-refuse-an-absent-library-mount.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read deploy/media-core-acquire.service at ExecStart. serve and tick can use different binaries and write roots. An absent disk risks a second empty library.
2. Provide opt-in drop-ins for an operator-selected existing volume. Align state and binary paths for serve, tick and backup. Assert mount identity before writes and keep stock catalog-only mode.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Exercise all three opt-in service overrides with the same mount. Runtime remount guards are owned by 0181.
- Sandbox unit verification passes
- Wrong or missing mount prevents root creation
- restart preserves UID and permissions
- No installation from tests
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for sandbox unit verification passes / wrong or missing mount prevents root creation / restart preserves UID and permissions / no installation from tests

## Review questions

- Does the change resolve this observable gap? serve and tick can use different binaries and write roots. An absent disk risks a second empty library.

## Counterexample searches

- sandbox unit verification passes / wrong or missing mount prevents root creation / restart preserves UID and permissions / no installation from tests

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./tests/packaging","evidenceRef":"docs/engineering/deployment.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Provide opt-in drop-ins for an operator-selected existing volume. Align state and binary paths for serve, tick and backup. Assert mount identity before writes and keep stock catalog-only mode. Verify sandbox unit verification passes, wrong or missing mount prevents root creation, restart preserves UID and permissions, no installation from tests. Record versions, observed outcomes and limitations.","evidenceRef":"docs/engineering/deployment.md"}`

## Documentation updates

- Record units outcomes, command results, versions and outstanding limitations in docs/engineering/deployment.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to deploy/media-core*.service and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
