# Local integration harness

Task 0094 provides an isolated, offline acceptance harness for the unified
media library. It builds no external dependency, contacts no NAS, uses no SSH
and never requires Translator Agent or a real provider.

Task 0101 adds a separate multi-process qualification (below) that exercises
real OS processes — the media-core binary, a real Release Watcher binary and a
downloader candidate — still fully offline.

## Layout

- `tests/integration/harness.go` — fake Narou HTTP server on `127.0.0.1:0`,
  isolated temp state/library/event roots, hit recording and configurable
  request failures.
- `tests/integration/integration_test.go` — real CLI event sync plus positive
  and negative scenarios.
- `tests/contracts/fixtures/integration/` — count-only and out-of-order
  producer fixtures.

Production media-core persists only https syosetu URLs from events, so the
harness never weakens URL validation. Fake source URLs are used only by the
fake server helper and are not injected through the event path.

## Run

```sh
go test ./tests/integration/... -race
go test ./tests/contracts/... -race
```

The default suite is fully offline. Every server and directory is ephemeral and
torn down by `t.Cleanup`.

## Scenarios

Positive: nested Release Watcher event with three new chapters synchronizes
through the real CLI; an identical replay does not create a second job or
event state; the fake server serves canonical chapter bodies.

Negative/abuse: malformed envelope version is rejected; count-only events never
invent chapter numbers; out-of-order removal events are accepted as ignored
without mutating inventory; a symlinked event source creates no job; a
configured fake-server failure returns a non-200 status without any real
provider call.

## Opt-in real smoke

Set `INTEGRATION_REAL_NAROU=1` only for a deliberately operator-run smoke with
real provider access. The default suite never performs this call and the
harness continues to use its isolated fake server regardless of the variable.
No NAS, SSH, deployment or release action is part of this harness.

## Multi-process qualification (task 0101)

One documented command runs the whole qualification with a truthful exit code:

```sh
bash tests/integration/run-qualification.sh
```

### What runs

- The **production media-core release binary**, built by
  `scripts/build-release.sh` (real Vite Web UI embedded, host artifact
  copied into the scratch bin): `init`, work and edition `add`, `serve`
  (browser and machine Library APIs plus the Web UI shell), `acquire
  policy`, `acquire sync`, `acquire run`, `api-key create` and `export`.
- The **real Release Watcher binary**, built from the sibling `release-watcher`
  module (`QUALIFY_WATCHER_REPO`, default `../release-watcher`; consumed
  read-only). It stores a five-chapter baseline from the fake catalog, the fake
  inventory then grows to eight chapters, a real `scan --all` detects the new
  chapters and `events --json` exports the `release.added` envelope.
- A **protocol-compatible downloader candidate**
  (`tests/integration/qualification/protocol-candidate.mjs`), invoked by the
  media-core acquisition engine exactly like a packaged downloader:
  `NOVEL_HARNESS_NAROU_PROTOCOL=1`, request/completion files, canonical
  `%04d.txt` output and a completion manifest with per-chapter SHA-256.
- The **Translator Agent candidate** (`../translator-agent`, consumed
  read-only) when available: its production OpenAI runner is driven against
  its own loopback `MockProvider` — mock inference only, no real model. Its
  absence is recorded as `skipped` and keeps the qualification green
  (task step 3); a misbehaving candidate is a hard failure.

### Downloader in the 0101 harness

