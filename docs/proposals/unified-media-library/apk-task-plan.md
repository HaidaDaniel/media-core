# APK task plan (per repository)

Status: PROPOSED. Task files are NOT created here. File and claim them one at a time with a
registered owner after the human approves ADR-0001. IDs are the next free numbers observed on
2026-12-01: media-core `0083+`, release-watcher `0029+`, translator-agent `0553+`.
narou-text-downloader has no APK; governance decision required (see NAROU-DECISION).

Workflow reminder (AGENTS.md): register agent → claim → implement → commit candidate → verify →
independent review → gate → done → commit lifecycle bookkeeping separately. Separate worktree per
parallel mutable task; release the current doing/review task before claiming another.

## Overview

| ID | Repository | Milestone | Title | Depends |
| --- | --- | --- | --- | --- |
| MC-0083 | media-core | M1 | Library domain, schema, identity and library-root config | ADR approval |
| MC-0084 | media-core | M1 | Staged atomic source-revision publication + revision history | MC-0083 |
| MC-0085 | media-core | M1 | Authenticated Library read API (sources, revisions, chapters) | MC-0084 |
| MC-0086 | media-core | M1 | Authenticated Library write API (bindings, revisions, translation versions, progress) | MC-0085 |
| MC-0087 | media-core | M1/M5 | Manual inbox import + quarantine (optional SMB drop) | MC-0084 |
| MC-0088 | media-core | M3 | Release-Watcher chapter-event → source-binding/download-policy consumer | MC-0084, MC-0086 |
| MC-0089 | media-core | M6 | Cross-repository acceptance harness + fixtures | MC-0085–0088, NAROU-*, TA-* |
| MC-0090 | media-core | M0 | Cut a clean post-0079/0080 release (tag, checksums, gate) | — |
| MC-0091 | media-core | M7 | Deployment packaging + operator runbook (NAS, manual) | MC-0089 |
| RW-0029 | release-watcher | M3 | Verify/guarantee catalog chapter inventory + stable export cursor for binder | — |
| NAROU-0001 | narou-text-downloader | M2 | Completion protocol v1 + incremental acquisition + stable filenames + checksums + resume + tests | ADR approval, APK init |
| NAROU-0002 | narou-text-downloader | M7 | On-demand NAS packaging + typed job runner | NAROU-0001, MC-0086 |
| TA-0553 | translator-agent | M4 | Remote-library source fetch adapter + revision reconciliation (replace conflict-only for existing N-code) | MC-0085, ADR approval |
| TA-0554 | translator-agent | M4 | Publish approved translation versions to Library API (idempotent, offline-retry) | MC-0086, TA-0553, NAROU-0001 |
| TA-0555 | translator-agent | M6 | End-to-end acceptance with mock provider + stale detection | TA-0553, TA-0554 |

Later (explicitly out of this milestone): MC-00xx/TA-05xx remote translation job queue and DEV-worker auto-assignment.

## Reconciliation to filed media-core tasks (2026-12-02, PROPOSED mapping record)

The task IDs above are the original proposal's identifiers, not the IDs actually filed in the
media-core task system. The verified mapping is:

| Proposal ID | Proposal intent | Actual media-core task | Status |
| --- | --- | --- | --- |
| MC-0083 | Library domain, schema, identity, library-root config | 0084 (together with MC-0084) | done |
| MC-0084 | Staged atomic source-revision publication | 0084 | done |
| MC-0085 | Authenticated Library read API | 0085 | done |
| MC-0086 | Authenticated Library write API | 0085 (folded in) | done |
| MC-0087 | Manual inbox import + quarantine | open: 0095 | not started |
| MC-0088 | Release-Watcher chapter-event consumer | 0088 (event reconciliation) | done |
| MC-0089 | Cross-repository acceptance harness | open: 0094 | not started |
| MC-0090 | Clean post-0079/0080 release | not filed | operator decision |
| MC-0091 | Deployment packaging + operator runbook | not filed | NAS work remains prohibited |
| (unnumbered) | Typed Narou acquisition engine + bounded result transport | 0087 | done |
| (unnumbered) | 0085 documentation correction + finalize manifest race | 0089 | done |
| (unnumbered) | Bounded non-resident acquire tick + opt-in systemd units | open: 0092 | not started |
| (unnumbered) | Local Narou downloader packaging | open: 0093 | not started |
| (unnumbered) | Browser-session library reads and mutations | open: 0096 | not started |

