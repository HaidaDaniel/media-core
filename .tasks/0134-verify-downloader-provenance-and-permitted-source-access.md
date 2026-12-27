# Task 0134 - Verify downloader provenance and permitted source access

State: doing
Owner: opencode-media-20261227
Mode: mvp
Lane: audit
Type: audit
Scope: docs
Risk: high
Parallel: false
Depends on: 0111
Tags: uml,w1,p0

## Goal

Identify existing installation and exact version before considering another copy. Verify package checksum and protocol, permission for catalog and text separately, supported cadence, rights and stop signals. Document eligible source or block live use.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/downloader-packaging.md
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- docs/unified-media-library/audit/nas-and-operations.md

## Files allowed to edit

- docs/unified-media-library/evidence/source-admission.md
- .tasks/0134-verify-downloader-provenance-and-permitted-source-access.md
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

1. Read docs/engineering/downloader-packaging.md at Operator decisions. The maintained fork differs from the integration candidate and live HTML access is restricted.
2. Identify existing installation and exact version before considering another copy. Verify package checksum and protocol, permission for catalog and text separately, supported cadence, rights and stop signals. Document eligible source or block live use.
3. Check the exact approved scope, device and recovery procedure before action. Report observed before and after states with versions and rollback evidence. No new unit code for this operator exercise.

## Acceptance criteria

- Unverified identity or permission keeps access off
- no live probe via automatic HTML
- Explicit allowed operations and evidence recorded before any launch
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Do not modify data or services beyond explicit operator authorization

## Required evidence

- Candidate SHA and sanitized proof for unverified identity or permission keeps access off / no live probe via automatic HTML / explicit allowed operations and evidence recorded before any launch

## Review questions

- Does the change resolve this observable gap? The maintained fork differs from the integration candidate and live HTML access is restricted.

## Counterexample searches

- unverified identity or permission keeps access off / no live probe via automatic HTML / explicit allowed operations and evidence recorded before any launch

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"report","command":"test -s docs/unified-media-library/evidence/source-admission.md && git diff --check HEAD~1 HEAD","evidenceRef":"docs/unified-media-library/evidence/source-admission.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/unified-media-library/evidence/source-admission.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"live","profile":"integration","instruction":"Operator authorization first. Identify existing installation and exact version before considering another copy. Verify package checksum and protocol, permission for catalog and text separately, supported cadence, rights and stop signals. Document eligible source or block live use. Verify unverified identity or permission keeps access off, no live probe via automatic HTML, explicit allowed operations and evidence recorded before any launch. Record versions, observed outcomes and limitations.","evidenceRef":"docs/unified-media-library/evidence/source-admission.md"}`

## Documentation updates

- Record admission outcomes, command results, versions and outstanding limitations in docs/unified-media-library/evidence/source-admission.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W1. Unified Media Library · media-core · P0 · complexity small · lane I, Linux systemd and recovery.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to docs/unified-media-library/evidence/source-admission.md and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Explicit operator approval of exact target and scope required. Stop on unexpected data or failed recovery.
- No mutation is authorized. End the inspection on uncertainty and retain a redacted observation.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
