# Task 0152 - Persist one effective automation policy per source and edition

State: todo
Owner: none
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0119,0140
Tags: uml,w3,p1

## Goal

Persist versioned defaults, book overrides, snapshot watermark, previous selection on pause, language, pinned profile and bounded budgets. Project existing acquisition settings without introducing two independent writers.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/acquisition.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/store/migrations/*_automation_policy.sql
- internal/library/policy*.go
- internal/library/acquisition*.go
- internal/app/policy*.go
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- .tasks/0152-persist-one-effective-automation-policy-per-source-and-edition.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/acquisition.go at SetAcquisitionPolicy. Acquisition enabled and mode cannot represent eight lifecycle choices.
2. Persist versioned defaults, book overrides, snapshot watermark, previous selection on pause, language, pinned profile and bounded budgets. Project existing acquisition settings without introducing two independent writers.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Eight modes resolve deterministically
- Legacy manual remains manual
- Stale write conflicts
- Global stop dominates all modes
- Resume retains the previous watermark
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage

## Required evidence

- Candidate SHA and sanitized proof for eight modes resolve deterministically / legacy manual remains manual / stale write conflicts / global stop dominates all modes / resume retains the previous watermark

## Review questions

- Does the change resolve this observable gap? Acquisition enabled and mode cannot represent eight lifecycle choices.

## Counterexample searches

- eight modes resolve deterministically / legacy manual remains manual / stale write conflicts / global stop dominates all modes / resume retains the previous watermark

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/store ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Persist versioned defaults, book overrides, snapshot watermark, previous selection on pause, language, pinned profile and bounded budgets. Project existing acquisition settings without introducing two independent writers. Verify eight modes resolve deterministically, legacy manual remains manual, stale write conflicts, global stop dominates all modes, resume retains the previous watermark. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record policy outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_automation_policy.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
