# Task 0193 - Localize library cards and show Release Watcher history

State: doing
Owner: codex-watch193
Mode: mvp
Lane: implementation
Type: feature
Scope: web,watcher,httpapi,app,store,docs
Risk: high
Parallel: false
Depends on: 0192
Tags: library,watcher,ui

## Goal

Present localized titles and tags and expose a read-only Release Watcher list and a verified per-work check log and latest chapter.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/application-contract.md
- docs/decisions.md
- internal/app/watch_control.go
- internal/watcher/watches.go
- internal/watcher/pages.go
- internal/httpapi/watch.go
- web/src/library/WorkCardView.tsx
- web/src/content/watchApi.ts
- web/src/work/WorkPage.tsx

## Files allowed to edit

- .tasks/0193-localize-library-cards-and-show-release-watcher-history.md
- docs/implementation-plan.md
- docs/progress.md
- docs/web-ui.md
- docs/application-contract.md
- docs/decisions.md
- internal/app/library.go
- internal/acquisition/snapshot.go
- internal/app/contracts.go
- internal/app/watch_history.go
- internal/app/watch_history_test.go
- internal/store/catalog.go
- internal/store/catalog_test.go
- internal/httpapi/watch.go
- internal/httpapi/watch_mcp_test.go
- internal/watcher/watches.go
- internal/watcher/history.go
- internal/watcher/history_test.go
- web/src/App.tsx
- web/src/shell/Shell.tsx
- web/src/styles.css
- web/src/library/libraryApi.ts
- web/src/library/WorkCardView.tsx
- web/src/library/LibraryView.test.tsx
- web/src/library/titles.ts
- web/src/work/WorkPage.tsx
- web/src/work/workApi.ts
- web/src/work/WorkPage.test.tsx
- web/src/content/ContentPage.tsx
- web/src/content/WatchHistory.tsx
- web/src/content/WatchHistory.test.tsx
- web/src/content/watchApi.ts
- web/src/content/Watch.css
- web/src/edition/EditionPage.tsx

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- narou-transfer/**

## Steps

1. Verify the live Narou subscription without scanning
2. Read bounded local tags and watch associations
3. Show localized titles and compact aliases
4. Add session-only subscription overview and verified history
5. Test offline and in Chromium then update the NAS with backup

## Acceptance criteria

- Prefer Russian then English and keep original titles discoverable
- Show proven formats and user tags on same-sized cards
- Display linked and unlinked subscriptions and disclose truncated or unavailable reads
- Show recent checks and last known active numbered chapter for a verified subscription
- Exercise the installed Dreamer watch without new scans

## Invariants

- No watch mutations or source fetches or persisted title changes
- No tokens or raw errors in the browser
- Never equate a chapter count with its last number
- No remote reads when rendering the library grid

## Required evidence

- Check results and packaged browser observations in docs/progress.md

## Review questions

- Are cross-work associations and missing data handled safely
- Does the presentation preserve search, reading and user tags
- Can stale responses supply misleading chapter numbers

## Counterexample searches

- Removed and gapped chapters, stale or partial pages
- Disabled watcher and untrusted metadata
- Multiple language aliases and missing titles

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/watcher ./internal/acquisition ./internal/store ./internal/app ./internal/httpapi ./internal/mcp ./tests/contracts ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run","evidenceRef":"docs/progress.md"}`
- `{"id":"browser","type":"manual","required":true,"environment":"local","profile":"integration","instruction":"Check packaged localized cards, subscriptions and linked Dreamer scan history in Chromium using disposable state and read-only Watcher calls.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Document the read endpoints, title fallbacks and limits

## Notes

- Milestone: W1. Required checks are planned and none is claimed to pass today.
- Authorized by the operator to push to main and deploy Media Core with a backup after checks.
