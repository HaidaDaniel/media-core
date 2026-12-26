# Task 0140 - Store bounded translation requests and fenced execution attempts

State: todo
Owner: none
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0112,0136
Tags: uml,w2,p0

## Goal

After ledger approval persist explicit ordered membership and hashes, profile snapshot, request intent, attempt generation, per-key state, capability expiry and receipts. Add transactional claim and intent replay with a default disabled gate.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/store/migrations/0017_translation_version_identity.sql
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/store/migrations/*_translation_requests.sql
- internal/library/request*.go
- internal/library/attempt*.go
- internal/library/capability*.go
- internal/app/translation_request*.go
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- .tasks/0140-store-bounded-translation-requests-and-fenced-execution-attempts.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/store/migrations/0017_translation_version_identity.sql at translation_versions_identity_idx. A draft has no scheduling identity or resume state.
2. After ledger approval persist explicit ordered membership and hashes, profile snapshot, request intent, attempt generation, per-key state, capability expiry and receipts. Add transactional claim and intent replay with a default disabled gate.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Use existing source plus immutable positive number as the v1 key before 0120. Hold ambiguous labels or renumbering. Never infer order from a contiguous count.
- Two callers claim once
- Reused intent with different selection conflicts
- Reboot preserves partial completion
- Expired lease requires reconciliation before reissue
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for two callers claim once / reused intent with different selection conflicts / reboot preserves partial completion / expired lease requires reconciliation before reissue

## Review questions

- Does the change resolve this observable gap? A draft has no scheduling identity or resume state.

## Counterexample searches

- two callers claim once / reused intent with different selection conflicts / reboot preserves partial completion / expired lease requires reconciliation before reissue

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/store ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. After ledger approval persist explicit ordered membership and hashes, profile snapshot, request intent, attempt generation, per-key state, capability expiry and receipts. Add transactional claim and intent replay with a default disabled gate. Verify two callers claim once, reused intent with different selection conflicts, reboot preserves partial completion, expired lease requires reconciliation before reissue. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record intent outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_translation_requests.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
