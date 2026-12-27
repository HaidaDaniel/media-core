# Task 0123 - Connect Media Core to the existing watcher MCP tools

State: doing
Owner: codex-uml-mc-w1
Mode: mvp
Lane: integration
Type: provider-integration
Scope: internal,tests
Risk: high
Parallel: true
Depends on: 0121
Tags: uml,w1,p0

## Goal

Use the pinned Go MCP SDK with operator endpoint and secret reference. Limit to list, show, add, pause, resume, interval, list_events and inventory by capability. Bound deadlines and payloads. Convert tool errors and partial results to typed outcomes.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/cli/acquisition.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- internal/watcher/*.go
- internal/config/config*.go
- tests/contracts/watcher*_test.go
- .tasks/0123-connect-media-core-to-the-existing-watcher-mcp-tools.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/cli/acquisition.go at acquireTickEvents. The existing CLI sync command reads events but cannot manage watches under the separate NAS UID.
2. Use the pinned Go MCP SDK with operator endpoint and secret reference. Limit to list, show, add, pause, resume, interval, list_events and inventory by capability. Bound deadlines and payloads. Convert tool errors and partial results to typed outcomes.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- If list_watches stops at 200, reconcile an ambiguous add with explicit get_watch by ID or hold for review. Never create another watch on an inconclusive lookup.
- loopback SDK stub round-trips fixtures
- Write-disabled is explicit
- Unavailable tools do not trigger alternate shell execution
- Timeout after add reconciles by identity
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- The external provider can be slow, unavailable, or return malformed data.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for loopback SDK stub round-trips fixtures / write-disabled is explicit / unavailable tools do not trigger alternate shell execution / timeout after add reconciles by identity

## Review questions

- Does the change resolve this observable gap? The existing CLI sync command reads events but cannot manage watches under the separate NAS UID.

## Counterexample searches

- loopback SDK stub round-trips fixtures / write-disabled is explicit / unavailable tools do not trigger alternate shell execution / timeout after add reconciles by identity

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/watcher ./internal/config ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Use isolated fixtures. Use the pinned Go MCP SDK with operator endpoint and secret reference. Limit to list, show, add, pause, resume, interval, list_events and inventory by capability. Bound deadlines and payloads. Convert tool errors and partial results to typed outcomes. Verify loopback SDK stub round-trips fixtures, write-disabled is explicit, unavailable tools do not trigger alternate shell execution, timeout after add reconciles by identity. Record versions, observed outcomes and limitations.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record mcp outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity complex · lane D, Go watcher and SDK.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/watcher/*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
