# Task 0183 - Stabilize download history refresh after a retry

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: testing
Type: test
Scope: web,docs
Risk: low
Parallel: false
Depends on: 0130
Tags: uml,w1,test-fix

## Goal

Eliminate an observed race in the retry test. A queued receipt can render before the useEffect reload issues its first page request.

## Context files

- AGENTS.md
- docs/task-system.md
- web/src/content/Downloads.tsx
- web/src/content/DownloadHistory.tsx
- web/src/content/downloadStatus.ts
- web/src/content/content.test.tsx

## Files allowed to edit

- web/src/content/content.test.tsx
- docs/progress.md
- docs/implementation-plan.md
- .tasks/0183-stabilize-download-history-refresh-after-a-retry.md

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Review the receipt and refresh ordering
2. Make the refreshed history observable and assert the exact paging request after it arrives
3. Repeat focused checks under concurrent test load

## Acceptance criteria

- Preserve the exact failure and job IDs
- Assert a fresh request with no stale history cursors
- Check the new first page is visible

## Invariants

- Use only mocked component tests and keep production behavior unchanged

## Required evidence

- Failing assertion and repeated successful checks in docs/progress.md

## Review questions

- Can the test pass without a fresh request or with a retained cursor?

## Counterexample searches

- Missing reload or previous jobs_before cursor

## Verification

- `{"id":"client","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web typecheck && pnpm --dir web exec vitest run --maxWorkers=3","evidenceRef":"docs/progress.md"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/implementation-plan.md"}`

## Documentation updates

- Update progress and test results in docs/progress.md
- Register the follow-up in docs/implementation-plan.md

## Notes

- Milestone: W1. Follow-up to 0130. Future tests only and none is claimed to pass today.
