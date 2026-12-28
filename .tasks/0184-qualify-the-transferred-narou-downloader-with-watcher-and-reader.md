# Task 0184 - Qualify the transferred Narou downloader with Watcher and Reader

State: review
Owner: codex-uml-resume
Mode: mvp
Lane: testing
Type: test
Scope: tests,web,docs
Risk: high
Parallel: false
Depends on: 0133,0134,0181
Tags: uml,w1,qualification

## Goal

Exercise the transferred fe03821 package including its Node runtime through Release Watcher MCP and Media Core acquisition and browser reading. Use only disposable state and a loopback source.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- docs/engineering/downloader-packaging.md
- docs/engineering/integration-harness.md
- docs/unified-media-library/architecture/integration-contracts.md
- internal/acquisition/downloader.go
- tests/integration/run-watch-qualification.sh
- web/e2e/watchProcesses.ts
- web/e2e/watchQualification.ts

## Files allowed to edit

- tests/integration/run-watch-qualification.sh
- tests/integration/watch_qualification_test.go
- tests/integration/qualification/loopback-narou.mjs
- web/e2e/watchProcesses.ts
- web/e2e/watchQualification.ts
- docs/engineering/integration-harness.md
- docs/engineering/downloader-packaging.md
- docs/progress.md
- docs/implementation-plan.md
- .tasks/0184-qualify-the-transferred-narou-downloader-with-watcher-and-reader.md

## Files forbidden to edit

- .agentic/**
- .github/**
- narou-transfer/**
- internal/**
- deploy/**
- web/package.json
- web/pnpm-lock.yaml

## Steps

1. Pin the transferred archive before extracting into private scratch
2. Exercise the real JS and Node with only the episode transport mapped to the loopback fixture
3. Check exact chapter bytes through restart and replay and verify the existing fixture path still works

## Acceptance criteria

- Reject wrong archive before execution and never downgrade to the simulator
- Real downloader publishes the initial five and the next three chapters with the storage guard enabled
- Verify every chapter and reject duplicate fetches after interruption and cursor loss
- Keep screenshots and evidence explicit about simulated source and real versus simulated client

## Invariants

- No live grants or sources and no installation or service changes in this task
- Keep user package unmodified and out of version control

## Required evidence

- Record the SHA and runtime of the bundle and a negative case and both browser outcomes in docs/progress.md

## Review questions

- Can a changed package run or an invalid input accidentally hit a real source or report a fixture pass as real?

## Counterexample searches

- Missing wrong or tampered archive
- Unexpected URL or redirect
- Incorrect chapter formatting or retries after restart

## Verification

- `{"id":"contracts","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -mod=readonly -count=1 ./tests/integration && python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"with-package","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"bash tests/integration/run-watch-qualification.sh \"$(cd ../release-watcher && pwd -P)\" \"$(git rev-parse HEAD)\" 78b05059f5683b4d9ff28a54b66fc129b058f1a3 \"$PWD/narou-transfer/narou-text-downloader-fe03821.tar.gz\"","evidenceRef":"docs/progress.md"}`
- `{"id":"fixture","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"bash tests/integration/run-watch-qualification.sh \"$(cd ../release-watcher && pwd -P)\" \"$(git rev-parse HEAD)\" 78b05059f5683b4d9ff28a54b66fc129b058f1a3","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record the invocation and limits and observed package version
- Update the inventory and progress

## Notes

- Milestone: W1. Follow-up to 0133 and the operator transfer after 0134. Future tests only and none is claimed to pass today.
