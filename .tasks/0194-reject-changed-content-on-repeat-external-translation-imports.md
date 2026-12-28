# Task 0194 - Reject changed content on repeat external translation imports

State: blocked
Owner: none
Mode: mvp
Lane: implementation
Type: bugfix
Scope: internal,web,docs
Risk: medium
Parallel: false
Depends on: 0100
Tags: daily,library

## Goal

Compare normalized chapter numbers and exact text digests before reporting an external import as successful. Return a conflict for changed text under the occupied identity.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- internal/app/library_import.go
- internal/app/library_api.go
- internal/library/translations.go
- internal/library/import_external.go
- internal/library/import_external_test.go
- internal/httpapi/browser_library_test.go
- web/src/content/ContentPage.tsx

## Files allowed to edit

- .tasks/0194-reject-changed-content-on-repeat-external-translation-imports.md
- docs/implementation-plan.md
- docs/progress.md
- internal/library/import_external.go
- internal/library/import_external_test.go
- internal/httpapi/browser_library_test.go
- web/src/content/ContentPage.tsx
- web/src/content/content.test.tsx
- docs/web-ui.md

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- AGENTS.md
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Reproduce the first case on a disposable catalog and add a regression test.
2. Compare normalized chapter numbers and exact text digests before reporting an external import as successful. Return a conflict for changed text under the occupied identity.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- An exact replay, including reordered explicit chapter numbers, returns the same ID. Identical bytes on a different language stay independent.
- Duplicate effective numbers are rejected before storage. Keep the existing implicit numbering contract.
- A changed chapter, extra chapter or omission conflicts without replacing the first draft. A subsequent exact replay still succeeds.
- Session API returns 409 for a changed retry. The form keeps the attempted text, identifies its chapter-one limitation and does not show a false success.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? An exact replay, including reordered explicit chapter numbers, returns the same ID. Identical bytes on a different language stay independent.

## Counterexample searches

- A changed chapter, extra chapter or omission conflicts without replacing the first draft. A subsequent exact replay still succeeds.
- Session API returns 409 for a changed retry. The form keeps the attempted text, identifies its chapter-one limitation and does not show a false success.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"store","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/library ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"ui","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/content/content.test.tsx","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
- This is a narrow protection for the existing single imported version identity. Task 0139 still owns sibling versions, source alignment and manual ancestry. Task 0148 owns the complete editing workflow.
- block: The local host denies net.Interfaces in TestTrustedLANPrivateInterfaceHTTPSession. Repeat the unchanged store check on a LAN-capable runner. Import tests passed.
