# Task 0151 - Qualify one authorized real translation and publication

State: todo
Owner: none
Mode: mvp
Lane: testing
Type: test
Scope: docs
Risk: critical
Parallel: false
Depends on: 0150,0117,0180
Tags: uml,w2,p0

## Goal

Blocked until separate approval of TA release, profile, rights-cleared input and one chapter budget. Verify approved artifact and backup. Submit once via MC. Observe real endpoint, hashes and provenance. Review text manually before selecting the version. Stop further dispatch.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/translations.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/real-exchange.md
- .tasks/0151-qualify-one-authorized-real-translation-and-publication.md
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

1. Read internal/library/translations.go at ReadTranslationChapter. Mock inference cannot establish real submission, resource usage or a readable result.
2. Blocked until separate approval of TA release, profile, rights-cleared input and one chapter budget. Verify approved artifact and backup. Submit once via MC. Observe real endpoint, hashes and provenance. Review text manually before selecting the version. Stop further dispatch.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Check installed 0180 and separately authorized adapter identity first. No interaction with owner experiments.
- Exact input revision and returned bytes agree
- real run ID verified on assigned worker
- selection readable in MC review
- No new work after disable
- Report limitations and cost without text
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for exact input revision and returned bytes agree / real run ID verified on assigned worker / selection readable in MC review / no new work after disable / report limitations and cost without text

## Review questions

- Does the change resolve this observable gap? Mock inference cannot establish real submission and resource usage or a readable result.

## Counterexample searches

- exact input revision and returned bytes agree / real run ID verified on assigned worker / selection readable in MC review / no new work after disable / report limitations and cost without text

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/real-exchange.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/real-exchange.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/real-exchange.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Blocked until separate approval of TA release, profile, rights-cleared input and one chapter budget. Verify approved artifact and backup. Submit once via MC. Observe real endpoint, hashes and provenance. Review text manually before selecting the version. Stop further dispatch. Verify exact input revision and returned bytes agree, real run ID verified on assigned worker, selection readable in MC review, no new work after disable, report limitations and cost without text. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/real-exchange.md"}`

## Documentation updates

- Record live outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/real-exchange.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-E. Unified Media Library · media-core · P0 · complexity medium · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: pending:translator-agent:ta-admit. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/real-exchange.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