This proposal remains PROPOSED; the canonical contract is `docs/engineering/content-library.md` and
the canonical decisions are in `docs/decisions.md`. Tasks 0092–0096 implement the remaining local,
unpublished work; no NAS access, SSH, deployment, release tag or external repository change is
authorized. See ADR-0024 (bounded non-resident scheduler) and ADR-0025 (browser-facing library
mutations) for the operator-approved decisions.

## Task specifications

### MC-0083 — Library domain, schema, identity, library-root config
- Goal: add `Source`, `SourceRevision`, `Chapter`, `TranslationVersion`, `TranslationChapter` domain types; migrations; `MEDIA_CORE_LIBRARY_ROOT` config with safe resolution (absolute, no symlink parents, local DB unchanged). No behavior change to existing catalog.
- Allowed: `internal/domain/**`, `internal/store/**` (new migrations), `internal/config/**`, `internal/app/**`, `docs/**`, `.tasks/…`.
- Forbidden: `web/**`, `deploy/**`, `.github/**`, existing migrations (append-only), `go.mod` (unless justified).
- Acceptance: migration applies on fresh + existing DB; config validated; unit tests for identity and traversal rejection; existing suite green.
- Verify: `go build ./... && go vet ./... && go test ./...`.

### MC-0084 — Staged atomic source-revision publication + revision history
- Goal: implement filesystem contract (staging → immutable revision → atomic `current` pointer → DB txn), idempotent by `inventory_sha256`, rollback-by-repoint. Reuse canonical-JSON hashing.
- Allowed: `internal/library/**` (new), `internal/store/**`, `internal/app/**`, `internal/config/**`, `tests/**`, `docs/**`, task file.
- Acceptance: crash simulation leaves no partial publish; duplicate publish is a no-op; changed-source produces new revision; rollback works. Property tests for hashing.
- Verify: `go test ./internal/library/... -race` + full `go test ./...`.

### MC-0085 — Authenticated Library read API
- Goal: bearer-key auth (hashed at rest, scopes `library:read`), read endpoints from `api-contract.md`, envelope/error reuse, path-safety, no directory listing.
- Allowed: `internal/httpapi/**`, `internal/app/**`, `internal/library/**`, `internal/config/**`, `tests/**`, `docs/**`, task file.
- Acceptance: 401/403 matrix; traversal rejects; chapter hash header correct; large-body bound; audit log.
- Verify: `go test ./internal/httpapi/... ./internal/library/... -race`.

### MC-0086 — Authenticated Library write API
- Goal: source binding, revision publish, translation version create/put/finalize, progress, download-jobs (typed only). Idempotency + CAS (`revision_conflict`) + translation `conflict` on source-hash mismatch.
- Allowed: as MC-0085 plus `internal/download/**` (new) if jobs live there.
- Acceptance: idempotent replay; concurrent publish CAS; source-change → translation stale/conflict; no arbitrary command/path accepted.
- Verify: `go test ./... -race`.

### MC-0087 — Manual inbox import + quarantine
- Goal: explicit ingest from `inbox/` only, reject escapes/symlinks, move invalid to `quarantine/` with reason, reuse revision publication.
- Acceptance: traversal/symlink/duplicate/partial cases; idempotent.
- Verify: focused tests.

### MC-0088 — Release-Watcher chapter-event consumer
- Goal: bind pending release events to a source/edition explicitly; derive `missing_chapters` for download jobs; never merge editions or invent numbers; duplicate events are no-ops.
- Depends on RW-0029 fixtures.
- Acceptance: three-new-chapters event → one download job with chapters `[211,212,213]` when prior inventory has 1..210; duplicate event no-op; count-only event creates no invented chapters.

### MC-0089 — Cross-repository acceptance harness
- Goal: implement `local-test-strategy.md` scenario with fake Narou server, fake provider, isolated dirs/ports.
- Acceptance: all 10 positive steps and all negative/abuse cases pass; real smoke is a separate opt-in gate.

### MC-0090 — Clean release (M0)
- Goal: from current `main`, rebuild artifacts, regenerate `SHA256SUMS`, tag `v0.x.y`, run release gate, publish verified assets.
- Acceptance: `sha256sum -c` passes; binary `version` matches tag; gate green; dark UI + artwork present.
- Note: no new feature code; this is release engineering for already-done 0079–0082.

