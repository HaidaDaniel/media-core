# Task 0217 - Rehearse paired recovery and scheduler failures offline

State: review
Owner: codex-next
Mode: mvp
Lane: testing
Type: test
Scope: tests,docs
Risk: medium
Parallel: false
Depends on: 0216
Tags: backup,w7,INTERACTIVE

## Goal

Prove that an independent operator can recover both books and catalog from a completed scheduled archive with no NAS access.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/backup-restore.md
- tests/acceptance/paired_restore_test.go
- scripts/test_backup_retention.py
- docs/engineering/deployment.md

## Files allowed to edit

- tests/acceptance/paired_schedule_test.go
- docs/engineering/paired-recovery-checklist.md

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

1. Read the relevant handoff section and completed dependency evidence (0216). Reproduce the case below in an isolated fixture before editing implementation.
2. Use real local CLI binaries, a synthetic service controller and private roots. Run a schedule cycle through the helper, then read source and translation fixtures from the newly staged state.
3. Compare revisions, current and prior chapter digests, row counts, cover and mount policy. Exercise corrupt archive, interruption and restart, collision, missing volume and failed health checks.
4. Write a short runbook with dry-run prerequisites, unit restoration, retention preview, independent destination, rollback and a separately authorized activation checklist. Include elapsed capture versus total verification time.
5. Include a non-skipped test matching the prefix `TestPairedSchedule` and verify that its name appears in the output.

## Acceptance criteria

- Recovery never swaps the live installation. The rehearsal leaves writers in their prior simulated states and keeps the last verified pair after every failure.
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

- Can the operator distinguish a completed copy from a successful full restoration and avoid starting unrequested services?

## Counterexample searches

- Use the right database with the wrong library, then a valid v2 snapshot. Both fail the paired acceptance test.

## Verification

- `{"id":"flows","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -count=1 -v -run '^TestPairedSchedule' ./tests/acceptance","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0217-rehearse-content-recovery-and-failures.md
- Integration owner updates docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W7. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
