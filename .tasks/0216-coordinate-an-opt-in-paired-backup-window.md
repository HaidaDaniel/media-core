# Task 0216 - Coordinate an opt-in daily paired backup window

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: scripts,deploy,docs
Risk: critical
Parallel: false
Depends on: 0215
Tags: backup,w7

## Goal

Prepare disabled scheduling templates and a tested coordinator for the brief exclusive lock required by v3.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/backup-restore.md
- deploy/media-core-backup.service
- deploy/media-core-acquire.timer
- internal/store/maintenance.go
- docs/engineering/deployment.md

## Files allowed to edit

- scripts/paired_window.py
- scripts/test_paired_window.py
- deploy/media-core-paired.service
- deploy/media-core-paired.timer
- deploy/media-core-paired.conf.example
- docs/engineering/deployment.md
- .tasks/0216-coordinate-an-opt-in-paired-backup-window.md
- docs/progress.md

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

## Steps

1. Read the relevant handoff section and completed dependency evidence (0215). Reproduce the case below in an isolated fixture before editing implementation.
2. Use an injected service controller and a fixed unit allowlist. Check backup destination, capacity, local mount identity, disabled-by-default configuration, health and overlap with v2, replication, manual transfers and acquisition before stopping anything.
3. Record units that were active, pause relevant timers, refuse busy jobs, close only the necessary Media Core writers and run capture within a configured deadline. Never stop Release Watcher or enable previously disabled units.
4. Recover the original active set on failure, timeout or signal. Provide durable interruption recovery for a killed coordinator and health checks after startup. Stage and verify after writers resume. Expose last success, age and actionable failure.
5. Use injected local doubles. Fail if no tests are collected. Never invoke live service control.

## Acceptance criteria

- Fake systemd transitions prove an already stopped service stays stopped. A failed backup cannot suppress restart, health failure is visible, and the shipped timer is never enabled by tests.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Use synthetic directories only. No live mount, NAS access, service control, retention run on user files or timer activation.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Who restores the previous running set if the main process disappears and which checks run before any disruption?

## Counterexample searches

- Inject a failure at each transition, overlapping ticks and a writer appearing after preflight. Include a simulated crash between stop and capture.

## Verification

- `{"id":"local","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 -m unittest discover -s scripts -p test_paired_window.py -v","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W7. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
