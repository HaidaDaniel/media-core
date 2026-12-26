# Task 0101 - Qualify multi-process unified library integration

State: done
Owner: opencode-media-completion-20261214
Mode: mvp
Lane: implementation
Scope: tests,docs,httpapi,cli
Risk: high
Parallel: false
Depends on: 0098,0099
Tags: m6,integration,qualification

## Goal

Build an executable multi-process integration qualification for the Unified Media Library: real Release Watcher binary, a maintained Narou Downloader (or protocol-compatible candidate), the actual MediaCore binary + Library API, and the Translator Agent candidate when available, wired with mock inference only. Deliver a repeatable command sequence and evidence, with no expensive translation experiments.

## Context files

- AGENTS.md
- docs/engineering/integration-harness.md
- docs/project.md
- docs/progress.md

## Files allowed to edit

- docs/progress.md
- .tasks/0101-qualify-multi-process-unified-library-integration.md
- tests/integration/**
- docs/engineering/integration-harness.md
- internal/httpapi/browser_library.go
- internal/httpapi/browser_library_test.go
- internal/cli/library_content.go
- internal/cli/library_content_test.go
- tmp/apk/**

## Files forbidden to edit

- .tasks/*.md other than 0101's own task file
- docs/implementation-plan.md
- internal/library/** other than read-only inspection
- scripts/check-planning.py

## Steps

1. Extend the 0094 local harness so scenarios can spawn real external processes: the Release Watcher Go module (cmd/ entry) and the Narou Downloader Node package (dist/), each in an isolated scratch state directory under tmp/apk/.
2. Wire the MediaCore binary under test against a fresh Library API store; drive the acquisition pipeline: watcher emits -> MediaCore ingests events -> downloader candidate produces chapter text -> revisions publish.
3. Add the Translator Agent candidate as an optional process; when present, run it against mock inference only (no real translation experiments). When absent, record its absence in evidence and keep the scenario green without it.
4. Coordinate any additive API needs (endpoints, payload fields) with the Translator Agent implementation agent before depending on them; record the coordination in the task Notes.
5. Encode the qualification as a single documented command sequence (script or make-style entry under tests/integration/) with explicit pass/fail output and evidence artifacts.
6. Run the qualification at least once end-to-end; record commands, results, and artifact locations in the task Notes and docs/engineering/integration-harness.md.

## Acceptance criteria

- One documented command runs the multi-process qualification and exits with a truthful pass/fail.
- Real Release Watcher and MediaCore binaries participate; the downloader is the maintained package or a protocol-compatible candidate; Translator Agent is exercised via mock inference when available.
- No scenario contacts external network services or NAS hosts.
- Additive API changes (if any) are coordinated, additive, and tested.
- Evidence references (commands, logs, artifact paths) are recorded in tracked docs.

## Invariants

- Mock inference only; no paid or expensive translation calls.
- External repos are consumed read-only; no edits outside media-core.
- Scratch state stays under tmp/apk/; durable evidence goes to declared repo locations.

## Review questions

- Does the qualification fail if any real process is missing or misbehaving (not silently skip)?
- Is every external process isolated in its own scratch state?
- Were additive API needs coordinated and are they backward-compatible?

## Counterexample searches

- Search the harness for hardcoded state paths outside the scratch root.
- Search for any outbound network call in qualification scenarios.

## Verification

- `{"id":"integration-qualification","type":"automated","required":true,"environment":"local","profile":"report","command":"bash tests/integration/run-qualification.sh"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"go-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/httpapi/... ./internal/cli/..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/integration-harness.md: document the multi-process qualification command, isolation model, fixture contract, and Translator Agent optionality.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- All changes to sibling repositories release-watcher, narou-text-downloader and translator-agent remain forbidden. APK path patterns are repository-relative. W0 moved these three external exclusions here to preserve the boundary without invalid parent traversal globs.

- Milestone: M6. Builds on the 0094 local harness (docs/engineering/integration-harness.md) and requires the 0098 runtime fixes and 0099 import extensions to qualify the full library surface.
- Pre-verification baseline: release-watcher is a Go module with cmd/ entrypoints; narou-text-downloader is a Node package with a built dist/; translator-agent has active work in its own checkout and must stay untouched. Build artifacts for release-watcher and MediaCore are produced locally by scripts/build-release.sh (CGO-disabled Linux binaries) and go build; nothing is published.
- Regression tests are to be created by this task; none is claimed to pass today.
- Implementation (2026-12-15): the qualification is `bash tests/integration/run-qualification.sh` (single documented command, truthful exit code). Components: `tests/integration/fakenaro/main.go` (loopback-only fake Narō API + catalog + episode server, JSON state file, `LISTENING <addr>` handshake), `tests/integration/qualification/protocol-candidate.mjs` (protocol v1 downloader candidate; only behavioral difference from the maintained package is the episode host rewrite to the loopback fake via `QUALIFY_FAKE_BASE`), `tests/integration/qualification/drive.mjs` (HTTP helper: free-port, wait-ready, session login, bind-source, edition-content checks), `tests/integration/qualification/translator_mock.py` (production DirectOpenAIRunner against the translator-agent's own loopback MockProvider; exit 3 = unavailable).
- Maintained-downloader exclusion: the maintained narou-text-downloader always fetches the real ncode.syosetu.com with no URL override, so it cannot join an offline qualification; the task explicitly allows a protocol-compatible candidate, which is what runs. The maintained package's source is never published from this repository.
- Translator stage (step 3): available in this environment and PASSED — the production runner executed against MockProvider with mock inference only (evidence `tmp/apk/multi-process-qualification/evidence/translator-mock.json`). When the candidate is absent the stage is recorded `skipped` and stays green; a misbehaving candidate is a hard fail.
- Additive API coordination (step 4): the qualification needed no additive API changes — no coordination with the Translator Agent implementation agent was required, and no endpoints or payload fields were added.
- Library verification path: the production `serve` binary does not register the machine `/api/v1/library/*` namespace (`WithAssets` rebuilds the route table without it; only `buildMux` registers it) — recorded as a qualification finding, fixing it touches internal/httpapi/server.go|assets.go which are outside this task's allowed files beyond the browser-library pair; the qualification therefore drives the production-exposed browser Library API over the owner session flow and cross-checks with the durable `export` document (revision id, chapter rows with exact SHA-256 values, on-disk chapter text).
- End-to-end result (2026-12-15, local): QUALIFICATION PASS — 8 stages: build, fake-provider, watcher-add (5-chapter baseline), watcher-emit (release.added for chapters 6-8, `ncode:N2166FE`), mediacore-serve, mediacore-sync (1 queued job, 0 unbound), download-publish (candidate downloaded 6-8; revision published and verified via Library API + export + on-disk text), translator-mock (pass). Negative controls verified: `QUALIFY_WATCHER_REPO=/nonexistent` exits 1 with a stage-specific message (never silently skips); `QUALIFY_TRANSLATOR_REPO=/nonexistent` stays green with the stage recorded `skipped`.
- Evidence artifacts (gitignored scratch, regenerated per run): `tmp/apk/multi-process-qualification/evidence/summary.json` (stage log + result), `.../evidence/run-result.json`, `.../evidence/export.json`, `.../evidence/translator-mock.json`, per-process logs under `.../logs/`. Isolation: every process state under that scratch root; the only network endpoint is the loopback fake; spawned servers are killed by an exit trap.
- Canonical checks on the final candidate: `bash tests/integration/run-qualification.sh` PASS; `go build ./... && go vet ./...` PASS; `go test ./internal/httpapi/... ./internal/cli/...` ok; `python3 scripts/check-planning.py` PASS.
