# Task 0182 - Choose a staged book and edition without entering internal IDs

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web
Risk: medium
Parallel: true
Depends on: 0132,0128
Tags: uml,w1,p1

## Goal

Expose a bounded authenticated inbox picker with safe display names and opaque handles. Offer create or search existing edition through current catalog services. Carry confirmed source context from Work and Edition into Content. Require preview again on any target change.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- web/src/content/ContentPage.tsx
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/integration-contracts.md
- web/src/add/addApi.ts
- web/src/library/libraryApi.ts
- web/src/reader/OriginalLinks.tsx
- internal/library/inbox_confirmation.go
- docs/engineering/content-library.md

## Files allowed to edit

- web/src/reader/OriginalLinks.tsx
- web/src/work/WorkPage.test.tsx
- web/e2e/watchFixture.ts
- docs/engineering/content-library.md
- internal/library/inbox*.go
- internal/app/library_import*.go
- internal/httpapi/browser_library*.go
- web/src/content/ContentPage*
- web/src/content/content*
- web/src/content/Inbox*
- web/src/edition/EditionPage.tsx
- web/src/edition/*.test.tsx
- web/src/work/WorkPage.tsx
- web/e2e/content*.ts
- .tasks/0182-choose-a-staged-book-and-edition-without-entering-internal-ids.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read web/src/content/ContentPage.tsx at ContentPage. The import preview is useful only after typing an inbox entry and edition identifiers. This excludes the phone workflow.
2. Expose a bounded authenticated inbox picker with safe display names and opaque handles. Offer create or search existing edition through current catalog services. Carry confirmed source context from Work and Edition into Content. Require preview again on any target change.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. Drive the mounted view and verify the client payload plus visible error recovery through Playwright.

## Acceptance criteria

- no path or raw ID input for local add and attach
- Ambiguous targets need confirmation
- Missing or replaced file cannot publish
- Work and edition return links remain stable
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access

## Required evidence

- Candidate SHA and sanitized proof for no path or raw ID input for local add and attach / ambiguous targets need confirmation / missing or replaced file cannot publish / work and edition return links remain stable

## Review questions

- Does the change resolve this observable gap? The import preview is useful only after typing an inbox entry and edition identifiers. This excludes the phone workflow.

## Counterexample searches

- no path or raw ID input for local add and attach / ambiguous targets need confirmation / missing or replaced file cannot publish / work and edition return links remain stable

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/app ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"local-2","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec playwright test","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record picker outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Execution clarification before claim. Reuse the existing per-edition source fetch in OriginalLinks from Work and Edition. Add the stable Content link beside each source and test its route. Allow the shared temporary E2E fixture to simulate staged replacements. Document the session picker, safe limits and retries. No reader, catalog or watch contract changes.
- Milestone: W1. Unified Media Library · media-core · P1 · complexity medium · lane C, React TypeScript and accessibility.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/library/inbox*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
