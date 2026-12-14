# Task 0102 - Prepare deployment qualification and NAS migration runbook

State: todo
Owner: none
Mode: mvp
Lane: implementation
Scope: docs,scripts
Risk: medium
Parallel: false
Depends on: 0101
Tags: m7,runbook,nas-preparation

## Goal

Qualify that the current build is deployable (artifacts, systemd units, Node runtime requirements, TLS, backup config, rollback) and deliver an operator-run NAS migration runbook: inspect the existing deployment, preserve catalog and reading history, configure a scratch library root, install MediaCore + local Downloader, configure Release Watcher sync, enable the acquisition timer, configure DEV Translator Agent access, and dry-run-first import of existing books and translations.

## Context files

- AGENTS.md
- docs/project.md
- docs/proposals/unified-media-library/nas-deployment-runbook.md
- docs/engineering/integration-harness.md
- docs/progress.md

## Files allowed to edit

- docs/progress.md
- .tasks/0102-prepare-deployment-qualification-and-nas-migration-runbook.md
- docs/proposals/unified-media-library/nas-deployment-runbook.md
- docs/engineering/deployment.md
- scripts/build-release.sh
- docs/implementation-plan.md

## Files forbidden to edit

- .tasks/*.md other than 0102's own task file
- internal/**
- web/**
- tests/**
- scripts/check-planning.py

## Steps

1. Run scripts/build-release.sh locally and verify artifacts: CGO-disabled Linux amd64/arm64 binaries, staged frontend embed, SHA256SUMS; record truthful link-time identity.
2. Qualify deployment prerequisites without deploying: systemd unit files (media-core service + acquisition timer), Node runtime requirement boundary (build-time only), TLS configuration points, backup configuration (internal/backup defaults), and a documented rollback path.
3. Rewrite/qualify the existing PROPOSED nas-deployment-runbook.md draft (90 lines, 10 steps, not executed) into a complete operator-run procedure covering: inspect current deployment; preserve catalog + reading history; configurable scratch library root; install MediaCore + local Downloader; configure Release Watcher sync; enable acquisition timer; configure DEV Translator Agent access; dry-run-first import of existing books and translations (using the 0099 import flow, preview before confirm).
4. Mark each runbook step with its verification command and expected output; make dry-run import the mandatory first import pass.
5. Keep the runbook status honest: it is operator-run documentation, PROPOSED until an operator executes it; no deployment, no NAS contact, no SSH, no release tags this sprint.

## Acceptance criteria

- Build-release qualification evidence recorded (artifact list, checksums, binary identity).
- docs/engineering/deployment.md documents units, runtime requirements, TLS, backup, rollback.
- The NAS runbook is complete, operator-executable, dry-run-first, and clearly marked as not executed.
- No forbidden actions taken (no NAS contact, SSH, tags, deployment).

## Invariants

- The runbook preserves catalog and reading history before any migration step.
- Import steps are dry-run-first with preview before confirm.
- Documentation claims match what was actually verified locally.

## Review questions

- Can an operator execute the runbook top-to-bottom without missing prerequisites?
- Does the runbook distinguish local verification from actual deployment?
- Are rollback and backup steps concrete commands, not placeholders?

## Counterexample searches

- Search the runbook for steps requiring NAS contact, SSH, or tag creation.
- Search for import steps that skip the dry-run/preview stage.

## Verification

- `{"id":"release-build","type":"automated","required":true,"environment":"local","profile":"report","command":"bash scripts/build-release.sh"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/proposals/unified-media-library/nas-deployment-runbook.md: the qualified operator-run runbook (primary artifact).
- docs/engineering/deployment.md: deployment qualification record.
- docs/progress.md: record evidence when the task changes lifecycle.


## Notes


- Milestone: M7. Depends on 0101 so the runbook references the qualified integration command sequence.


- Pre-verification baseline: scripts/build-release.sh builds local artifacts only (never publishes, tags, pushes or uploads); release/ is gitignored and already contains a prior local build. The existing runbook draft is PROPOSED/NOT executed with 10 steps; tags on this task are m7,runbook,nas-preparation deliberately, since APK's exact-match policy would require live deployment evidence for a `deployment` tag and deployment is forbidden this sprint.
- Regression tests are to be created by this task; none is claimed to pass today.
