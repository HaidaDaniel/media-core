# Task 0117 - Stage Safe storage and validate the installed catalog rollout

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: deployment
Type: deployment
Scope: docs
Risk: critical
Parallel: false
Depends on: 0116,0113,0181
Tags: uml,w1,p0

## Goal

Authorize exact artifact separately. Copy verified content to Safe without moving originals. Rehearse explicit migration on a copy before maintenance. Switch the matched service pair only on success. Keep timers, external acquisition and TA off. Verify local phone access.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/nas-baseline.md
- .tasks/0117-stage-safe-storage-and-validate-the-installed-catalog-rollout.md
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

1. Read docs/engineering/deployment.md at Upgrading. The installed MC may lack the production bearer routes and enabled content root.
2. Authorize exact artifact separately. Copy verified content to Safe without moving originals. Rehearse explicit migration on a copy before maintenance. Switch the matched service pair only on success. Keep timers, external acquisition and TA off. Verify local phone access.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Catalog and existing non-book history intact
- Browser session and bearer isolation verified with disposable data
- Remount and restart safe
- Restore previous pair on failed smoke
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The deployed environment may restart or contain configuration from a prior version.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for catalog and existing non-book history intact / browser session and bearer isolation verified with disposable data / remount and restart safe / restore previous pair on failed smoke

## Review questions

- Does the change resolve this observable gap? The installed MC may lack the production bearer routes and enabled content root.

## Counterexample searches

- catalog and existing non-book history intact / browser session and bearer isolation verified with disposable data / remount and restart safe / restore previous pair on failed smoke

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/nas-baseline.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/nas-baseline.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/nas-baseline.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Authorize exact artifact separately. Copy verified content to Safe without moving originals. Rehearse explicit migration on a copy before maintenance. Switch the matched service pair only on success. Keep timers, external acquisition and TA off. Verify local phone access. Verify catalog and existing non-book history intact, browser session and bearer isolation verified with disposable data, remount and restart safe, restore previous pair on failed smoke. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/nas-baseline.md"}`

## Documentation updates

- Record nasbase outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/nas-baseline.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/nas-baseline.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
