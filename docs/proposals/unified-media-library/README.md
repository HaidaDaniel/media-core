# Unified Media Library — cross-repository integration proposal

Status: PROPOSED. Audit and architecture only. No implementation, no NAS access, no deployment.
This directory is additive; it does not change existing contracts, tasks or runtime behavior.

Owner of this proposal: cross-repository integration planning (DEV).
Scope: `media-core`, `release-watcher`, `translator-agent`, `narou-text-downloader`.

Nothing here is canonical until the human approves the contract and the per-repository
APK tasks are filed and claimed. Labels used throughout:

- VERIFIED — observed directly in a local checkout during this audit.
- ASSUMED — stated by the operator, documented upstream, or inferred; not re-verified here.
- PROPOSED — a design decision this document recommends.

## Documents

| File | Contents |
| --- | --- |
| `adr-0001-unified-media-library.md` | Architecture decision record (responsibility split, invariants, consequences). |
| `filesystem-contract.md` | Configurable library root, layout, identity, revisions, staging, atomic publish, backup. |
| `api-contract.md` | Authenticated HTTP Library API v1: endpoints, auth, envelope, idempotency, errors. |
| `dependency-graph.md` | Milestones M0–M7, dependency edges, parallelism. |
| `apk-task-plan.md` | Per-repository APK task specifications (ready to file). |
| `local-test-strategy.md` | Isolated DEV environment, acceptance scenario, negative/abuse cases, opt-in real smoke. |
| `release-commands.md` | Exact verified build/test/release commands per repository. |
| `nas-deployment-runbook.md` | Manual operator runbook for later NAS work (UNEXECUTED). |

## Phase A — verified repository state (2026-12-01)

### media-core (`/home/nodecall/projects/personal/media-core`)
- VERIFIED branch `main`, HEAD `9acf48c` ("Merge feature/dark-ui-covers-0079 into main"), tracking `origin/main`, clean tree.
- VERIFIED tasks `0079` (dark UI + provider cover discovery), `0080` (artwork remediation), `0081` (APK v0.6.2 upgrade), `0082` (planning contract) are all `State: done`; `docs/progress.md` records completion.
- VERIFIED APK pinned `agentic-project-kit` `github:HaidaDaniel/AgenticProjectKit#v0.6.2` (`package.json`).
- VERIFIED hosted CI `.github/workflows/ci.yml` (Go build/vet/test/race, web tsc/vitest/playwright, release build, backup smoke) and `.github/workflows/release-gate.yml` (tag-triggered, full verification, dual-arch artifacts, identity checks).
- VERIFIED only tag `v0.1.0`. The redesigned UI is on `main` but no new release tag was cut.
- VERIFIED `release/` holds local, git-ignored, untagged binaries built from `078d81a` reporting `media-core dev`. `release/SHA256SUMS` does NOT match these binaries (`sha256sum -c` fails); the manifest is stale (pre-0079/0080). Regenerate via the release build before any distribution.
- VERIFIED capability gaps relevant to this proposal: NO `library_roots`, NO content inventory, NO source/chapter files, NO EPUB/PDF export, NO content staging/quarantine/inbox, NO download policies, NO translation versions, NO library HTTP API. `docs/scope.md:18` explicitly lists content acquisition/rendering/delivery and translation execution as out of scope.

### release-watcher (`/home/nodecall/projects/personal/release-watcher`)
- VERIFIED branch `main`, HEAD `1a55d5d`, clean tree. APK pinned `v0.5.2`.
- VERIFIED event contract v1.0 in `docs/integration-contract.md` (also referenced as authoritative by media-core). `events --json` envelope with opaque event-id cursor.
- VERIFIED catalog-mode events already carry per-chapter inventory: `release_ids` plus `releases[]` with `external_id` (e.g. `N2166FE/211`), `kind: "chapter"`, `number`, `title`, `url`. A single `release.added` event can carry three new chapters (`docs/integration-contract.md:225-275`). Count-only events carry no chapter ids.
- VERIFIED adapters: Narō (official API + catalog) and generic RSS/Atom only. Dedupe via `dedupe_key` UNIQUE + `ON CONFLICT DO NOTHING`.
- VERIFIED task system: latest task `0028` done; `0026` blocked (Hermes trust), `0027`/`0009` todo. No hosted CI; Lefthook + `scripts/verify-push.sh`.
- ASSUMED (docs claim, not re-verified) deployment on NAS; docs also state the MCP autostart fix still needs a live redeploy.

