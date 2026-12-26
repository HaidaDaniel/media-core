# Task 0175 - Witness stage A on three to five permitted chapters

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0173,0174,0125,0134
Tags: uml,w5,p1

## Goal

Obtain separate stage A authority. Pin three to five allowed chapters, perform one release check, bounded acquisition and manual profile selection. Inspect every published chapter and phone navigation before disabling dispatch.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/deployment.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/stage-a.md
- .tasks/0175-witness-stage-a-on-three-to-five-permitted-chapters.md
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

1. Read docs/engineering/deployment.md at Deployment qualification record. A single accepted chapter does not prove incremental ordering and navigation.
2. Obtain separate stage A authority. Pin three to five allowed chapters, perform one release check, bounded acquisition and manual profile selection. Inspect every published chapter and phone navigation before disabling dispatch.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- All keys accounted for and readable in order
- Zero unexpected calls
- Per chapter timings and resource peaks recorded
- Previous selection recoverable
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for all keys accounted for and readable in order / zero unexpected calls / per chapter timings and resource peaks recorded / previous selection recoverable

## Review questions

- Does the change resolve this observable gap? A single accepted chapter does not prove incremental ordering and navigation.

## Counterexample searches

- all keys accounted for and readable in order / zero unexpected calls / per chapter timings and resource peaks recorded / previous selection recoverable

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/stage-a.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/stage-a.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/stage-a.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Obtain separate stage A authority. Pin three to five allowed chapters, perform one release check, bounded acquisition and manual profile selection. Inspect every published chapter and phone navigation before disabling dispatch. Verify all keys accounted for and readable in order, zero unexpected calls, per chapter timings and resource peaks recorded, previous selection recoverable. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/stage-a.md"}`

## Documentation updates

- Record stagea outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/stage-a.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity medium · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/stage-a.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
