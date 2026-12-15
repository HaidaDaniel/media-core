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

- The **real media-core binary**, built from this repository: `init`, work and
  edition `add`, `serve` (Library API), `acquire policy`, `acquire sync`,
  `acquire run` and `export`.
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

### Why a candidate and not the maintained downloader

The maintained `narou-text-downloader` package always fetches the real
`ncode.syosetu.com` and offers no URL override, so it cannot participate in an
offline qualification without contacting the external network. The candidate
keeps the protocol wire contract byte-identical and only rewrites the episode
host to the loopback fake provider (`QUALIFY_FAKE_BASE`). The maintained
package is therefore excluded from the offline qualification by design; its
source is never published from this repository.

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
- Library verification uses the production-exposed browser Library API over
  the owner session flow plus the durable `export` document: published
  revision id, three chapter rows with the exact candidate SHA-256 values, and
  the chapter text on disk under the library root.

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

Missing tools, a missing Release Watcher module, a failing build, a watcher or
media-core process that misbehaves, a downloader run that does not complete or
a revision that does not appear all exit non-zero with a stage-specific
message. Nothing is silently skipped except the optional Translator Agent
stage, whose absence is recorded in the stage log and summary.
