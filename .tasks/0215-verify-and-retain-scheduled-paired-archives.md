# Task 0215 - Verify and retain scheduled paired archives separately

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: scripts,docs
Risk: high
Parallel: false
Depends on: 0214
Tags: backup,w7

## Goal

Create a private v3 capture and verification helper with its own retention policy. Preserve the daily v2 archives.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/backup-restore.md
- scripts/backup-smoke.sh
- scripts/backup_retention.py
- internal/cli/backup.go
- internal/cli/restore.go

## Files allowed to edit

- scripts/paired_backup.py
- scripts/test_paired_backup.py
- docs/engineering/backup-restore.md
- .tasks/0215-verify-and-retain-scheduled-paired-archives.md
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
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0214). Reproduce the case below in an isolated fixture before editing implementation.
2. Separate preflight, capture, stage/verify and retention. Use explicit configured roots, volume identity and free space for a full copy plus verification. Require a destination independent of the source library disk. No writes if a mount is missing.
3. Run existing CLI commands without a shell. Validate v3 format, fresh destination, required components and hashes. Restore to unique private scratch, verify the staged pair, then atomically publish a matching verification record.
4. Restrict rotation to this helper's completed v3 sets with verified records. Default to retention preview. Preserve at least the last good pair, conflicts, partial archives, unrelated files and v2. Redact paths and content from routine output.
5. Use injected local doubles. Fail if no tests are collected. Never invoke live service control.

## Acceptance criteria

- Tests use private fixtures and a fake CLI. Busy state, insufficient space, unexpected filesystem and failed staging never authorize rotation. Repeated verification is safe.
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

- Does the policy prove a verified pair exists on a separate volume before any old verified pair is removed?

## Counterexample searches

- Interrupt after capture, replace a marker with one for a different archive and substitute a symlink under the destination. Confirm zero unrelated removals.

## Verification

- `{"id":"local","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 -m unittest discover -s scripts -p test_paired_backup.py -v","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W7. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
