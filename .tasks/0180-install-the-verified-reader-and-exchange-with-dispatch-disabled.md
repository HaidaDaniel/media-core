# Task 0180 - Install the verified reader and exchange with dispatch disabled

State: todo
Owner: none
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0150,0163,0117
Tags: uml,w2,p0

## Goal

After exact artifact approval rehearse paired restore, compare installed build with reviewed MC SHA, update only if needed and prove content and reader compatibility on NAS. Reconcile epochs, revoke test credentials and keep worker disabled. Do not install TA or issue real assignments.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/reader-exchange-install.md
- .tasks/0180-install-the-verified-reader-and-exchange-with-dispatch-disabled.md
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

1. Read docs/engineering/deployment.md at Upgrading. W1 may precede the reviewed reader and exchange build. A mock cannot attest installed compatibility.
2. After exact artifact approval rehearse paired restore, compare installed build with reviewed MC SHA, update only if needed and prove content and reader compatibility on NAS. Reconcile epochs, revoke test credentials and keep worker disabled. Do not install TA or issue real assignments.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Restart sees recorded edition history
- Reader opens the verified original
- No worker activity after rollout
- Wrong scope denied
- Old matched pair available on failed check
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for restart sees recorded edition history / reader opens the verified original / no worker activity after rollout / wrong scope denied / old matched pair available on failed check

## Review questions

- Does the change resolve this observable gap? W1 may precede the reviewed reader and exchange build. A mock cannot attest installed compatibility.

## Counterexample searches

- restart sees recorded edition history / reader opens the verified original / no worker activity after rollout / wrong scope denied / old matched pair available on failed check

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/reader-exchange-install.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/reader-exchange-install.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/reader-exchange-install.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. After exact artifact approval rehearse paired restore, compare installed build with reviewed MC SHA, update only if needed and prove content and reader compatibility on NAS. Reconcile epochs, revoke test credentials and keep worker disabled. Do not install TA or issue real assignments. Verify restart sees recorded edition history, reader opens the verified original, no worker activity after rollout, wrong scope denied, old matched pair available on failed check. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/reader-exchange-install.md"}`

## Documentation updates

- Record cutover outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/reader-exchange-install.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-E. Unified Media Library · media-core · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/reader-exchange-install.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
