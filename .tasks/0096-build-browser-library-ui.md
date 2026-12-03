# Task 0096 - Build browser-session library read adapters and M5 UI screens

State: done
Owner: opencode-media-core-20261202
Mode: mvp
Lane: implementation
Scope: httpapi,web,tests,docs
Risk: high
Parallel: false
Depends on: 0095
Tags: m5,ui,web,session

## Goal

Add narrowly scoped browser-session read adapters and explicit user actions for the content library, reusing existing application services. Machine Library API routes stay bearer-only; browser routes use the existing session, CSRF and Origin boundary. Preserve the dark-first UI and cover grid, with no built-in reader, remote translation execution or arbitrary command execution.

## Context files

- AGENTS.md
- docs/web-ui.md
- docs/architecture.md
- docs/engineering/content-library.md
- docs/proposals/unified-media-library/api-contract.md
- internal/httpapi/routes.go
- internal/httpapi/server.go
- internal/app/contracts.go
- internal/app/library_api.go
- web/src/App.tsx
- web/src/api/client.ts

## Files allowed to edit

- internal/httpapi/browser_library.go
- internal/httpapi/browser_library_test.go
- internal/httpapi/routes.go
- internal/httpapi/server.go
- internal/app/contracts.go
- web/**
- docs/web-ui.md
- docs/progress.md
- .tasks/0096-build-browser-library-ui.md

## Files forbidden to edit

- internal/library/**
- internal/acquisition/**
- internal/store/**
- cmd/**
- deploy/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- docs/proposals/**
- docs/architecture.md
- docs/decisions.md

## Steps

1. Add browser-session routes under `/api/v1/library-browser` for source summaries, revisions, chapter metadata, translation versions/progress and download-job status, all behind the existing session, CSRF and Origin boundary. Strict-decode bodies; no bearer key is accepted or stored by the browser.
2. Add explicit browser mutation routes for manual import (delegating to the 0095 service), source binding, download/update requests, acquisition policy and translation version actions. Reuse the same application services as the machine API; never duplicate domain rules.
3. Widen the web `ErrorCode` union with `revision_conflict`, `not_ready` and `unsafe_path` and map them to typed client errors.
4. Add web screens and a navigation entry for content sources/revisions, translation progress and download-job status, with explicit user actions for the mutations above. Degrade gracefully when the library root is unset.
5. Preserve the dark-first design system, cover grid, filters, auth guard and all existing screens. No reader, no remote translation execution and no arbitrary command/path input.
6. Add HTTP auth matrix tests (missing/stale session, missing/mismatched CSRF, wrong Origin), strict-decode tests, replay tests, Vitest component tests and a Playwright acceptance spec for one read screen and one mutation.

## Acceptance criteria

- Every browser route requires a live session; unsafe methods require exact Origin and a valid CSRF token.
- Machine bearer credentials are never accepted from, stored in or exposed to the browser; machine routes are unchanged.
- Browser mutations reuse existing application services and preserve their idempotency and conflict semantics.
- The UI shows source/revision/translation/download status and explicit actions without breaking the cover grid or dark theme.
- When `MEDIA_CORE_LIBRARY_ROOT` is unset the UI shows a clear unavailable state and no fabricated data.
- Typed client errors cover the three new library codes.

## Invariants

- No bearer key, arbitrary path, arbitrary command, remote translation execution or built-in reader is introduced.
- The browser transport owns no domain rule; the shared service remains authoritative.
- Existing catalog, artwork, activity and auth behavior is unchanged.

## Review questions

- Can any browser route be reached without a session or with a mismatched Origin/CSRF token?
- Does any browser route accept a bearer key or expose a raw filesystem path?
- Do browser mutations produce the same idempotency and conflict results as the machine API?
- Does the UI preserve the existing dark-first layout and degrade cleanly when content is unconfigured?

## Counterexample searches

- Send a valid machine bearer token to a browser route without a session; assert 401.
- Send a valid session cookie but a wrong Origin or CSRF token on a mutation; assert rejection.
- Post an unknown JSON field to a browser mutation; assert strict rejection before any service call.
- Unset the library root and load every new screen; assert no fabricated data and no crash.

## Verification

- `{"id":"browser-http-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/httpapi/... -race"}`
- `{"id":"web-checks","type":"automated","required":true,"environment":"local","profile":"report","command":"pnpm --dir web typecheck && pnpm --dir web test"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/web-ui.md: content library screens, browser mutation actions and unconfigured state.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M5. Browser-facing companion to task 0095; machine API remains bearer-only by ADR-0023.
- Candidate commit 590598f8eaf04b851a72a8675996c45533d29510. All four required checks passed in verification run verify-1796292890284-b3nkwt; independent review passed; Playwright content smoke passed.
- Playwright acceptance for the new screens is part of the implementation steps and must be run before final verification; the required web checks above are the deterministic gate.
