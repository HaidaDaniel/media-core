# Task 0190 - Improve library cards and show work tags and monitoring settings

State: review
Owner: codex-library-ui
Mode: mvp
Lane: implementation
Type: feature
Scope: web,app,store,httpapi,docs
Risk: high
Parallel: false
Depends on: 0189
Tags: ui,library,watcher

## Goal

Make library cards uniform and easy to open. Manage work tags and show where to check Release Watcher configuration and individual source activity. Demonstrate delivery of simulated book updates.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/application-contract.md
- docs/decisions.md
- docs/unified-media-library/evidence/nas-baseline.md
- web/src/library/WorkCardView.tsx
- web/src/annotations/TagsPanel.tsx
- web/src/work/WorkPage.tsx
- web/src/content/ContentPage.tsx
- internal/app/library.go
- internal/store/library.go
- internal/httpapi/browser_library.go
- web/e2e/watchQualification.ts

## Files allowed to edit

- .tasks/0190-improve-library-cards-and-show-work-tags-and-monitoring-settings.md
- docs/implementation-plan.md
- docs/progress.md
- docs/web-ui.md
- docs/application-contract.md
- internal/app/contracts.go
- internal/app/library.go
- internal/app/tags_test.go
- internal/store/library.go
- internal/httpapi/browser_library.go
- internal/httpapi/browser_library_test.go
- web/src/library/libraryApi.ts
- web/src/library/WorkCardView.tsx
- web/src/library/LibraryView.test.tsx
- web/src/work/workApi.ts
- web/src/work/WorkPage.tsx
- web/src/work/WorkPage.test.tsx
- web/src/annotations/TagsPanel.tsx
- web/src/content/contentApi.ts
- web/src/content/ContentPage.tsx
- web/src/content/content.test.tsx
- web/src/styles.css

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- narou-transfer/**

## Steps

1. Check actual settings and installed binaries
2. Replay a fixture book on loopback
3. Use a real work link over the card with separate links for other actions
4. Expose current work tags with existing revision-checked mutations
5. Label configuration separately from runtime and per-source status
6. Run focused tests then verify a release in Chromium

## Acceptance criteria

- Equal grid sizes across rows at one viewport and consistent list items
- Card opens the work while preserving keyboard and independent edition source and tag links
- Manage and filter work tags including titles without editions
- Content identifies local Watcher settings without credentials or unverified health claims
- Isolated release replay proves recovery and no duplicate chapters

## Invariants

- Preserve edition-specific tags and matched editions
- No live subscription or acquisition changes or production test records
- No secrets in browser status
- No new dependencies

## Required evidence

- Component and Go test results and isolated mobile and desktop browser and fixture replay results

## Review questions

- Are overlapping links independently accessible
- Do work tags keep the correct scope and revision on updates
- Is the Watcher status truthful for a separate acquisition process

## Counterexample searches

- Very long titles and many editions or tags
- No editions and combined filters
- Stale work tag writes and lost artwork
- Watcher disabled and separate worker configuration

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/httpapi ./internal/cli ./internal/mcp ./tests/contracts","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Test equal grid and list cards, links, work tags and monitoring indicators using the packaged binary with a disposable catalog in Chromium. Verify mock Narou events with Watcher and the real downloader in isolation.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update the application contract and web guide
- Record fixture evidence and deployment checks

## Notes

- Milestone: W1. Keep mock data on loopback and live automation unchanged.
