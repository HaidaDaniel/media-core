# Task 0090 - Upgrade AgenticProjectKit to v0.6.4

State: done
Owner: opencode-media-core-20261202
Mode: mvp
Lane: maintenance
Scope: tooling,dependencies,docs,workflow
Risk: medium
Parallel: false
Depends on: none
Tags: tooling,apk,upgrade,dependencies,workflow

## Goal

Upgrade the development tooling dependency AgenticProjectKit from the validated v0.6.3 pin to the released v0.6.4 tag (bounded verification execution, contract pinning and safe resume) without changing runtime behavior, following the canonical owner-driven upgrade workflow.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/progress.md
- docs/engineering/apk-tooling.md
- docs/implementation-plan.md
- package.json
- pnpm-lock.yaml
- .tasks/0083-upgrade-agenticprojectkit-to-v063.md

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
- .tasks/0090-upgrade-agenticprojectkit-to-v064.md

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
2. Read the v0.6.4 release note; record the immutable tag object 2e8785fb2961b6c9565c80f1b038cada6337cc5f and peeled commit f52d3d63afef8f54eaafe8b488e6ad298a30861a, plus the validation caveat that v0.6.3 remains the upstream validated sentinel at tag time.
3. Pin v0.6.4 with the repository package manager and regenerate the lockfile.
4. Verify the repository-local `apk` reports 0.6.4 and `pnpm install --frozen-lockfile` is reproducible twice with an unchanged lockfile.
5. Run `apk adopt --preview`; apply only reviewed bounded changes; run sync check before any write and update generated instructions only via `apk sync --write`.
6. Run `apk doctor`, `apk lint --json`, `apk sync`, `apk status`, `python3 scripts/check-planning.py` and the host Go build/vet/test.
7. Inspect the final diff; confirm only tooling/config/generated/report files changed and no task evidence was reset.

## Acceptance criteria

- package.json and pnpm-lock.yaml resolve the exact v0.6.4 tag commit; installed `apk --version` is 0.6.4.
- Runtime code, web sources, Go modules, deploy units and release scripts are unchanged.
- `apk lint`, `doctor`, `sync`, `status` and `python3 scripts/check-planning.py` exit 0; `go build`, `go vet`, `go test ./...` pass.
- Existing tasks and their evidence are not reopened, reset or rebound.
- docs/engineering/apk-tooling.md records the v0.6.4 pin, tag identity, diagnostics and the bounded-verification/safe-resume behavior; docs/progress.md records the upgrade.

## Invariants

- The upgrade is tooling only; no application behavior, schema, dependency or release artifact changes.
- No existing task baseline, candidate or evidence is rewritten.
- Generated instructions are updated only through APK ownership primitives, never blind overwrite.
- No task verification result, candidate binding or gate decision is synthesized.

## Review questions

- Do declared, locked and installed APK identities all agree on v0.6.4?
- Did any runtime, web, Go module, deploy, release or scripts file change?
- Were customized/generated files preserved rather than overwritten?
- Is any historical task evidence silently reset or relabeled?
- Does the documented v0.6.4 behavior match the released note rather than inference?

## Counterexample searches

- Compare `go.mod`, `go.sum`, `cmd/**`, `internal/**`, `web/**`, `deploy/**`, `release/**` and `scripts/**` before and after; require no change.
- Run `pnpm install --frozen-lockfile` twice and require an unchanged lockfile.
- Re-read a done task's gate subject and evidence before and after; require equality.
- Confirm `apk lint --json` reports zero findings after generated-instruction sync.

## Verification

- `{"id":"go-suite","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./... && go test ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"apk-doctor","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"doctor"}`
- `{"id":"apk-sync","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"sync-check"}`
- `{"id":"apk-status","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"status"}`

## Documentation updates

- docs/engineering/apk-tooling.md: v0.6.4 pin, immutable tag/commit, bounded verification and safe resume, diagnostics and validation caveat.
- docs/progress.md: record the tooling upgrade and evidence.
- docs/implementation-plan.md: inventory and requirement-owner rows.

## Notes

- Milestone: M5. Tooling upgrade; no runtime change.
- Candidate commit 0ffa3b3279797c35baea30da75c394da1a36f1c3. All six required checks passed on that candidate in verification run verify-1796237215792-e7g2kb (go build/vet/test, planning, apk lint/doctor/sync/status).
- Independent review of the candidate found no tooling defect; F1 (stale registration note in these Notes) is corrected in this lifecycle bookkeeping commit, not by amending the evidence-bound candidate.
- Keep the tooling migration commit separate from later runtime tasks.
