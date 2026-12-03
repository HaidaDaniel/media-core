# Task 0094 - Build isolated local cross-repository integration harness

State: done
Owner: opencode-media-core-harness-20261202
Mode: mvp
Lane: implementation
Scope: tests,harness,fixtures
Risk: high
Parallel: true
Depends on: 0091
Tags: m3,m6,harness,integration

## Goal

Implement the local-test-strategy acceptance scenario with a fake Narou HTTP server, fake Release Watcher events, isolated state/library/staging directories and ports, driving the real media-core CLI and API. Cover the positive steps and the negative/abuse cases without contacting NAS, external providers or Translator Agent.

## Context files

- AGENTS.md
- docs/progress.md
- docs/integration-contract.md
- docs/proposals/unified-media-library/local-test-strategy.md
- docs/proposals/unified-media-library/release-commands.md
- tests/contracts/release-watcher/envelope_nested.json
- internal/cli/acquisition.go

## Files allowed to edit

- tests/integration/**
- tests/contracts/fixtures/integration/**
- docs/engineering/integration-harness.md
- docs/progress.md
- .tasks/0094-build-local-integration-harness.md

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
- docs/proposals/**
- docs/architecture.md
- docs/decisions.md

## Steps

1. Add a harness package under tests/integration that builds the media-core binary into a temp dir, starts a fake Narou HTTP server on 127.0.0.1:0, and creates isolated state, library-root, staging and event directories.
2. Seed source URLs through a test-only seam because media-core persists only https syosetu URLs from events; never weaken production URL validation.
3. Drive the release-event sync path with canned nested and flat envelopes, run the acquisition engine against the fake server, and assert inventory, revisions, translation versions and download-job state through the real CLI/API.
4. Implement the positive acceptance steps from local-test-strategy.md and the documented negative/abuse cases (replay, out-of-order events, partial manifests, symlink escape, wrong hashes, unbound sources, count-only events).
5. Add an opt-in real-Narou gate behind an environment variable that is SKIPPED by default; it must never run in the default suite.
6. Document harness commands, isolation rules and the real-smoke opt-in boundary.

## Acceptance criteria

- The default `go test ./tests/integration/... -race` passes offline with no NAS, SSH, external provider or Translator Agent dependency.
- Fake server and event fixtures use ephemeral ports and temp directories; no test leaves state outside its temp root.
- All documented positive steps and negative/abuse cases are exercised with explicit assertions.
- The real-Narou gate is opt-in and skipped by default.
- Production URL validation, the bearer-only machine API and the no-arbitrary-command rule are unchanged.

## Invariants

- No NAS access, SSH, deployment, release tag or network provider call in the default suite.
- No production code or validation is weakened to accommodate test fixtures.
- All harness artifacts are gitignored temp files; no real user content is read.

## Review questions

- Does any default test contact an external host or require credentials?
- Is the fake server bound only to loopback with an ephemeral port and torn down reliably?
- Are the negative cases asserting absence of mutations, not just error strings?
- Could the harness accidentally seed untrusted state into a real state dir or library root?

## Counterexample searches

- Inject a symlink inside the fake library root and assert rejection.
- Replay the same event envelope twice and assert one job.
- Supply a completion manifest with one wrong chapter hash and assert no publication.
- Set the real-Narou env var and confirm the default CI path still skips it unless explicitly enabled.

## Verification

- `{"id":"integration-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./tests/integration/... -race"}`
- `{"id":"contract-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./tests/contracts/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/integration-harness.md: commands, isolation, fixture contract and opt-in real smoke.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M6. Implements the harness called for by the unified-library proposal but never filed under the original MC-0089 ID.
- Candidate 48b2a441d3655835265bb2d0c682ec5e30331a8d: all required checks passed; independent review passed. See .agentic/evidence.jsonl for candidate-bound evidence.
- No external repository is modified by this task.
