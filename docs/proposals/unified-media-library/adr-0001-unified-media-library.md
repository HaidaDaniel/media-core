# ADR-0001 — Unified Media Library across separate repositories

- Date: 2026-12-01
- Status: PROPOSED (not accepted; requires explicit human approval)
- Supersedes: nothing
- Related: media-core `docs/integration-contract.md`, translator-agent ADR-0046/ADR-0047

## Context

Four independent applications exist on the DEV machine and the NAS:

- media-core — canonical personal catalog (works/editions/progress) with a Go+SQLite binary, CLI, authenticated Web/MCP, and a versioned Release-Watcher import contract. It currently stores metadata and cover bytes only.
- release-watcher — publication monitoring over Narō and RSS, emitting immutable versioned events. Catalog-mode events already carry per-chapter inventory.
- translator-agent — local Japanese→Russian translation runtime with its own source-import contract, library roots, run state and EPUB export. It never talks to media-core or release-watcher.
- narou-text-downloader — a separate upstream repository that downloads Narō episodes to flat text files but cannot prove completeness and has no incremental mode.

The goal is a unified media library where acquisition, monitoring, cataloging and translation cooperate without merging repositories, sharing databases, or coupling their runtimes.

## Decision

### Responsibility split

| Concern | Owner |
| --- | --- |
| Canonical catalog: work/source/edition identity, content inventory, revision history | media-core |
| Library API (authenticated HTTP), download policies, import/export | media-core |
| Publication monitoring and versioned events (chapter-level when the source allows) | release-watcher |
| Validated source acquisition and incremental updates | narou-text-downloader |
| Translation pipelines, QA, local execution state, publication of approved results | translator-agent |
| Permanent content storage and stable server applications | NAS |
| Local runs, caches, experiments, source snapshots, working state | DEV |

### Invariants

1. Separate repositories and separate SQLite databases. media-core never opens another application's DB; consumers use versioned JSON/HTTP.
2. media-core and release-watcher remain fully functional with translator-agent and the DEV machine offline.
3. media-core has no runtime dependency on Python, an LLM, or a live DEV machine.
4. No SQLite file is opened across a network filesystem. media-core's DB lives on the local disk of the host running it.
5. Content files live under one configurable library root; immutable revisions are published atomically (staging + rename) and never mutated in place.
6. Cross-machine transport is authenticated HTTPS. SMB is an optional manual-import path, never the required translator-agent transport.
7. No arbitrary remote command execution. The downloader is driven only by typed acquisition jobs whose argv media-core constructs.
8. Translation state is keyed by stable chapter identity plus source hash; a changed source marks affected translations stale, never silently overwrites them.
9. media-core owns identity and catalog; translator-agent and narou downloader own acquisition/translation execution and publish results back to media-core.

### Content identity model (media-core extension)

- `Source`: canonical external identity, e.g. `narou:n2166fe`. Bound explicitly to one `Edition`. No fuzzy matching.
- `Chapter`: stable identity `(source_id, number)`; number derived from the producer's `external_id` (e.g. `N2166FE/211` → 211). Filenames are `NNNN.txt`; subtitle is metadata, not part of identity or filename.
- `SourceRevision`: immutable snapshot of all chapters for a source; identified by `inventory_sha256` over `[{number, filename, source_sha256}]`. New chapters or changed chapters create a new revision.
- `TranslationVersion`: per edition, language and translator run; references the source revision it translated; multiple versions coexist.
- `TranslationChapter`: keyed by stable chapter identity + source hash; status `draft|approved|stale`.

## Decision required (human)

Making media-core own content inventory and a Library API expands its current scope, which explicitly excludes content acquisition/rendering/delivery (`docs/scope.md:18`). The human must confirm:

1. media-core scope expansion to include content inventory, library root, Library API and download policies (recommended), OR an alternative owner.
2. Governance for narou-text-downloader: initialize APK in that repo (recommended) or track its single task inside translator-agent. It is a separate upstream repository today.
3. Storage root for phase 1: scratch directory on DEV (recommended) before any NAS path.

Until these are confirmed, implementation tasks must not be claimed.

## Consequences

Positive:
- Reuses release-watcher chapter events and translator-agent source-import/completion-protocol contracts.
- Keeps failure domains separate; an offline DEV machine or translator-agent never blocks catalog use.
- Immutable revisions + stable chapter identity make incremental acquisition, rollback and stale-translation detection well-defined.

Negative / cost:
- media-core gains a new schema area, filesystem contract and API surface (largest single work item).
- narou-text-downloader needs protocol v1, incremental logic, stable filenames and tests.
- translator-agent needs a remote-library adapter and revision-aware source reconciliation, replacing conflict-only import semantics for existing identities.
- Two storage stacks must be backed up coherently (DB on local disk, content on shared root).

Out of scope for this milestone: remote translation-job queue and automatic assignment of jobs to DEV workers. They are a later milestone and must not block baseline integration.

## Rejected alternatives

- Shared database / shared schema: violates separate databases and failure isolation.
- Monorepo merge: explicitly prohibited.
- Putting translation execution in media-core: violates "no Python/LLM on media-core" and current scope.
- SMB as the translator transport: not authenticated per request, poor failure semantics, not portable across NAS/DEV.
- Downloader as a persistent front-end server executing arbitrary commands: security and operational risk; violates invariant 7.
