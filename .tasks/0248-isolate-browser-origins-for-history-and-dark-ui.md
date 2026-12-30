# Task 0248 - Allocate isolated loopback ports for history and dark UI tests

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: bugfix
Scope: web
Risk: medium
Parallel: false
Depends on: 0045
Tags: acceptance,web

## Goal

Keep the two remaining legacy test proxies independent of fixed browser ports. The 0247 run on d927aac encountered EADDRINUSE on both 8787 and 8789.

## Context files

- AGENTS.md
- docs/task-system.md
- web/e2e/library.spec.ts
- web/e2e/history.spec.ts
- web/e2e/dark-ui.spec.ts
- web/playwright.config.ts

## Files allowed to edit

- .tasks/0248-isolate-browser-origins-for-history-and-dark-ui.md
- docs/progress.md
- web/e2e/history.spec.ts
- web/e2e/dark-ui.spec.ts

## Files forbidden to edit

- .github/**
- .agentic/**
- web/src/**
- deploy/**
- narou-transfer/**

## Steps

1. Use OS-assigned browser ports for the two retained loopback proxies.
2. Use their actual origins for navigation and seeding. Preserve the API and origin checks.
3. Run both suites including restart, review, mobile and focus checks.

## Acceptance criteria

- All four cases run independently of occupied 8787 and 8789.

## Invariants

- Temporary state only. No contact with the existing listeners. Never stop them or skip assertions.

## Review questions

- Could navigation still hit the default origin?

## Counterexample searches

- Keep the existing listeners untouched. Verify both suites with an occupied default port.

## Verification

- `{"id":"browser","type":"automated","required":true,"environment":"local","profile":"integration","command":"pnpm --dir web exec playwright test e2e/history.spec.ts e2e/dark-ui.spec.ts","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record results in docs/progress.md. The inventory entry was added when 0247 found the conflict.

## Notes

- Milestone: W6. Checks are planned and none is claimed to pass today.
