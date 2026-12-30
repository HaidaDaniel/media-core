# Scope

## MVP

- One personal library, offline and local-first, with works, multilingual titles and edition lines for web/light/traditional novels, manga/manhwa/manhua, anime, movies, TV and `other`.
- Distinct personal consumption, intention and sourced publication status; edition progress/history, notes, 1–10 ratings, tags and external references.
- Explicit provenance-bearing adaptation/translation/version/story relationships, origin claims and corrections; no fuzzy merges.
- CLI, MCP stdio and HTTP over common application services. Web UI and Hermes/MCP are equally required before MVP completion.
- Library, quick add, work/edition details, related media and recent history screens. Manual title-only entry always works.
- Secure loopback HTTP by default, browser session protection, explicit authenticated TLS configuration for non-loopback access, and an optional explicit Trusted LAN plain-HTTP mode on one private interface with one local DNS name (no proxy or embedded DNS). No multi-user RBAC.
- Embedded React/TypeScript/Vite assets in one Go binary; no Node production dependency.
- SQLite migrations, restart durability, readable JSON export, consistent backup/restore, cross-process access tests.
- Idempotent Release Watcher file/stdin imports, explicit edition binding, pending imports and release history. Imported publication information never advances personal progress.
- Hermes same-host stdio and documented SSH stdio bridge for different hosts.

## Book and reader scope

[ADR-0028](decisions.md#adr-0028--reader-chapter-identity-and-local-request-ledger)
permits reading verified originals and selected published translations in
the browser, continuing from a saved position and adding stable chapter
keys with per-revision order. Existing chapter numbers and v1 API contracts
remain compatible. Reader positions, bookmarks, version choice and reviewed TXT/EPUB exports are available in the web and MCP clients. The owner also permits a local translation request
ledger and isolated test handlers. Dispatch remains disabled.

## Deferred

Provider-specific title normalization, vector search, full graph visualization, content acquisition execution inside media-core (acquisition remains the separate downloader's job), rendering and delivery beyond the approved book reader, translation execution, OCR/inpainting, hosted sync, social features and recommendation engines. Native remote Streamable HTTP MCP is implemented as an opt-in, authenticated transport for clients that cannot launch SSH/stdio; SSH remains the recommended NAS connection.

Per ADR-0023 the operator approved adding canonical content inventory and a Library API to media-core: original/translation content, a configurable library root, immutable source revisions, multi-version translations and download orchestration. See [content library](engineering/content-library.md). Content acquisition execution, LLM inference, translation pipelines and a remote translation job queue stay outside media-core. `ContentProvider` and `DeliveryTarget` remain documented extension concepts; a source or translation-project reference can still be an ExternalReference.

Cover discovery uses the four verified [artwork providers](engineering/artwork-providers.md), provenance and a bounded local cache included in backups. ADR-0029 adds Shikimori title aliases and adaptation links on book creation or an explicit refresh. No microservices, event sourcing, CQRS, graph database, Redis, PostgreSQL, broker, Kubernetes or mandatory Docker. No shared SQLite file with Release Watcher or Translator Agent. No deletion of history as an incidental effect of pausing, dropping or removing an external watch. Destructive purge and automatic merge are outside the MVP.

## Scope changes from the previous plan

Web UI and an optional resident HTTP mode are now in scope; MCP is a release requirement rather than a later optional stage. ADR-0009 explicitly supersedes the contrary parts of ADR-0002/0003. The practical milestones are [roadmap](roadmap.md); the complete MVP includes M1–M5, not just the first CLI or web slice.
