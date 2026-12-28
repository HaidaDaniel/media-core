# Task 0203 - Prove the complete daily library journey on disposable data

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: test
Scope: web,docs
Risk: medium
Parallel: false
Depends on: 0198,0199,0200,0201,0202,0165,0167,0171,0204
Tags: daily,library

## Goal

Run a packaged Go binary with embedded assets against disposable state. Exercise acquisition fixtures, return navigation, reading and recovery without assistance.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/web-ui.md
- docs/daily-library.md
- web/e2e/library.spec.ts
- web/e2e/reader.spec.ts
- scripts/build-release.sh

## Files allowed to edit

- .tasks/0203-prove-the-complete-daily-library-journey-on-disposable-data.md
- docs/implementation-plan.md
- docs/progress.md
- web/e2e/daily*.ts
- docs/engineering/daily-library-acceptance.md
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
2. Run a packaged Go binary with embedded assets against disposable state. Exercise acquisition fixtures, return navigation, reading and recovery without assistance.
3. Exercise the negative cases and record the committed candidate and results.

## Acceptance criteria

- Create a book, reject a duplicate, attach a staged file, load a source, pick a chapter, save a paragraph, bookmark a different passage without changing the resume anchor, resume on a second device and return to the same filtered result.
- Import a manual draft, verify it is still hidden from ordinary reading, explicitly publish a subset, read it, switch versions and roll back with the worker disabled.
- Exercise empty and 33-work catalogs, multilingual aliases, 3000 chapters, a large chapter, a selection gap, an outdated revision, network failure, logout and restart.
- Record CSS positions, request counts, failures, console errors, bytes, keyboard focus and screenshots on 360, 390 and 1280 px plus 200 percent zoom. Keep screenshots local and synthetic.
- No real provider, model, NAS change or production claim. Require a second reviewer to replay a failure from the clean candidate. Report each missing check separately.

## Correctness assumptions

- An existing catalog can contain incomplete metadata, old revisions and multiple editions.

## Invariants

- Keep existing routes, manual history, publication choices and backups compatible.
- Use disposable state and local fixtures. Do not contact external providers or start real jobs.

## Required evidence

- Focused regression, candidate-bound required checks and a sanitized observation of the failure path.

## Review questions

- What happens when the data changes while this screen or operation is open?
- Does the change keep the following guarantee? Create a book, reject a duplicate, attach a staged file, load a source, pick a chapter, save a paragraph, bookmark a different passage without changing the resume anchor, resume on a second device and return to the same filtered result.

## Counterexample searches

- Record CSS positions, request counts, failures, console errors, bytes, keyboard focus and screenshots on 360, 390 and 1280 px plus 200 percent zoom. Keep screenshots local and synthetic.
- No real provider, model, NAS change or production claim. Require a second reviewer to replay a failure from the clean candidate. Report each missing check separately.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"acceptance","type":"automated","required":true,"environment":"local","profile":"integration","command":"bash scripts/build-release.sh && pnpm --dir web exec playwright test daily","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md with evidence and remaining limits. Keep the inventory in sync.

## Notes

- Milestone: Daily. Required checks are planned and none is claimed to pass today.
