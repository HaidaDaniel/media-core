# Task 0112 - Record scoped decisions for reader and translation requests

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: documentation
Type: docs
Scope: docs
Risk: medium
Parallel: true
Depends on: 0103
Tags: uml,w1,p0

## Goal

Record separate operator dispositions on reader, identity extension and a bounded request ledger. Specify allowed operations and compatibility for each. Refusal blocks only dependent capabilities. Do not permit inference by implication.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md

## Files allowed to edit

- docs/decisions.md
- docs/scope.md
- docs/architecture.md
- docs/unified-media-library/architecture/target-architecture.md
- .tasks/0112-record-scoped-decisions-for-reader-and-translation-requests.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- internal/**
- web/**
- cmd/**

## Steps

1. Read docs/decisions.md at ADR-0023. The existing scope explicitly excludes reader and remote translation queue.
2. Record separate operator dispositions on reader, identity extension and a bounded request ledger. Specify allowed operations and compatibility for each. Refusal blocks only dependent capabilities. Do not permit inference by implication.
3. Review every decision against the cited code. Require the actual operator decision. No runtime changes or application tests for this documentation contract.

## Acceptance criteria

- A negative disposition keeps the relevant feature blocked even if this decision record closes.
- Every decision links evidence from the operator
- Exclusions stay effective until explicitly superseded
- No implementation or invented consent
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for every decision links evidence from the operator / exclusions stay effective until explicitly superseded / no implementation or invented consent

## Review questions

- Does the change resolve this observable gap? The existing scope explicitly excludes reader and remote translation queue.

## Counterexample searches

- every decision links evidence from the operator / exclusions stay effective until explicitly superseded / no implementation or invented consent

## Verification

- `{"id":"decision","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Record an actual operator decision separately for reader, identity and ledger. A declined feature must remain disabled in dependent work.","evidenceRef":"docs/decisions.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"test -s docs/decisions.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/decisions.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/decisions.md"}`

## Documentation updates

- Record rfc outcomes, command results, versions and outstanding limitations in docs/decisions.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity small · lane J, independent acceptance.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/decisions.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Withdraw the proposal without changing runtime defaults.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