The 0101 harness uses a protocol simulator pointed at the local provider
through `QUALIFY_FAKE_BASE`. Media Core supplies canonical episode URLs to
the maintained client. To exercise its actual parser, output format and
completion protocol offline, use the separate [W1 package check](#w1-with-the-transferred-package-0184).

### Isolation model

- The only network endpoint anywhere is the loopback fake Narou provider
  (`tests/integration/fakenaro/main.go`, built from this repository). It
  serves both the NCDE API endpoint consumed by Release Watcher and the
  catalog/episode pages consumed by the candidate. Chapter inventory lives in
  a JSON state file the orchestrator rewrites between phases; nothing restarts.
- `RELEASE_WATCHER_ALLOW_PRIVATE_HOSTS=1` exists solely so the watcher may dial
  the loopback fake past its SSRF guard.
- Every process state lives under `tmp/apk/multi-process-qualification/`
  (gitignored scratch); the evidence summary is written to
  `tmp/apk/multi-process-qualification/evidence/summary.json`. Spawned servers
  are killed by an exit trap.
- Library verification uses the browser Library API over the owner session
  flow, the durable `export` document, and — since task 0103 — the machine
  Library API with a scoped bearer key against the same production
  listener: published revision id, three chapter rows with the exact
  candidate SHA-256 values, chapter bytes read back over bearer HTTP, and
  the chapter text on disk under the library root.

### Stage classification (task 0103)

Every stage is recorded in `evidence/summary.json` together with a
`stage_kinds` transport classification. Summary:

| Stages | Kind |
| --- | --- |
| `build` | Local build of the production release artifacts plus fakenaro/release-watcher from source |
| `fake-provider` | Loopback fixture HTTP server (real process, fake Narō wire shapes) |
| `watcher-add`, `watcher-scan`, `watcher-emit` | Real Release Watcher binary, real HTTP to the loopback fixture |
| `mediacore-init/add/owner/policy/sync/export` | Production media-core CLI subprocesses |
| `mediacore-serve`, `mediacore-session`, `mediacore-bind`, `mediacore-revision` | Real HTTP against the production binary (browser session + CSRF) |
| `mediacore-run`, `download-publish` | Acquisition engine driving the downloader **protocol candidate** subprocess (fixture downloader, real protocol files) against the loopback fake; verification by HTTP, export and filesystem |
| `production-machine-api` | **Mandatory real HTTP**: production Web UI shell at `/` plus bearer machine Library API (work/source/revisions/chapter) with browser/machine separation negatives; hard-fails on 404 or placeholder shell |
| `translator-mock` | Real Translator Agent runner process with **mock inference** (fixture model), optional stage |

Fixture/mock stages prove protocol and wiring behavior; they are not
evidence that the maintained downloader reached the real provider or that
a real model translated anything. Only `production-machine-api` and the
browser/CLI/HTTP stages exercise the deployed-shape binary end to end.

### Fixture contract

The fake provider mirrors the real Narō wire shapes: the NCDE API answers with
a two-element array (header with `allcount`, then metadata with `title`,
`ncode`, `general_all_no`, `general_lastup`, `novel_type`, `end`); catalog
pages list `p-eplist__subtitle` links with `p-eplist__update` timestamps, and
an empty later page is the clean pagination exhaustion signal. The downloader
protocol is v1 (`narou-episode-download` / `flat-utf8-txt-v1`): the request
carries the canonical source identity and `request_sha256`, the completion
manifest must echo both and match the expected chapter set exactly.

### Truthful failure

Missing tools, a missing Release Watcher module, a failing build (including
the production release build), a watcher or media-core process that
misbehaves, a downloader run that does not complete, a revision that does
not appear, or a `production-machine-api` failure all exit non-zero with a
stage-specific message. Nothing is silently skipped except the optional
Translator Agent stage, whose absence is recorded `skipped` in the stage
log and summary; a skipped Translator stage must not be reported as a
cross-repository integration PASS.

## W1 browser qualification (0133)

This is a separate two-checkout check. Standard Go and Playwright suites
alone do not execute it. Keep the 0101 command above for its machine API,
export and optional translator coverage. From the Media Core checkout,
with the normal web dependencies and Playwright Chromium already installed,
a populated Go module cache and Node supporting `node:sqlite`, run

```bash
bash tests/integration/run-watch-qualification.sh \
  /absolute/path/to/clean/release-watcher "$(git rev-parse HEAD)" \
  78b05059f5683b4d9ff28a54b66fc129b058f1a3
```

Use trusted, reviewed candidates in dedicated checkouts with no concurrent
builds. Confirm that any newer watcher still directs **both** Narou API and
catalog requests to the injected loopback endpoints before qualifying it.
The script checks the two full HEADs, tracked build inputs and override
names. It builds the real CLI binaries with the Go proxy disabled. An
overlay embeds the temporary Vite output in Media Core. It never supplies
a replacement watcher implementation. Missing candidates or executables,
dirty inputs, launch failures and an absent result fail the command.
The bare SPA placeholder does not pass the browser workflow.

Each run creates its own `tmp/apk/watch-qualification.*/` and prints that
path. The subprocesses use a fresh home, random keys and local ports. The
server, watcher, fake provider and databases are disposable. The evidence
folder contains the candidate and executable digests, per-chapter hashes,
counts and four screenshots. No existing library, installation, secret
or grant is required. The permission file is synthetic, restricted to the
fixture N-code. Never copy it to an installation.

Observed on Linux amd64, Go 1.27.1, Node 26.15.0, pnpm 12.29.0,
Playwright 1.65.1, Chromium, with the watcher pinned above. The matching
Media Core candidate and verification receipts are recorded under 0133
in [progress](../progress.md). The negative Go case first failed because
the entry point was absent. It now proves that missing arguments, missing
watcher trees and symbolic branch names fail with explicit diagnostics.

| Observation | Browser and process evidence |
| --- | --- |
| Add and monitor | One confirmed Narou source from the real mounted Add screen. Silent baseline, zero imported releases, five discoverable originals, zero local texts. |
| Manual missing set | Dialog listed 1–5. One confirmed POST and one run published five texts. [Read chapter 5](../../tests/integration/qualification/watch-five.png). |
| Automatic delta | Enable automatic downloads in Content. Advance the fake to eight, execute the real watcher scan and abort the next projection in the temporary DB. One event persisted, one pending inbox row, zero receipts, one old revision. The UI withheld new actions and kept the old original visible. |
| Restart | Remove only the injected fault. Restart both services on their existing test state. The old session got 401. Fresh login and a tick completed one additional job for 6–8. The inbox drained to zero. [Read chapter 8](../../tests/integration/qualification/watch-eight.png). |
| Replay | Run another tick and then replace the local cursor with an invalid value. A subsequent tick restored the prior cursor. One metadata event, one receipt, two jobs with one attempt each, two published revisions. Each of the eight fixture episodes was requested exactly once. |
| Capability loss | Restart the watcher read-only. Manual scan was visibly unavailable and disabled. Restoring writes re-enabled the control. |

All five, then all eight chapter bodies and SHA-256 values matched the
independently constructed fixture strings in the session reader and
inventory. Both screenshots include the synthetic title. There is no real
source access or permission, maintained downloader, systemd schedule, NAS,
inference, translation or phone hardware qualification in this check.
The provider is `fakenaro`, the downloader is `protocol-candidate.mjs`.
The interruption is a deterministic SQL abort between projections, with
controlled process restarts. Power loss is outside the result.

## W1 with the transferred package (0184)

On Linux x86-64 with glibc, add the private transfer archive as the fourth
argument to the existing W1 command. The three-argument variant still
uses the simulator. Run from the Media Core root.

```bash
bash tests/integration/run-watch-qualification.sh \
  "$(cd ../release-watcher && pwd -P)" "$(git rev-parse HEAD)" \
  78b05059f5683b4d9ff28a54b66fc129b058f1a3 \
  "$PWD/narou-transfer/narou-text-downloader-fe03821.tar.gz"
```

The trusted transfer has SHA-256
`de5372e83fb417f618605b974875a5dee0f30953bc99bc645693c88cab106c2d`.
The harness checks a private copy before extracting it, verifies the
package checksums, uses its Node 26.15.0 and deletes the temporary
transfer on exit. A missing or changed input fails the run. No archive,
source tree, grant or production settings belong in Git.

The test launcher installs a fetch adapter before loading the actual
CLI. It maps only the eight expected synthetic episode URLs to the local
HTTP server and rejects redirects. This is specific to the pinned client
and its use of fetch. There is no general network sandbox for other code.
The browser verifies the Japanese chapter header, body, line breaks and
SHA-256 of every chapter independently. Both serve and acquire use the
same disposable guarded library. Check the evidence for
`realDownloader=true`, `storageGuard=true`, `realSource=false` and hashes
of the CLI, Node, archive and test transport. A pass covers the local
integration only. It grants no authority to fetch a real book.