### translator-agent (`/home/nodecall/projects/personal/translator-agent`)
- VERIFIED branch `master`, HEAD `4ee4ea7f`, clean tree, APK `v0.6.2`.
- VERIFIED source import contract `SourceImportRequest`/`ImportResult` v1 and `NarouFilesystemAdapter` in `src/novel_harness/source_import.py`; staged `.novel-import-*` → atomic `os.rename`; writes `novel.json` + `source-import.json`.
- VERIFIED conflict behavior: if the same source identity already exists with different inventory/content, import raises `Source identity already exists with different metadata/content or is ambiguous` (`source_import.py:227-231`) and also refuses an existing destination (`:253-254`). This is the "conflict-only import" that blocks ingesting new chapters of an existing N-code.
- VERIFIED request-bound Narou completion protocol v1 exists on the parent side (`src/novel_harness/sources/narou_invocation.py`) with env vars, request/response SHA-256 binding, per-file hashes, timeout, output-outside-library-roots, empty fresh output dir.
- VERIFIED the downloader does NOT implement protocol v1 (no matches for `NOVEL_HARNESS|completion|request_sha256`). ADR-0047 says companion integration is pending.
- VERIFIED `library_roots` config exists (`config.py:64-65`), default `./original`; translations stored per run under `outputs/runs/<run_id>` with frozen manifests; EPUB export exists (`src/novel_harness/exporting.py`); NO PDF export; NO external publication; NO media-core or release-watcher integration anywhere.

### narou-text-downloader (Narou Downloader)
- VERIFIED location: nested checkout at `/home/nodecall/projects/personal/translator-agent/narou-text-downloader`.
- VERIFIED it is an INDEPENDENT Git repository (own `.git`, toplevel = itself), git-ignored by translator-agent (`.gitignore` `/narou-text-downloader/`), NOT tracked by translator-agent. Remote `origin = https://github.com/sazanamix/narou-text-downloader.git`. Branch `main`, HEAD `7a26f53`, clean.
- VERIFIED no APK tooling, no tests (`*.test.*`/`*.spec.*` absent), `package.json` v0.1.0.
- VERIFIED capability gaps: `episode` subcommand supports `--url/--range/--all/--out/--delay` only. `--all` re-downloads every chapter (no missing-only). No completion manifest, no checksums, no resume, no changed-chapter detection, no structured rate-limit/backoff. It exits 0 even when `successCount < total` (partial failure). Filenames are `NNNN_<subtitle>.txt`, so a changed subtitle renames the file and breaks number-based inventory. `pdf` subcommand is documented as broken/suspended.

## Confirmed discrepancies and blockers

1. VERIFIED SCOPE CONFLICT (decision required): media-core currently excludes content acquisition/rendering/delivery and has no content/library-root model, yet the requested split makes it own canonical content inventory, a Library API and download policies. This is a deliberate, large scope expansion. See ADR-0001 "Decision required".
2. VERIFIED Narou Downloader is a separate upstream repository without APK, tests, or completion protocol v1. It cannot prove completeness and drops per-chapter failures silently.
3. VERIFIED translator-agent's import is conflict-only for an existing N-code; incremental acquisition of new chapters cannot currently be ingested.
4. VERIFIED media-core `release/SHA256SUMS` is stale versus the local binaries; no post-0079 release tag exists. A clean release must be rebuilt and re-hashed.
5. VERIFIED no cross-repository integration code exists today (translator-agent: none; media-core: Release-Watcher metadata import only).
6. VERIFIED media-core docs say "Not deployed or published", while the operator says MediaCore is deployed on the NAS. Cannot verify (no NAS access). Treat deployed state as ASSUMED/conflicting.
7. VERIFIED release-watcher docs say "no HTTP server / no MCP-over-HTTP" while MCP-over-HTTP is implemented; documentation is stale. Does not block integration.

## Hard constraints honored by this proposal

- Separate repositories and separate databases. No monorepo.
- MediaCore and Release Watcher keep working with Translator Agent offline; no mandatory Python/LLM/DEV dependency in MediaCore.
- No SQLite over a network filesystem. MediaCore DB stays on the host's local disk; only immutable content sits on the shared library root.
- Cross-machine transport is authenticated HTTP; SMB is an optional manual-import convenience only.
- No arbitrary remote command execution; the downloader API accepts typed acquisition jobs only.
- NAS is not contacted, changed or verified in this phase.

## Next step

Human approves ADR-0001 (especially the media-core scope expansion and the Narou repo/task governance) before any implementation task is claimed.
