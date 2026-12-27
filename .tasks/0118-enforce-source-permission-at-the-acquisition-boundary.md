# Task 0118 - Enforce source permission at the acquisition boundary

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal,tests,docs
Risk: high
Parallel: true
Depends on: 0098
Tags: uml,w1,p0

## Goal

Require an operator-controlled admission for this provider and purpose before downloader execution in all entry paths. Deny by default including stale queued work. Provide explicit injected synthetic mode in tests and expose a safe unavailable reason.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/acquisition/engine.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/engineering/downloader-packaging.md
- internal/app/library_api.go

## Files allowed to edit

- internal/app/library_api.go
- docs/engineering/downloader-packaging.md
- tests/integration/run-qualification.sh
- internal/runtime/runtime*.go
- internal/acquisition/engine*.go
- internal/acquisition/downloader*.go
- internal/acquisition/permission*.go
- internal/config/config*.go
- internal/cli/acquisition*.go
- internal/httpapi/library_api*.go
- tests/acceptance/acquire_tick_test.go
- .tasks/0118-enforce-source-permission-at-the-acquisition-boundary.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/acquisition/engine.go at RunJob. A configured Node path alone does not establish permission to fetch the text.
2. Require an operator-controlled admission for this provider and purpose before downloader execution in all entry paths. Deny by default including stale queued work. Provide explicit injected synthetic mode in tests and expose a safe unavailable reason.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Test HTTP runtime and CLI construction independently. Allow the synthetic downloader only in the isolated qualification.
- CLI and API and tick denial cause zero calls
- Revocation survives restart
- Local inbox and fixture qualification remain usable
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for CLI and API and tick denial cause zero calls / revocation survives restart / local inbox and fixture qualification remain usable

## Review questions

- Does the change resolve this observable gap? A configured Node path alone does not establish permission to fetch the text.

## Counterexample searches

- CLI and API and tick denial cause zero calls / revocation survives restart / local inbox and fixture qualification remain usable

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/acquisition ./internal/config ./internal/cli ./internal/httpapi ./tests/acceptance ./internal/runtime","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Require an operator-controlled admission for this provider and purpose before downloader execution in all entry paths. Deny by default including stale queued work. Provide explicit injected synthetic mode in tests and expose a safe unavailable reason. Verify CLI and API and tick denial cause zero calls, revocation survives restart, local inbox and fixture qualification remain usable. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record permission outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. The machine RunLibraryDownloadJob path replaces ErrNotReady with a generic version message. Keep not_ready and add the typed permission mapping at this shared application boundary. Document operator controlled opt-in, revocation and synthetic qualification.
- Milestone: W1. Unified Media Library · media-core · P0 · complexity medium · lane A, Go SQLite and transactional recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/acquisition/engine*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
