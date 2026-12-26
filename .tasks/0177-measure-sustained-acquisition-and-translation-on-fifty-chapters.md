# Task 0177 - Measure sustained acquisition and translation on fifty chapters

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0176
Tags: uml,w5,p1

## Goal

Authorize fifty total chapters. Bound concurrency and request cadence. Capture interval throughput, p95, temperature where available, storage, memory and retry budget. Compare first and last windows under the same workload.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/load-profile.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/stage-c.md
- .tasks/0177-measure-sustained-acquisition-and-translation-on-fifty-chapters.md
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

1. Read docs/engineering/load-profile.md at load. No sustained hardware measurements support unattended work.
2. Authorize fifty total chapters. Bound concurrency and request cadence. Capture interval throughput, p95, temperature where available, storage, memory and retry budget. Compare first and last windows under the same workload.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- All fifty validated or explicitly held with no automatic pass
- Retained free space and resource limits
- No unbounded queue growth
- No silent quality warnings
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for all fifty validated or explicitly held with no automatic pass / retained free space and resource limits / no unbounded queue growth / no silent quality warnings

## Review questions

- Does the change resolve this observable gap? No sustained hardware measurements support unattended work.

## Counterexample searches

- all fifty validated or explicitly held with no automatic pass / retained free space and resource limits / no unbounded queue growth / no silent quality warnings

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/stage-c.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/stage-c.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/stage-c.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Authorize fifty total chapters. Bound concurrency and request cadence. Capture interval throughput, p95, temperature where available, storage, memory and retry budget. Compare first and last windows under the same workload. Verify all fifty validated or explicitly held with no automatic pass, retained free space and resource limits, no unbounded queue growth, no silent quality warnings. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/stage-c.md"}`

## Documentation updates

- Record stagec outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/stage-c.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity complex · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/stage-c.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
