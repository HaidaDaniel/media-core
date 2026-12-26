# Task 0141 - Serve assigned immutable inputs to a scoped worker

State: todo
Owner: none
Mode: mvp
Lane: security
Type: security
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0140
Tags: uml,w2,p0

## Goal

Introduce a dedicated scope and capability advertisement with opaque JA-RU profiles, TTL and controls. Authenticate worker identity and atomically issue assignment, lease and only assigned snapshot bytes. Keep execution off unless explicitly configured.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/store/api_keys.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/store/api_keys*.go
- internal/cli/apikey*.go
- internal/httpapi/library_api*.go
- internal/httpapi/translation_worker*.go
- internal/app/translation_worker*.go
- tests/contracts/translation*_test.go
- .tasks/0141-serve-assigned-immutable-inputs-to-a-scoped-worker.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/store/api_keys.go at NormalizeScopes. Existing bearer library access is wider than one worker assignment.
2. Introduce a dedicated scope and capability advertisement with opaque JA-RU profiles, TTL and controls. Authenticate worker identity and atomically issue assignment, lease and only assigned snapshot bytes. Keep execution off unless explicitly configured.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Check permission to transfer separately from reading and export. Missing or expired authorization yields zero source bytes for the worker.
- Bind every worker operation to a restoration epoch independent of the restored DB. Reject replay across epochs even with identical generation and key.
- Browser and wrong worker denied
- Old scopes unchanged
- Unassigned key cannot be read
- Stale profile cannot start
- Lost claim reply recovers same attempt
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- Inputs, callers, and dependencies may be malicious or compromised.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; no pipeline internals or automatic dispatch

## Required evidence

- Candidate SHA and sanitized proof for browser and wrong worker denied / old scopes unchanged / unassigned key cannot be read / stale profile cannot start / lost claim reply recovers same attempt

## Review questions

- Does the change resolve this observable gap? Existing bearer library access is wider than one worker assignment.

## Counterexample searches

- browser and wrong worker denied / old scopes unchanged / unassigned key cannot be read / stale profile cannot start / lost claim reply recovers same attempt

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/cli ./internal/app ./internal/httpapi ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Introduce a dedicated scope and capability advertisement with opaque JA-RU profiles, TTL and controls. Authenticate worker identity and atomically issue assignment, lease and only assigned snapshot bytes. Keep execution off unless explicitly configured. Verify browser and wrong worker denied, old scopes unchanged, unassigned key cannot be read, stale profile cannot start, lost claim reply recovers same attempt. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record taapi outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W2-A. Unified Media Library · media-core · P0 · complexity complex · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/store/api_keys*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
