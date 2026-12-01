# Task 0083 - Upgrade AgenticProjectKit to v0.6.3

State: done
Owner: opencode-unified-20261201
Mode: mvp
Lane: maintenance
Scope: tooling,dependencies,docs,workflow
Risk: medium
Parallel: false
Depends on: none
Tags: tooling,apk,upgrade,dependencies,workflow

## Goal

Upgrade the development tooling dependency AgenticProjectKit from v0.6.2 to the validated v0.6.3 tag without changing runtime behavior, following the canonical agent-driven upgrade workflow.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/progress.md
- docs/engineering/apk-tooling.md
- package.json
- pnpm-lock.yaml

## Files allowed to edit

- package.json
- pnpm-lock.yaml
- AGENTS.md
- CLAUDE.md
- GEMINI.md
- .gitignore
- docs/progress.md
- docs/decisions.md
- docs/engineering/apk-tooling.md
- .tasks/0083-upgrade-agenticprojectkit-to-v063.md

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

## Steps

1. Inspect declared pin, lock resolution, installed executable and config schema before any write; stop on identity disagreement.
2. Read the v0.6.3 release note and upgrade section; record the immutable tag object and peeled commit.
3. Pin v0.6.3 with the repository package manager and regenerate the lockfile.
4. Verify the repository-local `apk` reports 0.6.3 and `pnpm install --frozen-lockfile` is reproducible.
5. Run `apk adopt --preview`; apply only the reviewed bounded changes; run sync check before any write.
6. Run `apk doctor`, `apk lint --json`, `apk sync`, `apk status` and the host Go build/vet/test.
7. Inspect the final diff; confirm only tooling/config/generated/report files changed and no task evidence was reset.

## Acceptance criteria

- package.json and pnpm-lock.yaml resolve the exact v0.6.3 tag commit; installed `apk --version` is 0.6.3.
- Runtime code, web sources, Go modules, deploy units and release scripts are unchanged.
- `apk lint`, `doctor`, `sync`, `status` exit 0; `go build`, `go vet`, `go test ./...` pass.
- Existing tasks and their evidence are not reopened, reset or rebound.

## Invariants

- The upgrade is tooling only; no application behavior, schema, dependency or release artifact changes.
- No existing task baseline, candidate or evidence is rewritten.
- Generated instructions are updated only through APK ownership primitives, never blind overwrite.

## Review questions

- Do declared, locked and installed APK identities all agree on v0.6.3?
- Did any runtime, web, Go module, deploy or release file change?
- Were customized/generated files preserved rather than overwritten?
- Is any historical task evidence silently reset or relabeled?

## Counterexample searches

- Compare `go.mod`, `go.sum`, `cmd/**`, `internal/**`, `web/**`, `deploy/**` and `release/**` before and after; require no change.
- Run `pnpm install --frozen-lockfile` twice and require an unchanged lockfile.
- Re-read a done task's gate subject and evidence before and after; require equality.

## Verification

- `{"id":"go-suite","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./... && go test ./..."}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"lint"}`
- `{"id":"apk-doctor","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"doctor"}`
- `{"id":"apk-sync","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"sync-check"}`
- `{"id":"apk-status","type":"automated","required":true,"environment":"local","profile":"report","apkOperation":"status"}`

## Documentation updates

- docs/engineering/apk-tooling.md: v0.6.3 pin, immutable tag/commit, diagnostics.
- docs/progress.md: record the tooling upgrade.

## Notes

- Milestone: M5. Tooling upgrade; no runtime change.
- Unstarted implementation contract. Tests/commands above are to be made runnable by this task; none is claimed to pass today.
- Keep the tooling migration commit separate from later runtime tasks.
