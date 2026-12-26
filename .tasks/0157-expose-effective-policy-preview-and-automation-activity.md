# Task 0157 - Expose effective policy preview and automation activity

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: true
Depends on: 0154,0156,0155
Tags: uml,w3,p1

## Goal

Add strict session read, preview and CAS update for effective policy. Include next actions, conflicts, remaining budget and paged activity from existing durable records. Offer pause and targeted retry without changing progress.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/activity.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md
- docs/unified-media-library/product/automation-policies.md

## Files allowed to edit

- internal/httpapi/browser_library*.go
- internal/httpapi/automation*.go
- internal/app/activity*.go
- internal/app/automation*.go
- internal/app/policy*.go
- internal/store/activity*.go
- .tasks/0157-expose-effective-policy-preview-and-automation-activity.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/activity.go at activityFingerprint. Users lack an explanation for idle or blocked work.
2. Add strict session read, preview and CAS update for effective policy. Include next actions, conflicts, remaining budget and paged activity from existing durable records. Offer pause and targeted retry without changing progress.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Preview never enqueues
- Omitted profile disables dispatch
- Retry after lost response idempotent
- Explanations survive restart
- No worker secret appears
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for preview never enqueues / omitted profile disables dispatch / retry after lost response idempotent / explanations survive restart / no worker secret appears

## Review questions

- Does the change resolve this observable gap? Users lack an explanation for idle or blocked work.

## Counterexample searches

- preview never enqueues / omitted profile disables dispatch / retry after lost response idempotent / explanations survive restart / no worker secret appears

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/app ./internal/store","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record policyapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W3. Unified Media Library · media-core · P1 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/httpapi/browser_library*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
