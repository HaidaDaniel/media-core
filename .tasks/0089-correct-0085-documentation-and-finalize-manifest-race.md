# Task 0089 - Correct 0085 documentation and finalize manifest race

State: doing
Owner: opencode-unified-20261201
Mode: mvp
Lane: implementation
Scope: content,translations,tests,docs
Risk: medium
Parallel: false
Depends on: 0085
Tags: library,m1,translations,docs,concurrency

## Goal

Close the two release-readiness follow-ups left after task 0085: remove stale lifecycle/test claims from the completed 0085 contract, and remove the finalize/restore manifest race where a failed or concurrent translation finalize could rewrite an already-approved on-disk manifest back to draft while the database stays approved.

## Context files

- AGENTS.md
- docs/engineering/content-library.md
- docs/implementation-plan.md
- docs/progress.md
- internal/library/translations.go
- internal/library/path_security_test.go
- .tasks/0085-expose-authenticated-library-api-and-translation-versions.md

## Files allowed to edit

- internal/library/**
- tests/**
- docs/engineering/content-library.md
- docs/implementation-plan.md
- docs/progress.md
- .tasks/0085-expose-authenticated-library-api-and-translation-versions.md
- .tasks/0089-correct-0085-documentation-and-finalize-manifest-race.md

## Files forbidden to edit

- AGENTS.md
- .agentic/config.json
- web/**
- deploy/**
- .github/workflows/**
- release/**
- go.mod
- go.sum
- docs/proposals/**

## Steps

1. Correct the completed 0085 task notes so they no longer claim the task is unstarted or that its verification commands do not yet pass; keep the contract history intact.
2. Restructure translation finalize so only the transaction that wins the draft-to-approved compare-and-swap writes the approved manifest; a loser is an idempotent read and never rewrites files.
3. On a transaction failure after the winner wrote the approved manifest, restore the draft manifest only for that winner; never let a stale finalize overwrite a concurrently approved manifest.
4. Add a focused regression test for concurrent finalize and the winner/rollback manifest sequence, and keep the existing symlink finalize failure test green.
5. Record the corrected documentation and verification in docs/progress.md when the task lifecycle changes.

## Acceptance criteria

- 0085's task file no longer contains stale “unstarted/unclaimed” implementation claims.
- Concurrent finalize still returns one approved version and every caller succeeds idempotently.
- A loser never writes translation.json; a failed winner restores draft and never reverts a manifest approved by another finalizer.
- Existing translation finalize, symlink containment, idempotency and full library tests remain green.

## Invariants

- The database is authoritative for translation status.
- The manifest is derived state, never a second source of truth.
- Translation versions and their chapters remain append-only after approval.

## Review questions

- Can a losing or failed finalize ever rewrite a manifest that belongs to an approved version?
- Is the winning finalize still atomic between manifest and database where it matters?
- Does the documentation accurately describe the completed 0085 state without rewriting history?

## Counterexample searches

- Race many finalizers and assert one approval, one approved manifest and no draft regression.
- Fail the transaction after the manifest write and assert the winner restores draft.
- Replace the version directory with a symlink and assert finalize still fails closed.

## Verification

- `{"id":"finalize-manifest","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/library/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`

## Documentation updates

- .tasks/0085: correct stale completed-task notes.
- docs/engineering/content-library.md: note the winner-only manifest rule.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M1. Follow-up to 0085; independent of M3 acquisition behavior.
- Unstarted implementation contract. Tests/commands above are to be made runnable by this task; none is claimed to pass today.
