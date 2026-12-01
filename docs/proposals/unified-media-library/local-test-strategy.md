# Local integration test strategy

Status: PROPOSED. Everything runs on the DEV machine with temporary directories, test databases,
separate ports, fixtures and fake providers. No NAS, no real network for the default gate.

## Isolation model

- Each run uses `mktemp -d` roots: `$T/state`, `$T/library`, `$T/ta-outputs`, `$T/fake-narou`, `$T/watcher`.
- media-core: built binary + isolated `MEDIA_CORE_STATE_DIR=$T/state` + `MEDIA_CORE_LIBRARY_ROOT=$T/library` + ephemeral API key.
- release-watcher: isolated `RELEASE_WATCHER_STATE_DIR=$T/watcher`; feed it fixture event JSON (no live scan in default gate).
- translator-agent: isolated working dir with `config.*.local.yaml`, fake provider profile (no real LLM), separate `outputs/`, `original/`, `books/`.
- narou downloader: pointed at a local fake Narou HTTP server on its own port; fake server is deterministic and scriptable.
- Ports: allocate free ports per run (e.g. media-core 18080, fake-narou 18090) and never bind fixed public ports.
- No test touches `$HOME` data, real `media-core.db`, real library roots, or any deployed process.

## Fixtures

- Fake Narou server: serves an index page and N episode pages; supports commands to add episodes, change an episode's body/subtitle, return 404/500, delay, drop connection mid-stream, and rate-limit.
- Release-watcher fixture: a stored v1.0 envelope with a `release.added` event carrying three chapters (`NCODE/211..213`), plus a duplicate of the same `event_id` and a conflicting-payload replay.
- Fake provider for translator-agent: deterministic text transformation, configurable failure injection.
- Golden inventories: canonical `inventory.json` + `inventory_sha256` for regression.

## End-to-end acceptance scenario (must pass)

1. Add a work (and its edition) in media-core.
2. Import 10 original chapters (`0001..0010`) as source revision 1 via the Library API (or inbox).
3. Feed a release-watcher event announcing three new chapters (`0011..0013`).
4. media-core derives `missing_chapters=[11,12,13]` and creates a typed download job.
5. Fake downloader fetches only 11–13, emits protocol-v1 completion manifest with per-file hashes; media-core validates and publishes source revision 2.
6. translator-agent fetches the source revision into a fresh local cache and records the snapshot.
7. translator-agent determines untranslated chapters (all 13, or the 3 new if prior run exists).
8. Run mock translation for the missing chapters.
9. Publish a separate `TranslationVersion` (approved) via the Library API.
10. media-core reports `translation-progress` (translated/total/missing/stale) reflecting the new version.

## Negative / abuse cases (must pass)

| Case | Expected |
| --- | --- |
| Duplicate release event (same `event_id`) | No-op; no extra download job or revision. |
| Conflict replay (same id, different payload) | `identity_conflict`; no overwrite; original event intact. |
| Interrupted download | Job not marked complete; partial output not imported; retry resumes only missing chapters. |
| Changed source (chapter body/subtitle changed) | New revision; affected translation chapter becomes `stale`; no silent overwrite. Changed subtitle must NOT rename the file. |
| Network disconnect during publish/upload | Local run/approved translation preserved; idempotent retry publishes exactly once. |
| Retry after timeout | No duplicate revisions; CAS on current revision. |
| Concurrent publication of two revisions | One wins pointer; other gets `revision_conflict`; no corruption. |
| Missing/incorrect API key | `401`; wrong scope `403`; no data leak. |
| Path traversal (`../`, absolute, symlink escape, control chars) | `unsafe_path`; nothing written outside root. |
| Rollback | Repoint `current` to earlier revision; DB and API reflect it; history retained. |
| Crash mid-staging | Staging left/incomplete; `current` unchanged; next run reconciles; no partial serve. |
| Partial chapter set | Importer rejects incomplete inventory; no publish. |
| Filename with subtitle change | Stable `NNNN.txt`; inventory unchanged in numbering. |

## Assertions on invariants

- No test opens SQLite over a network mount (the harness asserts the DB path is a local temp dir).
- media-core and release-watcher tests pass with the translator-agent service stopped.
- translator-agent source-fetch works against a media-core that has no DEV/LLM dependency.
- Every published revision is reproducible: recompute `inventory_sha256` and compare.

## Opt-in real provider smoke (separate gate)

Default gate is fully offline. Real Narou smoke runs only when explicitly enabled:
```
INTEGRATION_REAL_NAROU=1 <harness> --real-narou
```
Conditions:
- Single known N-code with a small chapter range; strict delay; no scraping of many works.
- Network failure or upstream HTML change fails the gate rather than silently passing.
- Not part of CI; run manually on DEV when needed.
- Respect the downloader's documented rate limits and copyright note (personal use only).

## Tooling placement

- Prefer each repo's existing test runner (media-core Go tests + web vitest/playwright; release-watcher `scripts/verify-push.sh`; translator-agent `pytest`/`ruff`).
- The cross-repository harness (MC-0089) is a thin orchestrator (shell or Python in `tests/integration/`) that builds media-core, starts the fake Narou server, invokes the real CLIs/APIs, and asserts outcomes. It must not duplicate unit coverage already owned by each repo.
