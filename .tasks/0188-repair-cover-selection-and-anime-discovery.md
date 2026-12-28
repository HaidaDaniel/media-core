# Task 0188 - Repair cover selection and anime discovery

State: review
Owner: codex-covers
Mode: mvp
Lane: implementation
Type: bugfix
Scope: artwork,web,docs
Risk: high
Parallel: false
Depends on: 0080
Tags: ui,covers,hotfix

## Goal

Restore explicit cover selection on existing works and preview discovery for anime and manga on vdndisk.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/artwork-providers.md
- internal/artwork/adapters.go
- internal/artwork/service.go
- internal/httpapi/artwork.go
- web/src/artwork/artworkApi.ts
- web/src/artwork/FindMissingCovers.tsx
- web/src/library/LibraryPage.tsx

## Files allowed to edit

- .tasks/0188-repair-cover-selection-and-anime-discovery.md
- docs/implementation-plan.md
- docs/progress.md
- docs/engineering/artwork-providers.md
- internal/artwork/adapters.go
- internal/artwork/artwork_test.go
- internal/artwork/service.go
- internal/httpapi/artwork_test.go
- web/src/library/LibraryPage.tsx
- web/src/library/LibraryView.test.tsx
- web/src/artwork/FindMissingCovers.tsx
- web/src/artwork/FindMissingCovers.test.tsx

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- narou-transfer/**

## Steps

1. Reproduce the UI failure and current provider shape
2. Fix the batch work contract and immediate library feedback
3. Update Kitsu and Shikimori adapters and tests
4. Verify a release in Chromium
5. After independent review push and deploy the exact candidate with rollback and verify

## Acceptance criteria

- Batch results expose id title and kind in lower case and retain cursor behavior
- Confirmed selection updates the right card and remaining count
- Realistic provider fixtures produce selectable preview URLs with unchanged restrictions
- Check the installed build on public draft examples only

## Correctness assumptions

- A reproducer or captured failing observation is usually available but not universally deterministic or economical.
- A plausible hypothesis and a successful patch alone do not establish root cause.

## Invariants

- Explicit selection and replacement consent
- No personal titles sent to providers by verification
- No dependency or data migration or service configuration changes
- Preserve provider allowlists and resource limits

## Required evidence

- Focused tests and isolated Chromium release results plus post-deployment checks

## Review questions

- Does the batch wire shape agree with the client and preserve the cursor
- Are preview checks and explicit user consent preserved

## Counterexample searches

- Nested Kitsu metadata
- HTTP 200 GraphQL errors and WebP thumbnails
- Multiple candidates or repeated clicks
- Existing cover conflicts and cursor retries

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/artwork ./internal/httpapi ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/artwork src/library src/add/QuickAddCover.test.tsx","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Build a release and use Chromium with an isolated public fixture catalog. Check batch selection, local images, replacement consent and persistence after restart. Check live provider responses only for fixed public examples.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update provider guidance and planning and progress

## Notes

- Milestone: W1. Operator requested diagnosis then hotfix then push and deployment with verification. Record operational results after the candidate passes review.
