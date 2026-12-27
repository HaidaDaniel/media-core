# Task 0129 - Request sparse downloads and recover a failed job by identity

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: high
Parallel: true
Depends on: 0126,0119,0118
Tags: uml,w1,p0

## Goal

Add session operations for confirmed all or missing or selected sets, per-source paged runs and explicit retry with intent token. Reuse leases and dedupe active manual and automatic overlaps. Fence terminal stale attempts.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/downloads.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/library/acquisition*.go
- internal/library/downloads*.go
- internal/app/library_api*.go
- internal/httpapi/browser_library*.go
- internal/httpapi/download*.go
- .tasks/0129-request-sparse-downloads-and-recover-a-failed-job-by-identity.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/downloads.go at CreateAcquisitionJob. Existing refresh and job-by-ID cannot show history or start a new intentional refresh reliably.
2. Add session operations for confirmed all or missing or selected sets, per-source paged runs and explicit retry with intent token. Reuse leases and dedupe active manual and automatic overlaps. Fence terminal stale attempts.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Race detach and revoke between list, claim and commit. No obsolete attempt may publish. Recover the post-publication pre-finish gap by matching immutable results.
- Second identical request returns the same job
- Fresh explicit refresh is distinct
- Retry excludes already verified bytes
- Cross-edition reads rejected
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for second identical request returns the same job / fresh explicit refresh is distinct / retry excludes already verified bytes / cross-edition reads rejected

## Review questions

- Does the change resolve this observable gap? Existing refresh and job-by-ID cannot show history or start a new intentional refresh reliably.

## Counterexample searches

- second identical request returns the same job / fresh explicit refresh is distinct / retry excludes already verified bytes / cross-edition reads rejected

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Add session operations for confirmed all or missing or selected sets, per-source paged runs and explicit retry with intent token. Reuse leases and dedupe active manual and automatic overlaps. Fence terminal stale attempts. Verify second identical request returns the same job, fresh explicit refresh is distinct, retry excludes already verified bytes, cross-edition reads rejected. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record jobapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/downloads*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
