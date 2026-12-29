# Task 0214 - Prove paired backup and restore boundaries with fixtures

State: doing
Owner: opencode-work-20261229
Mode: mvp
Lane: testing
Type: test
Scope: tests,docs
Risk: medium
Parallel: false
Depends on: 0194
Tags: backup,w7,INTERACTIVE

## Goal

Establish a reproducible scheduling contract for the existing offline v3 archive before touching timer designs.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/backup-restore.md
- internal/app/backup.go
- internal/backup/content.go
- internal/cli/backup.go
- internal/cli/restore.go
- tests/acceptance/paired_restore_test.go

## Files allowed to edit

- tests/acceptance/paired_window_test.go
- docs/engineering/backup-restore.md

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

1. Read the relevant handoff section and completed dependency evidence (0194). Reproduce the case below in an isolated fixture before editing implementation.
2. Seed a temporary state, one cover, two source languages, an updated chapter, a translation and an empty directory. Use local test helpers. Coordinate an open serve or MCP handle without real service management.
3. Check backup create --with-library refuses a shared maintenance lock. After closing handles create a fresh archive and use restore --stage-pair with a separate absent target.
4. Compare manifest, database rows, inventory and selected chapter hashes, active cover and prior revision. Document what v2 excludes, what v3 captures and why the current v2 timers must stay independent.
5. Include a non-skipped test matching the prefix `TestPairedWindow` and verify that its name appears in the output.

## Acceptance criteria

- Existing catalog-only and paired formats remain distinguishable. The synthetic pair opens offline after restoration. A busy or inconsistent source does not get a verified marker.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Use synthetic directories only. No live mount, NAS access, service control, retention run on user files or timer activation.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Can a script mistake a v2 success or a partial staged directory for a verified pair?

## Counterexample searches

- Keep one MCP process open, corrupt one blob in a scratch archive, then stage to an already present directory. Preserve all inputs and show each failure.

## Verification

- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestPairedWindow' ./tests/acceptance","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0214-prove-paired-backup-exclusion-and-restore.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W7. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
