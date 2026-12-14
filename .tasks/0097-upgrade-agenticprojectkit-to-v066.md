# Task 0097 - Upgrade AgenticProjectKit to v0.6.6

State: doing
Owner: opencode-apk-upgrade-20261214
Mode: mvp
Lane: maintenance
Scope: tooling,dependencies,docs,workflow
Risk: medium
Parallel: false
Depends on: none
Tags: tooling,apk,upgrade,dependencies,workflow

## Goal

Upgrade the development tooling dependency AgenticProjectKit from the validated v0.6.4 pin to the released v0.6.6 tag (task-history verification, interrupted-verification journal, workspace cleanup and recovery, worker issuance) pinned to the official tag commit 51019449393cf337a1e673926853df79176ae186 without changing runtime behavior, following the canonical owner-driven upgrade workflow.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/progress.md
- docs/engineering/apk-tooling.md
- docs/implementation-plan.md
- package.json
- pnpm-lock.yaml
- .tasks/0090-upgrade-agenticprojectkit-to-v064.md

## Files allowed to edit

- package.json
- pnpm-lock.yaml
- AGENTS.md
- CLAUDE.md
- GEMINI.md
- .gitignore
- docs/progress.md
- docs/engineering/apk-tooling.md
- docs/implementation-plan.md
- .tasks/0097-upgrade-agenticprojectkit-to-v066.md

## Files forbidden to edit

- cmd/**
- internal/**
- web/**
- deploy/**
- scripts/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- tmp/**
- docs/proposals/**

## Steps

1. Inspect declared pin, lock resolution, installed executable and config schema before any write; stop on identity disagreement.
2. Read the v0.6.6 and intervening v0.6.5 release notes; record the immutable tag object 36660a86664778b1e54621bb91d0f921e0a475d9 and peeled commit 51019449393cf337a1e673926853df79176ae186, plus the caveat that upstream keeps v0.6.5 as the validated sentinel at tag time and v0.6.6 publication validation is pending.
3. Pin v0.6.6 with the repository package manager and regenerate the lockfile.
4. Verify the repository-local `apk` reports 0.6.6 and `pnpm install --frozen-lockfile` is reproducible twice with an unchanged lockfile.
5. Run `apk adopt --preview`; apply only reviewed bounded changes; run the sync check before any write and update generated instructions only via `apk sync --write`.
6. Run `apk doctor`, `apk lint --json`, `apk sync`, `apk audit`, `apk status`, `python3 scripts/check-planning.py` and the host Go build/vet/test.
7. Compare task inventory, evidence records, baselines, worktrees and generated instructions before and after; confirm no task evidence was reset or relabeled.
8. Inspect the final diff; confirm only tooling/config/generated/report files changed.

## Acceptance criteria

- package.json and pnpm-lock.yaml resolve the exact v0.6.6 tag commit 51019449393cf337a1e673926853df79176ae186; installed `apk --version` is 0.6.6.
- Runtime code, web sources, Go modules, deploy units and release scripts are unchanged.
- `apk lint`, `doctor`, `sync`, `status`, `audit` and `python3 scripts/check-planning.py` exit 0; `go build`, `go vet`, `go test ./...` pass.
- Existing tasks and their evidence are not reopened, reset or rebound; task, evidence and baseline counts are preserved; the expected v0.6.6 legacy/unknown labelling of historical done tasks is recorded, not treated as a reset.
- docs/engineering/apk-tooling.md records the v0.6.6 pin, tag identity, diagnostics, legacy completion labelling and the mixed-version writer boundary; docs/progress.md records the upgrade.

## Invariants

- The upgrade is tooling only; no application behavior, schema, dependency or release artifact changes.
- No existing task baseline, candidate or evidence is rewritten.
- Generated instructions are updated only through APK ownership primitives, never blind overwrite.
- No task verification result, candidate binding or gate decision is synthesized.

## Review questions

- Do declared locked and installed APK identities all agree on v0.6.6?
- Did any runtime web Go module deploy release or scripts file change?
- Were customized/generated files preserved rather than overwritten?
- Is any historical task evidence silently reset or relabeled?
- Does the documented v0.6.6 behavior match the released note rather than inference?

## Counterexample searches

- Compare go.mod go.sum cmd/** internal/** web/** deploy/** release/** and scripts/** before and after; require no change.
- Run pnpm install --frozen-lockfile twice and require an unchanged lockfile.
- Re-read a done task's gate subject and evidence before and after; require equality of recorded records.
- Confirm apk lint --json reports zero findings after generated-instruction sync.

## Verification

- `{"id":"go-suite","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./... && go test ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"apk-doctor","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"doctor"}`
- `{"id":"apk-sync","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"sync-check"}`
- `{"id":"apk-status","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"status"}`

## Documentation updates

- docs/engineering/apk-tooling.md: v0.6.6 pin, immutable tag/commit, diagnostics, legacy completion labelling and mixed-version writer boundary.
- docs/progress.md: record the tooling upgrade and evidence.
- docs/implementation-plan.md: inventory and requirement-owner rows.

## Notes

- Milestone: M5. Tooling upgrade; no runtime change.
- v0.6.5 was never installed here; the pin jumps v0.6.4 -> v0.6.6. The v0.6.5 merged-lineage and v0.6.6 journal/workspace/worker changes are covered by the target release notes and compatibility matrix.
- Upstream keeps v0.6.5 as the validated sentinel at tag time; the v0.6.6 note is the pre-tag candidate note and publication validation is an upstream concern, not a blocker here (precedent: v0.6.2 and v0.6.4 upgrades).
