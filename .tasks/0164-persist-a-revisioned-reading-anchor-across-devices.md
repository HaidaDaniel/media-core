# Task 0164 - Persist a revisioned reading anchor across devices

State: review
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,docs
Risk: high
Parallel: true
Depends on: 0120,0160
Tags: uml,w4,p1

## Goal

Store per-edition current key, version, text digest, paragraph and offset with expected revision. Record completed keys separately for bounded planning. Update existing progress only on intentional transitions. Expose session load and CAS save.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/progress.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/store/migrations/*_reading_anchor.sql
- internal/store/reading_anchor*.go
- internal/app/reading_anchor*.go
- internal/app/progress*.go
- internal/httpapi/reader*.go
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- internal/httpapi/browser_library.go
- internal/store/progress.go
- internal/store/change_log.go
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- docs/engineering/web-mcp-matrix.md
- .tasks/0164-persist-a-revisioned-reading-anchor-across-devices.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/progress.go at RecordProgress. Edition unit history has no safe paragraph anchor or cross-device conflict handling.
2. Store per-edition current key, version, text digest, paragraph and offset with expected revision. Record completed keys separately for bounded planning. Update existing progress only on intentional transitions. Expose session load and CAS save.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary. Upgrade a populated previous schema twice. Prove rollback on migration failure and retained rows after reopen.

## Acceptance criteria

- Two devices conflict instead of last-write loss
- Backward reread explicit
- Reopening preserves anchor
- Changed hash requires relocation
- Anime history unchanged
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Input data may contain older valid representations and partial prior work.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; append one unused migration after inspecting the integrated ledger. Include schema pin and export coverage; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for two devices conflict instead of last-write loss / backward reread explicit / reopening preserves anchor / changed hash requires relocation / anime history unchanged

## Review questions

- Does the change resolve this observable gap? Edition unit history has no safe paragraph anchor or cross-device conflict handling.

## Counterexample searches

- two devices conflict instead of last-write loss / backward reread explicit / reopening preserves anchor / changed hash requires relocation / anime history unchanged

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/httpapi ./tests/migrations ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Store per-edition current key, version, text digest, paragraph and offset with expected revision. Record completed keys separately for bounded planning. Update existing progress only on intentional transitions. Expose session load and CAS save. Verify two devices conflict instead of last-write loss, backward reread explicit, reopening preserves anchor, changed hash requires relocation, anime history unchanged. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record anchors outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Before claim, reconcile with ADR-0028, 0198 and 0206. Register the session routes in browser_library.go, share progress writes within the transaction and account for the routes in the parity inventory. No MCP writer until 0237.
- Milestone: W4. Unified Media Library · media-core · P1 · complexity medium · lane G, reader and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/migrations/*_reading_anchor.sql and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Return to the verified prior binary and matching snapshot. Preserve failed evidence separately.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
