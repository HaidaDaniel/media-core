# Task 0178 - Prove daily reading and replenishment on a hundred or more chapters

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0177
Tags: uml,w5,p1

## Goal

Authorize 100 or more available keys with an explicit cap. Read across phone and desktop, advance confirmed position, pause, restart and resume. Observe multiple replenishment cycles and latest restore point. Never schedule the entire book just for the test.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/progress.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/stage-d.md
- .tasks/0178-prove-daily-reading-and-replenishment-on-a-hundred-or-more-chapters.md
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

1. Read internal/app/progress.go at RecordProgress. Long-term cross-device reading and read-ahead remain unqualified.
2. Authorize 100 or more available keys with an explicit cap. Read across phone and desktop, advance confirmed position, pause, restart and resume. Observe multiple replenishment cycles and latest restore point. Never schedule the entire book just for the test.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Readable window stays bounded
- Completed work never repeated
- Positions and corrections survive restart
- No hidden full-book demand
- Measurements cover multiple timer cycles
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for readable window stays bounded / completed work never repeated / positions and corrections survive restart / no hidden full-book demand / measurements cover multiple timer cycles

## Review questions

- Does the change resolve this observable gap? Long-term cross-device reading and read-ahead remain unqualified.

## Counterexample searches

- readable window stays bounded / completed work never repeated / positions and corrections survive restart / no hidden full-book demand / measurements cover multiple timer cycles

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/stage-d.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/stage-d.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/stage-d.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Authorize 100 or more available keys with an explicit cap. Read across phone and desktop, advance confirmed position, pause, restart and resume. Observe multiple replenishment cycles and latest restore point. Never schedule the entire book just for the test. Verify readable window stays bounded, completed work never repeated, positions and corrections survive restart, no hidden full-book demand, measurements cover multiple timer cycles. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/stage-d.md"}`

## Documentation updates

- Record staged outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/stage-d.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P1 · complexity complex · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/stage-d.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
