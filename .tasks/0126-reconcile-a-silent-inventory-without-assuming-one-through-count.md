# Task 0126 - Reconcile a silent inventory without assuming one through count

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0122,0123
Tags: uml,w1,p0

## Goal

Read bounded inventory pages for one generation. Commit only complete observations. Map confirmed external keys and positive integer aliases. Compute missing, changed and removed separately, block ambiguous keys. Retain prior history on re-add.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/acquisition/watch.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- internal/store/migrations/0018_acquisition.sql
- internal/store/migrations/0022_chapter_keys.sql
- internal/app/export.go

## Files allowed to edit

- internal/store/migrations/0023_watch_inventory.sql
- internal/store/migrations_test.go
- internal/app/export.go
- internal/app/export_test.go
- tests/migrations/migrations_test.go
- internal/acquisition/snapshot*.go
- internal/acquisition/watch*.go
- internal/library/acquisition*.go
- internal/library/watch_links*.go
- tests/contracts/watcher*_test.go
- .tasks/0126-reconcile-a-silent-inventory-without-assuming-one-through-count.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/acquisition/watch.go at reconcileNumbers. Baseline CLI generates 1 through count and cannot express gaps.
2. Read bounded inventory pages for one generation. Commit only complete observations. Map confirmed external keys and positive integer aliases. Compute missing, changed and removed separately, block ambiguous keys. Retain prior history on re-add.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Use existing source plus immutable positive number as the v1 key before 0120. Hold ambiguous labels or renumbering. Never infer order from a contiguous count.
- 211 across pages with holes produces exact set
- Mixed generation forces reread
- Stale or partial snapshot cannot remove chapters
- Second apply empty
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for 211 across pages with holes produces exact set / mixed generation forces reread / stale or partial snapshot cannot remove chapters / second apply empty

## Review questions

- Does the change resolve this observable gap? Baseline CLI generates 1 through count and cannot express gaps.

## Counterexample searches

- 211 across pages with holes produces exact set / mixed generation forces reread / stale or partial snapshot cannot remove chapters / second apply empty

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/acquisition ./internal/library ./tests/contracts ./internal/store ./internal/app ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Read bounded inventory pages for one generation. Commit only complete observations. Map confirmed external keys and positive integer aliases. Compute missing, changed and removed separately, block ambiguous keys. Retain prior history on re-add. Verify 211 across pages with holes produces exact set, mixed generation forces reread, stale or partial snapshot cannot remove chapters, second apply empty. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record snapshot outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. The 0018 table overwrites each tombstone on reappearance and its updated_at is the local dirty-write fence. Use a separate additive migration for the last complete observation and per-key change history so source timestamps, removals, reappearance and stale replay remain distinguishable. Include ordered export, upgrade, retry and rollback evidence. Preserve the existing manual baseline CLI and immutable content.
- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/acquisition/snapshot*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
