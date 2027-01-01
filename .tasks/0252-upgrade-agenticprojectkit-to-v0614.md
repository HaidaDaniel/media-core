# Task 0252 - Upgrade AgenticProjectKit to v0.6.14

State: doing
Owner: codex-apk-update
Mode: mvp
Lane: maintenance
Scope: tooling,dependencies,docs,workflow
Risk: medium
Parallel: false
Depends on: 0107
Tags: tooling,apk,upgrade

## Goal

Update the repository CLI to the latest validated APK tag by immutable commit and keep the existing supervised profile separate.

## Context files

- package.json
- pnpm-lock.yaml
- .github/workflows/ci.yml
- .github/workflows/release-gate.yml
- AGENTS.md
- .gitignore
- docs/task-system.md
- docs/decisions.md
- docs/engineering/apk-tooling.md
- docs/implementation-plan.md
- docs/progress.md
- .agentic/config.json
- scripts/check-planning.py
- .tasks/0107-pin-the-reviewed-apk-build-for-supervised-tasks.md

## Files allowed to edit

- package.json
- pnpm-lock.yaml
- .github/workflows/ci.yml
- .github/workflows/release-gate.yml
- AGENTS.md
- .gitignore
- docs/task-system.md
- docs/decisions.md
- docs/engineering/apk-tooling.md
- docs/implementation-plan.md
- docs/progress.md
- .tasks/0252-upgrade-agenticprojectkit-to-v0614.md

## Files forbidden to edit

- cmd/**
- internal/**
- web/**
- tests/**
- deploy/**
- scripts/**
- go.mod
- go.sum
- .agentic/**
- release/**

## Steps

1. Verify the tag and published hashes. Check upgrade readiness with an isolated target.
2. Align both workflow installers with the root pnpm version. Review the generated instructions.
3. Update the root dependency and lockfile with pnpm. Verify installed bytes and historical records.
4. Document the limits on supervised work and run the focused checks.

## Acceptance criteria

- The frozen install resolves v0.6.14 at aa78143ffb026042a0827e400c3bb5d463497039 with the published archive and distribution hashes
- Upgrade readiness has no blockers and all existing tasks parse
- Both workflows use the project pnpm version without changing their checks or triggers

## Invariants

- Keep the historical tasks and local evidence intact
- Do not change application dependencies or grant supervised admission

## Review questions

- Do the manifest, lockfile and all three CLI aliases select the same build?

## Counterexample searches

- Compare the recorded 0251 gate and journals before and after the upgrade
- Check both frozen lockfiles for unintended changes

## Verification

- `{"id":"install","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm install --frozen-lockfile && git diff --exit-code HEAD -- package.json pnpm-lock.yaml"}`
- `{"id":"source","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"node -e \"require('node:assert/strict').equal(require('./package.json').devDependencies['agentic-project-kit'],'github:HaidaDaniel/AgenticProjectKit#aa78143ffb026042a0827e400c3bb5d463497039')\""}`
- `{"id":"manifest","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"echo 'c301192b02b6dbca01b761ed15523a8f5b87059afb5a5db3e18d0db93596b15f  node_modules/agentic-project-kit/package.json' | sha256sum -c -"}`
- `{"id":"manager","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"test \"$(pnpm --version)\" = 12.31.0 && pnpm --dir web exec tsc --noEmit"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py"}`
- `{"id":"whitespace","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"git diff --check HEAD~1 HEAD"}`
- `{"id":"apk-lint","type":"automated","required":true,"environment":"local","profile":"deterministic","apkOperation":"lint"}`
- `{"id":"apk-doctor","type":"automated","required":true,"environment":"local","profile":"deterministic","apkOperation":"doctor"}`
- `{"id":"apk-sync-check","type":"automated","required":true,"environment":"local","profile":"deterministic","apkOperation":"sync-check"}`
- `{"id":"apk-status","type":"automated","required":true,"environment":"local","profile":"deterministic","apkOperation":"status"}`

## Documentation updates

- Update the task inventory, R17, tooling guide, decisions, handoff and progress log.

## Notes

- Milestone: M5. Checks are planned and none is claimed to pass today.
