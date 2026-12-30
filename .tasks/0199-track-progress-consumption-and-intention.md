# Task 0199 - Track progress, consumption and intention changes

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: false
Depends on: 0198
Tags: history,w6,INTERACTIVE

## Goal

Record each manual reading or viewing change with an edition-specific prior and resulting effective value.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/progress.go
- internal/store/consumption.go
- internal/store/intention.go
- internal/app/progress.go
- internal/mcp/reading_test.go

## Files allowed to edit

- internal/store/progress.go
- internal/store/progress_test.go
- internal/store/consumption.go
- internal/store/consumption_test.go
- internal/store/intention.go
- internal/store/intention_test.go
- internal/store/reading_changes_test.go

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- narou-transfer/**
- go.mod
- go.sum
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0198). Reproduce the case below in an isolated fixture before editing implementation.
2. Trace ordinary observations, corrections, supersession and retraction from the three store writers. Link immutable observation IDs and unit, actor and explicit reason to the group.
3. Capture the effective value inside the write transaction before and after the change. Keep intent, consumption, publication and progress independent. Treat a deliberate reread as valid.
4. Test a later insert with an earlier observed_at, retracting current and non-current rows and replaying the original request.

## Acceptance criteria

- 42 → 142 → retract shows the effective 42 and all three actions. A completed anime and a saved manga under the same work remain independent.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Do displayed differences correspond to effective state rather than just the supplied payload?

## Counterexample searches

- Combine chapter 1, page 1 and a backward reread. Confirm a failed revision creates no committed change.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/mcp","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0199-track-progress-consumption-and-intention.md
- Integration owner updates docs/progress.md

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
