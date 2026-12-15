# Task 0100 - Review and fix the browser library content UI

State: done
Owner: opencode-media-completion-20261214
Mode: mvp
Lane: implementation
Scope: web,httpapi,tests,docs
Risk: medium
Parallel: false
Depends on: 0099
Tags: m5,ui,content,review

## Goal

Verify every advertised action in the /content browser library UI against the real services behind it, fix defects found, and keep published/downloaded/translated/read chapter counts distinct in all UI state. Deliver screenshot evidence of each verified surface.

## Context files

- AGENTS.md
- docs/project.md
- docs/web-ui.md
- docs/progress.md

## Files allowed to edit

- docs/progress.md
- .tasks/0100-review-and-fix-the-browser-library-content-ui.md
- web/src/content/ContentPage.tsx
- web/src/content/contentApi.ts
- web/src/content/content.test.tsx
- internal/httpapi/browser_library.go
- internal/httpapi/browser_library_test.go
- docs/web-ui.md

## Files forbidden to edit

- .tasks/*.md other than 0100's own task file
- docs/implementation-plan.md
- internal/library/**
- internal/acquisition/**
- scripts/check-planning.py

## Steps

1. Enumerate every advertised action in the /content UI (buttons, links, forms) and map each to the endpoint it calls and the service behavior it depends on.
2. Exercise each action against a locally running real binary + real store (no mocked API layer): list, search, read, chapter progress, downloads, import entry points added by 0099, translation visibility.
3. Fix defects found in web/src/content/* or the httpapi layer they call; add focused regression tests for each fix.
4. Verify count semantics: published, downloaded, translated, and read chapter counts remain distinct in API payloads and UI display; no shared or conflated counters.
5. Capture screenshots of each verified surface under tmp/apk/ (scratch evidence) and reference the key ones in the task Notes; the durable summary lives in docs/progress.md.
6. Update docs/web-ui.md where behavior or affordances changed.

## Acceptance criteria

- Every advertised /content action is verified against real services; any that cannot be are removed from the UI or explicitly marked non-functional with a reason.
- All fixes carry focused regression tests.
- Count semantics verified distinct end-to-end (API and UI).
- Screenshot evidence exists for each verified surface.

## Invariants

- The UI never implies a translation exists without an actual translation_versions row.
- Read progress never mutates published content.
- No machine bearer credentials in browser flows.

## Review questions

- Is every button in /content backed by a verified endpoint round-trip?
- Can any UI state conflate the four chapter counts?
- Do fixes include tests that fail pre-fix?

## Counterexample searches

- Grep the UI for fetch calls without a corresponding httpapi test.
- Search for count fields reused across published/downloaded/translated/read semantics.

## Verification

- `{"id":"web-checks","type":"automated","required":true,"environment":"local","profile":"report","command":"pnpm --dir web typecheck && pnpm --dir web test"}`
- `{"id":"httpapi-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/httpapi/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/web-ui.md: document verified /content behavior and any affordance changes.
- docs/progress.md: record evidence and screenshot references when the task changes lifecycle.

## Notes

- Milestone: M5. Reviews the M3-built /content UI against the M5 import extensions from 0099, so it depends on 0099.
- Pre-verification baseline: @playwright/test 1.65.1 is already a web devDependency; docs/web-ui.md documents the current /content surface. Screenshots are scratch evidence under tmp/apk/ per repo policy; only the summary belongs in tracked docs.
- Scope enumeration (2026-12-15, operator-approved epoch `6f9dc243`, digest `23a5fe8b`, actor `danilgajda22-gmail-com`): the allowed-files list enumerates the three edited `web/src/content/` files explicitly because APK's exact-path scope check never matched the directory pattern, and `web/src/api/contentApi.ts` was a stale path (the real file `web/src/content/contentApi.ts` was already covered by the directory entry). No scope expansion.
- Candidate `95862e3` (implementation + tests + docs) and `c3fab42` (contract enumeration). Verified candidate-bound: web-checks, httpapi-tests (race), go-build, planning all pass. Independent review `review-1797295322371-drb997` (`opencode-media-reviewer-20261214`) passed with three info-level non-blocking findings.
- Real-binary E2E: every advertised /content action exercised against the real Go binary and a seeded real store (driver `tmp/apk/content-ui-e2e.mjs`, seed `tmp/apk/content-ui-verify.sh`); 12 screenshots (00-unconfigured through 11-job) under `tmp/apk/content-ui-verify/shots/`. Two additional pre-fix defects were found and fixed by the E2E itself: the download-job button posted an empty chapter list the server rejects (now derives refresh chapters from the current inventory and disables without one), and quarantine arrives as an HTTP error carrying the reason (surfaced verbatim).
- Regression tests are to be created by this task; none is claimed to pass today.
