# Task 0107 - Pin the reviewed APK build for Supervised tasks

State: doing
Owner: codex-w2-apk
Mode: mvp
Lane: implementation
Scope: tooling,docs
Risk: low
Parallel: false
Depends on: 0106
Tags: tooling,apk,w2

## Goal

Use the reviewed Agentic Project Kit development dependency in media-core so the coordinator can verify the installed CLI before task selection. Preserve host checks and all existing task history.

## Context files

- AGENTS.md
- docs/task-system.md
- package.json
- pnpm-lock.yaml
- .gitignore
- docs/progress.md
- docs/decisions.md
- scripts/check-planning.py
- docs/implementation-plan.md

## Files allowed to edit

- package.json
- pnpm-lock.yaml
- .gitignore
- docs/progress.md
- docs/decisions.md
- docs/implementation-plan.md
- .tasks/0107-pin-the-reviewed-apk-build-for-supervised-tasks.md

## Files forbidden to edit

- src/**
- internal/**
- cmd/**
- web/**
- .agentic/**
- .github/**
- AGENTS.md

## Steps

1. Check the current manifest and lockfile against the approved source 773b69aee32ba1882299dcc8db797da3dbfa6eaa
2. Update only the root development pin and necessary lock entries
3. Protect local APK evidence from accidental commits with narrow ignore rules
4. Verify a frozen install and the installed CLI
5. Record the source and rollback path

## Acceptance criteria

- Exact source and tarball integrity match the approved build
- CLI reports agentic-project-kit 0.6.6
- Existing application dependency versions are preserved
- No automatic task execution or changes to local grants

## Invariants

- Keep existing verification records and active sessions intact
- No application code or deployment changes

## Review questions

- Does a fresh install match the exact immutable source and preserve other tools?

## Counterexample searches

- A historical tag has the same version string
- An unrelated lockfile change is introduced

## Verification

- `{"id":"reviewed-pin","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"node -e \"require('node:assert/strict').equal(require('./package.json').devDependencies['agentic-project-kit'],'github:HaidaDaniel/AgenticProjectKit#773b69aee32ba1882299dcc8db797da3dbfa6eaa')\""}`
- `{"id":"tarball","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"grep -Fq '/tar.gz/773b69aee32ba1882299dcc8db797da3dbfa6eaa' pnpm-lock.yaml && grep -Fq 'sha512-LkfXPwP8w88HITKc2TC2XU54Cklq9qsP5wgNX9plMECSqz3FjKq/pY6rdZgM3TiLu6g1rV5AKpU2iHgARw1nqg==' pnpm-lock.yaml"}`
- `{"id":"installed-artifact","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"echo '822aa9a069dcb201c1bf40b8b3bc622cc9058ac9b3a18816e2597ce8d3ef76ad  node_modules/agentic-project-kit/package.json' | sha256sum -c -"}`
- `{"id":"cli","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"node node_modules/agentic-project-kit/dist/cli/index.js --version && git diff --check HEAD~1 HEAD"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- Document the tooling decision and progress
- Update the task inventory and R17 build tooling ownership

## Notes

- Milestone: M4. Checks run after the candidate commit and none is claimed to pass today.
