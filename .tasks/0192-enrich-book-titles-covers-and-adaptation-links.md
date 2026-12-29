# Task 0192 - Enrich book titles covers and adaptation links

State: doing
Owner: codex-catalog192
Mode: mvp
Lane: implementation
Type: feature
Scope: web,artwork,httpapi,app,store,docs
Risk: high
Parallel: false
Depends on: 0191
Tags: qa,books,metadata,ui

## Goal

Make imported texts easy to open and discover book covers and multilingual titles plus provider-backed adaptations when adding a book.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/decisions.md
- docs/engineering/artwork-providers.md
- internal/artwork/adapters.go
- internal/artwork/service.go
- internal/store/works.go
- internal/store/artwork.go
- internal/httpapi/artwork.go
- web/src/add/QuickAddPage.tsx
- web/src/work/WorkPage.tsx
- web/src/reader/OriginalLinks.tsx

## Files allowed to edit

- .tasks/0192-enrich-book-titles-covers-and-adaptation-links.md
- docs/implementation-plan.md
- docs/progress.md
- docs/decisions.md
- docs/web-ui.md
- docs/scope.md
- docs/application-contract.md
- docs/engineering/artwork-providers.md
- internal/artwork/adapters.go
- internal/artwork/provider.go
- internal/artwork/service.go
- internal/artwork/catalog.go
- internal/artwork/catalog_test.go
- internal/store/catalog.go
- internal/store/catalog_test.go
- internal/store/artwork.go
- internal/store/migrations_test.go
- internal/app/contracts.go
- internal/app/library.go
- internal/app/export.go
- internal/httpapi/routes.go
- internal/httpapi/artwork.go
- internal/httpapi/artwork_test.go
- internal/store/migrations/0025_work_catalog_links.sql
- web/src/artwork/artworkApi.ts
- web/src/artwork/BookCatalog.tsx
- web/src/artwork/BookCatalog.test.tsx
- web/src/artwork/CoverPicker.tsx
- web/src/add/QuickAddPage.tsx
- web/src/add/QuickAddCover.test.tsx
- web/src/content/WatchForm.tsx
- web/src/content/InboxDestination.tsx
- web/src/reader/OriginalLinks.tsx
- web/src/work/WorkPage.tsx
- web/src/work/workApi.ts
- web/src/edition/EditionPage.tsx
- web/src/styles.css

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- narou-transfer/**

## Steps

1. Verify the installed reader and reproduce missing covers
2. Check the public Shikimori catalog fields
3. Improve novel searches and alternate title fallback
4. Store exact sourced aliases and verified adaptation links
5. Offer scoped discovery on web creation and existing books
6. Verify the packaged candidate against disposable data

## Acceptance criteria

- Existing Russian editions have readable links
- Book cover searches use Japanese and Russian and English provider fields and bounded fallback
- Web book creation attempts catalog lookup and missing cover on authorized action
- Show actual novel manga and anime references without adding personal editions
- Repeated discovery preserves user artwork and preferred titles and history
- Unavailable or ambiguous metadata cannot corrupt a work
- Backups and migrations tested

## Invariants

- No arbitrary outbound URLs
- Preserve session and CSRF checks and existing cache protections
- No network requests when viewing saved books
- No automatic fuzzy merges
- No reading progress or automation changes

## Required evidence

- Catalog reproduction and tests and packaged browser evidence in docs/progress.md

## Review questions

- Are names and catalog links attributable and bounded
- Can concurrent edits or retries replace existing choices
- Can unsupported or ambiguous hits attach unrelated information

## Counterexample searches

- Ambiguous novel matches and noisy Japanese titles
- Missing poster or upstream outage
- Stale work revision and manually chosen cover
- Automatic lookup on an unrelated edit

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/artwork ./internal/store ./internal/app ./internal/httpapi ./internal/cli ./internal/mcp ./internal/backup ./tests/contracts ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Verify reading from the existing library and use the packaged candidate in Chromium with a disposable database. Confirm discovery, repeat behavior and matching in public catalogs on example titles.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update discovery and API and storage rules
- Record QA outcomes in progress

## Notes

- Milestone: W1. Required checks are planned and none is claimed to pass today.
