# Task 0132 - Bind inbox confirmation to the previewed file and edition

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: bugfix
Type: bugfix
Scope: internal,web
Risk: medium
Parallel: true
Depends on: 0099
Tags: uml,w1,p1

## Goal

Issue bounded identity digest for preview and require same bytes and edition on UI confirmation. Invalidate stale preview and ignore out of order replies. Preserve existing CLI dry run.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/library/import_external.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- internal/app/contracts.go
- internal/library/inbox.go
- docs/engineering/content-library.md

## Files allowed to edit

- internal/app/contracts.go
- web/e2e/reader.spec.ts
- web/e2e/watch.spec.ts
- web/e2e/watchFixture.ts
- docs/engineering/content-library.md
- internal/library/import_external*.go
- internal/library/inbox*.go
- internal/app/library_import*.go
- internal/httpapi/browser_library*.go
- web/src/content/ContentPage.tsx
- web/src/content/content*
- web/e2e/content*.ts
- .tasks/0132-bind-inbox-confirmation-to-the-previewed-file-and-edition.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/library/import_external.go at PreviewInboxImport. Changing the inbox name after preview can confirm the wrong file or duplicate override.
2. Issue bounded identity digest for preview and require same bytes and edition on UI confirmation. Invalidate stale preview and ignore out of order replies. Preserve existing CLI dry run.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- preview A then select B refuses stale confirmation
- Changed bytes under same name require preview
- Valid repeated submit replays once
- Record the observed result and a negative or interrupted case for independent review.

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for preview A then select B refuses stale confirmation / changed bytes under same name require preview / valid repeated submit replays once

## Review questions

- Does the change resolve this observable gap? Changing the inbox name after preview can confirm the wrong file or duplicate override.

## Counterexample searches

- preview A then select B refuses stale confirmation / changed bytes under same name require preview / valid repeated submit replays once

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record inbox outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. BrowserImportInbox is in internal/app/contracts.go. Require the bound preview there for session writes while retaining the CLI. Migrate the two other direct browser import seed calls and use the existing disposable watch fixture for a file replacement test. Document the stricter session contract and recovery.
- Milestone: W1. Unified Media Library · media-core · P1 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/import_external*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
