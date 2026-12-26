# Task 0173 - Witness the first real book in the installed mobile reader

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0151,0163,0135
Tags: uml,w5,p0

## Goal

With approval trace a permitted source through the installed watch, acquisition, reviewed real translation and selection to mobile reading. Reuse the exact qualifying run from W2 where possible. No additional dispatch without budget.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/App.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/first-book.md
- .tasks/0173-witness-the-first-real-book-in-the-installed-mobile-reader.md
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

1. Read web/src/App.tsx at App. Separate component evidence does not prove the same chapter is readable on the phone.
2. With approval trace a permitted source through the installed watch, acquisition, reviewed real translation and selection to mobile reading. Reuse the exact qualifying run from W2 where possible. No additional dispatch without budget.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Verify that the installed candidate includes W1 acquisition and the approved W2 and W4 build together. Never downgrade a later matched pair.
- One correlated book and key across all identifiers
- readable original and Russian version on phone
- Replay causes no duplicate
- Owner records acceptance or gaps
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for one correlated book and key across all identifiers / readable original and Russian version on phone / replay causes no duplicate / owner records acceptance or gaps

## Review questions

- Does the change resolve this observable gap? Separate component evidence does not prove the same chapter is readable on the phone.

## Counterexample searches

- one correlated book and key across all identifiers / readable original and Russian version on phone / replay causes no duplicate / owner records acceptance or gaps

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/first-book.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/first-book.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/first-book.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. With approval trace a permitted source through the installed watch, acquisition, reviewed real translation and selection to mobile reading. Reuse the exact qualifying run from W2 where possible. No additional dispatch without budget. Verify one correlated book and key across all identifiers, readable original and Russian version on phone, replay causes no duplicate, owner records acceptance or gaps. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/first-book.md"}`

## Documentation updates

- Record book outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/first-book.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W5. Unified Media Library · media-core · P0 · complexity medium · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/first-book.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
