# Task 0168 - Export a verified selection as EPUB or plain text

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,tests,docs
Risk: medium
Parallel: true
Depends on: 0162
Tags: uml,w4,p2

## Goal

Freeze selected version and ordered keys. Generate bounded UTF-8 TXT and minimal EPUB with TOC, metadata and escaped chapter text. Return authenticated downloads, declare omissions before export. Keep JSON backup independent.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/export.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/app/book_export*.go
- internal/httpapi/book_export*.go
- internal/httpapi/browser_library.go
- tests/contracts/book_export*_test.go
- internal/app/mutation.go
- internal/library/book_export*.go
- tests/contracts/fixtures/web_mcp_inventory.json
- docs/engineering/web-mcp-matrix.md
- tests/contracts/web_mcp_inventory_test.go
- docs/decisions.md
- .tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/export.go at ExportFormatName. Database JSON and TA run export cannot represent the reader selection.
2. Freeze selected version and ordered keys. Generate bounded UTF-8 TXT and minimal EPUB with TOC, metadata and escaped chapter text. Return authenticated downloads, declare omissions before export. Keep JSON backup independent.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Require explicit export authorization distinct from reading and worker transfer. Deny missing or expired permission before emitting any bytes.
- Parse output offline for order and escaped text
- Missing chapter blocks silent partial output
- Stale revision refused
- No drafts or private metadata included
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for parse output offline for order and escaped text / missing chapter blocks silent partial output / stale revision refused / no drafts or private metadata included

## Review questions

- Does the change resolve this observable gap? Database JSON and TA run export cannot represent the reader selection.

## Counterexample searches

- parse output offline for order and escaped text / missing chapter blocks silent partial output / stale revision refused / no drafts or private metadata included

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/httpapi ./internal/library ./tests/contracts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record export outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Reconciled before claim. Bind explicit, expiring export permission to the verified selection and trusted owner through the shared service, with bounded inventory and publication access and the current parity contract. No live grants or UI changes.
- Milestone: W4. Unified Media Library · media-core · P2 · complexity complex · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/app/book_export*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