### MC-0091 — Deployment packaging + operator runbook (M7)
- Goal: NAS packaging (systemd user/system units, config examples, backup/migration scripts) and the manual runbook. Documentation and packaging only; no NAS execution.
- Acceptance: runbook reviewed; scripts shellcheck/bash -n; no secrets committed.

### RW-0029 — Chapter inventory + export cursor guarantee
- Goal: confirm catalog-mode events always include `release_ids`/`releases[]` with stable chapter external ids, and expose a documented `events --after` cursor suitable for incremental MediaCore consumption. Add fixtures for "three new chapters" and idempotent replay. Only add producer code if a real gap is found.
- Allowed: `internal/source/**`, `internal/app/**`, `internal/cli/**`, `tests/**`, `docs/**`, task file (adjust to repo conventions).
- Verify: `scripts/verify-push.sh` (go test/vet/build + apk lint).

### NAROU-0001 — Downloader protocol v1 + incremental acquisition
- Goal: implement `src/novel_harness/sources/narou_invocation.py` protocol: read `NOVEL_HARNESS_NAROU_REQUEST`, write request-bound `completion.json` to `NOVEL_HARNESS_NAROU_COMPLETION`, nonzero exit on any failure, per-file SHA-256, exact expected inventory; add `--missing-only`/prior-inventory input; stable `NNNN.txt` filenames (subtitle in header/metadata only); temp+rename per file; resume; changed detection by hash; structured rate-limit/backoff; unit + fixture-HTTP tests.
- Governance: see NAROU-DECISION.
- Acceptance: parent `_verify_completion` accepts real output; partial download never reports complete; missing-only fetches only absent numbers; changed subtitle does not rename file.

### NAROU-0002 — On-demand NAS packaging + typed job runner
- Goal: package downloader for NAS as an on-demand/oneshot runner that polls/consumes typed MediaCore jobs (allowlisted argv construction), writes output to staging, uploads result to `/download-jobs/{id}/result`. No persistent arbitrary-command server.
- Acceptance: job lifecycle, failure reporting, resume; no shell/arbitrary argv.

### TA-0553 — Remote-library source fetch + revision reconciliation
- Goal: adapter that fetches a MediaCore source revision over authenticated HTTPS into a fresh local `.novel-import`-style dir (flat `NNNN.txt`), records snapshot (`inventory_sha256`, `request_sha256`). Replace conflict-only semantics for an existing N-code: new/changed chapters create a new local revision and update the index, instead of raising "already exists with different content". Preserve translations keyed by stable chapter identity; mark changed chapters stale.
- Allowed: `src/novel_harness/source_import.py`, `src/novel_harness/library*.py`, `src/novel_harness/sources/**`, `src/novel_harness/config.py`, `tests/**`, `docs/**`, task file.
- Acceptance: existing N-code with new chapters imports an updated revision; unchanged replay idempotent; changed chapter marks stale; source snapshot retained; offline (no MediaCore) still works with current local paths.
- Verify: `pytest` focused + full; `ruff`.

### TA-0554 — Publish approved translations to Library API
- Goal: after local approval, create a `TranslationVersion` and PUT chapters (idempotent by hash), finalize atomically; persist locally first; on network failure keep run/approved state and retry publication later; never duplicate.
- Acceptance: network-disconnect test leaves local run intact and publication retries to exactly-once; concurrent finalize safe; stale chapters rejected.

### TA-0555 — Mock-provider end-to-end + stale detection
- Goal: exercise full acceptance locally with fake provider; verify duplication, interruption, changed source, retries, auth.

## NAROU-DECISION (governance)
narou-text-downloader is a separate upstream repo (`sazanamix/narou-text-downloader`) with no APK or tests. Options:
- A (recommended): initialize APK v0.6.2 in that repo (`pnpm add -D agentic-project-kit`, `apk` init) and file NAROU-* tasks there. Keeps its lifecycle honest and independent.
- B: track a single short task inside translator-agent (which vendors it as an ignored checkout). Simpler but blurs repository ownership.
Human must choose before NAROU-0001 is claimed.

## Registration commands (illustrative)
```
# media-core
pnpm exec apk agent register --id <id> --platform <platform> --model <model>
pnpm exec apk claim 0083 --owner <id>
# release-watcher / translator-agent: same pattern with their local apk
```
