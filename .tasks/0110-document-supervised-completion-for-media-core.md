# Task 0110 - Document supervised completion for media-core

State: todo
Owner: none
Mode: mvp
Lane: implementation
Scope: docs
Risk: low
Parallel: false
Depends on: 0109
Tags: docs,apk,INTERACTIVE

## Goal

Cover the missing steps between a visible worker report and safe reuse of the W2 operation slot after the Media Core 0109 pilot.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/progress.md
- docs/decisions.md

## Files allowed to edit

- docs/task-system.md

## Files forbidden to edit

- src/**
- internal/**
- cmd/**
- web/**
- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Append one short section after the existing handoff. Preserve the checklist. Keep all model use visible in Herdr including any independent review.
2. Start with a finished worker. Require confirmed stop and review-input for the same operation. Explain why the live file list is informational and why the owner must inspect the sealed changes before committing.
3. Describe the authorized owner recording the actual worker result and running APK task verify on the committed candidate. Self-checks report evidence but cannot grant approval.
4. Distinguish native low-risk policy from W2. W2 needs independent review on the exact SHA before done even when APK makes it optional. State that a fresh pass is needed after a fix. Require task gate and separate lifecycle commit.
5. Require publication authority and remote origin/main readback before agents settle with the same operation. Wait for CLOSED before another worker. If the local slot is occupied wait without taking it over or resending the task.

## Acceptance criteria

- Keep the existing handoff and append a concise English completion checklist
- Distinguish worker and reviewer and integration owner
- Include review-input and task verify and task gate and agents settle
- Explain the same SHA independent review requirement and CLOSED
- Preserve deployment and data boundaries

## Invariants

- Documentation only
- No deployment or data access
- No automatic approval or publication

## Review questions

- Could an operator reuse a busy slot or mistake a worker report for acceptance?

## Counterexample searches

- Low-risk card with optional review in APK
- Stale pass after a fix
- A different local request is using the model

## Verification

- `{"id":"inputs","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq 'review-input' docs/task-system.md && grep -Fq 'task verify' docs/task-system.md && grep -Fq 'task gate' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"review","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq 'independent review' docs/task-system.md && grep -Fq 'SHA' docs/task-system.md && grep -Fq 'Herdr' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"settlement","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq 'agents settle' docs/task-system.md && grep -Fq 'CLOSED' docs/task-system.md && grep -Fq 'origin/main' docs/task-system.md","evidenceRef":"docs/task-system.md"}`
- `{"id":"inventory","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/task-system.md"}`
- `{"id":"whitespace","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"git diff --check HEAD~1 HEAD","evidenceRef":"docs/task-system.md"}`

## Documentation updates

- Update docs/task-system.md with a concise completion checklist
- APK manages .tasks/0110-document-supervised-completion-for-media-core.md
- Integration owner updates docs/progress.md

## Notes

- Milestone: M4. The worker edits only the guide. No commands or Git changes by the worker. The owner runs the checks and none is claimed to pass today.
