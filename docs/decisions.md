# Decisions

Architecture and dependency decisions for Media Core. Add a new entry for every material decision.

## ADR-0001 — Separate repository, database and event contract from Release Watcher

- Date: 2026-11-04
- Status: Accepted
- Context: Release Watcher detects publications and owns watch state. Media Core owns personal history, progress and opinions. Sharing a database would couple deployments, schemas and failure modes.
- Decision: Media Core and Release Watcher are separate Go binaries with separate SQLite files. Integration is through the versioned JSON event contract. Media Core never opens Release Watcher's database.
- Consequences: Either project works alone. Import can lag or be replayed. Cross-project changes require contract versioning, not a shared migration.

## ADR-0002 — Go + pure-Go SQLite, one binary, on demand

- Date: 2026-11-04
- Status: Accepted
- Decision: Use Go and a pure-Go SQLite driver with `CGO_ENABLED=0`, one CLI binary, WAL and short transactions. State lives outside the source tree. No daemon, server, Docker, PostgreSQL, Redis or broker is required.
- Consequences: Linux x86-64/ARM64 builds are simple and idle resource use is zero. A future feature that needs a resident process requires a new explicit decision.

## ADR-0003 — CLI first, MCP later over the same use cases

- Date: 2026-11-04
- Status: Accepted
- Decision: The CLI with stable JSON is the first and primary interface. MCP stdio is added only after the CLI is proven, and it calls the same application use cases. It does not duplicate business logic.
- Consequences: Any agent can drive Media Core locally without a server. MCP is optional and cannot become a second source of rules.

## ADR-0004 — Editions are explicit; no automatic title merge

- Date: 2026-11-04
- Status: Accepted
- Decision: WN, LN, book, manga, film, series, anime and translations are separate Editions under a MediaWork. An Edition always has one owning MediaWork; grouping several editions is the purpose of that Work, not automatic title matching. Relations (`same_story`, `translation_of`, `adaptation_of`, etc.) are explicit and provenance-bearing. Titles, covers or fuzzy similarity never merge editions automatically.
- Consequences: Counts and progress are edition-scoped. Users/agents can link editions deliberately. Release Watcher publication lines map cleanly to editions.

## ADR-0005 — Immutable event import deduplicated by event_id

- Date: 2026-11-04
- Status: Accepted
- Decision: Release Watcher events are stored as immutable imported records with the original payload and schema version. Import is idempotent by `event_id`. Re-import is a no-op. Corrections are new events or explicit user annotations.
- Consequences: At-least-once delivery is safe. Historical projections can be rebuilt without asking Release Watcher to resend. Unsupported major schema versions fail closed.

## ADR-0006 — Content delivery is a future module, not an MVP dependency

- Date: 2026-11-04
- Status: Accepted concept
- Decision: Document `ContentReference`, `ContentAsset`, `ContentProvider` and `DeliveryTarget` so the schema can accommodate them later. Do not implement downloading, streaming, DRM handling, provider crawling or delivery in the MVP.
- Consequences: Library truth stays small and local. Future delivery requires separate tasks, explicit provider contracts and rights/provenance handling.

## ADR-0007 — Translations are linked assets with external harness provenance

- Date: 2026-11-04
- Status: Accepted concept
- Decision: An original and its translation are linked as separate assets/editions with language and translator/harness provenance. Media Core does not embed an LLM or execute translation in the MVP. Missing translations fall back to the original; none are invented.
- Consequences: Translation is optional and auditable. The translation harness remains an external integration.

## ADR-0008 — Local-first without mandatory cloud or LLM

- Date: 2026-11-04
- Status: Accepted
- Decision: All core library operations, backup and restore work offline. External metadata, covers, translation and delivery are optional explicit integrations that may fail without blocking local data. No telemetry or mandatory hosted account.
- Consequences: The product remains usable on a home device and independent of any model/provider.


## ADR-0009 — First-class Web UI and MCP; optional resident HTTP mode

- Date: 2026-11-10
- Status: Accepted for the revised target, implementing the operator's product instruction; not implementation approval/evidence.
- Supersedes: ADR-0002 only where it prohibits server mode or universally promises zero idle RAM; ADR-0003 only where it makes CLI primary and MCP a deferrable optional stage. Original entries above remain historical records.
- Decision: One Go binary has CLI, MCP stdio and `serve` modes over shared app services. React + TypeScript + Vite produces embedded static assets. Both Web UI and Hermes/MCP are MVP requirements; CLI/MCP need no HTTP. Node remains build tooling only.
- Rationale: Daily manual use and agent interaction are both core product needs. A modest resident process is justified when the UI is enabled; disabled modes require no daemon.
- Consequences: HTTP lifecycle/session/security and frontend build tasks are required. Loopback default; no automatic network exposure. No extra backend service, production Node server or Docker dependency.

## ADR-0010 — Orthogonal state and recoverable personal observations

- Date: 2026-11-10
- Status: Accepted target clarification of ADR-0004.
- Decision: Consumption, intention and sourced publication state are independent. Editions hold progress/rating/state histories; work or edition notes use revisions. Genuine changes append observations, corrections preserve superseded/retracted records. Translation is a relationship, not a medium. Multiple provenance-bearing title rows replace three hardcoded language fields.
- Consequences: Unknown is explicit, paused/on-hold aliases disappear, progress never silently completes a work. Ordinary relational history, not event sourcing. Shared validation and idempotency prevent interface drift.

## ADR-0011 — Explicit graph and deterministic identity resolution

- Date: 2026-11-10
- Status: Accepted target clarification of ADR-0004/0005.
- Decision: Work and edition relationships have constrained endpoint types, direction, provenance and proposed/confirmed/revoked states. Titles only suggest candidates. External exact identities and request keys support safe retries; contradictory identities fail. Source-edge cycles are rejected transactionally. Imported payloads stay immutable; corrected bindings are separate audited records.
- Consequences: Users can preserve completed anime and unread manga under one story or link separate groupings. No inferred WN-first origin, silent fuzzy merge, history purge or graph database. Origin assertions and sources retain uncertainty.

## ADR-0012 — Single-owner sessions and SSH for initial remote Hermes

- Date: 2026-11-10
- Status: Accepted target deployment choice; no host deployment authorized.
- Decision: Loopback HTTP still requires owner login, Origin/Host/CSRF protections and short-lived opaque sessions. Non-loopback requires explicit allow-remote, configured HTTPS origin and Go TLS keys. Initial NAS Hermes access uses stdio via verified SSH, not unauthenticated remote MCP. Native Streamable HTTP MCP is deferred pending a concrete client requirement and its own auth design.
- Consequences: No multi-user RBAC. Secrets live outside the frontend/repository. SSH tunnel is the simplest UI option; local-only use needs neither TLS nor SSH. Tests must cover missing credentials and unsafe defaults.

## ADR-0013 — Shared SQLite lifecycle and consistent maintenance

- Date: 2026-11-10
- Status: Accepted target refinement of ADR-0002.
- Decision: Local-disk WAL, per-connection foreign keys/busy timeout, short immediate write transactions; shared lifetime maintenance lock for open handles and exclusive init/migrate/restore. Explicit migrations rather than hot schema changes. Snapshot backup includes manifest/hash; restore validates before replacement and requires stopped processes.
- Consequences: A persistent serve/MCP process blocks restore until stopped. No copying an uncheckpointed live DB alone, no NFS database, no cross-host SQLite mount. Pure-Go driver must prove snapshot/concurrency behavior in focused tests. Dependencies are selected/pinned in implementation tasks with additional decision entries; none are added by planning.

## ADR-0014 — Pin modernc.org/sqlite v1.62.0 as the pure-Go driver

- Date: 2026-11-10
- Status: Accepted
- Context: ADR-0013 defers driver selection to implementation. Task 0008 needs a supported pure-Go SQLite driver (ADR-0002, `CGO_ENABLED=0`). modernc.org/sqlite v1.62.0 is the newest release at selection time; it requires Go >= 1.26 (the installed toolchain, Go 1.27.1, is newer; go.mod raises the go directive accordingly). It is a direct dependency together with golang.org/x/sys (used directly for `flock`-based maintenance locking); the remaining indirect closure in go.mod is modernc.org/libc, modernc.org/memory, modernc.org/mathutil, dustin/go-humanize, google/uuid, mattn/go-isatty, ncruces/go-strftime and remyoudompheng/bigfft.
- Decision: Pin modernc.org/sqlite v1.62.0. WAL, foreign keys, synchronous FULL and the 5000 ms busy timeout are applied per connection through driver pragma parameters and verified on the live connection after open.
- Consequences: No C toolchain for builds; Linux x86-64/ARM64 remain simple. Snapshot (`VACUUM INTO`) and multi-process behavior are proven by the focused tests of tasks 0008/0022/0044, not assumed. Upgrades to a new major/minor driver line require a new decision entry.

## ADR-0015 — Pin golang.org/x/text v0.44.0 for title search keys

- Date: 2026-11-11
- Status: Accepted
- Context: Task 0010 stores title search keys computed by Go: Unicode NFKC, full Unicode case fold, trim and collapse of Unicode whitespace (docs/domain-model.md). SQLite's built-in ASCII lower()/NOCASE is insufficient for JP/RU/romaji text; the standard library has no full case folding. golang.org/x/text v0.44.0 is the newest release at selection time and provides unicode/norm (NFKC) and cases.Fold (full case folding per Unicode CaseFolding.txt). It is pure Go, requires no CGO, and adds no new indirect dependencies to go.mod.
- Decision: Pin golang.org/x/text v0.44.0 as a direct dependency. Search keys are computed once in Go, stored with the title row, and matched with escaped SQL LIKE (percent/underscore literal); no FTS or vector search at personal-library scale.
- Consequences: Diacritics, kana, kanji, punctuation and ё are preserved in keys (no transliteration, no ё→е equivalence); romaji and localized titles are separate rows. Upgrading to a new x/text major line requires a new decision entry and a re-run of the normalization tests.

## ADR-0016 — Pin the React 19 / Vite 8 / TypeScript 5.9 frontend toolchain

- Date: 2026-11-13
- Status: Accepted
- Context: Task 0030 bootstraps `web/` (ADR-0009: React + TypeScript + Vite, Node as build tooling only, no production Node server). The pinned closure: react 19.3.1, react-dom 19.3.1, react-router-dom 7.18.5; typescript 5.9.3, vite 8.3.8, vitest 5.1.0, @vitejs/plugin-react 6.3.0, @testing-library/react 16.3.3, @testing-library/dom 10.4.2, @types/react 19.3.0, @types/react-dom 19.3.0, jsdom 31.0.1. All versions are the newest releases at selection time on Node 24.
- Decision: Pin exact versions in web/package.json (no ranges) with pnpm-lock.yaml as the full closure. TypeScript is pinned to the 5.9 line rather than the 7.x native compiler line because the task verification runs the classic `tsc --noEmit` CLI and the vitest/Vite plugin ecosystem targets the 5.x line; moving to the 7.x line requires a new decision entry. The dev server proxies `/api` to the loopback Go server; the production build is static and embedded by the Go binary in task 0047.
- Consequences: No global state framework, design system or e2e browser dependency in the MVP; tests are component-level (vitest + jsdom + Testing Library) and run via `pnpm --dir web test`. Upgrading any pinned major line requires a new decision entry and a re-run of the web build and tests.

## ADR-0017 — Pin github.com/modelcontextprotocol/go-sdk v1.7.0 for the MCP stdio adapter

- Date: 2026-11-14
- Status: Accepted
- Context: ADR-0003 and ADR-0009 make MCP a first-class transport over the same in-process application services, and docs/hermes.md defers protocol initialization, capabilities and framing to a maintained Go MCP SDK selected and pinned with an ADR dependency note in task 0037. github.com/modelcontextprotocol/go-sdk v1.7.0 is the official MCP Go SDK and the newest stable release at selection time (the v1.8.x line is pre-release only). It requires go >= 1.25; the module directive stays at 1.26.0 on the Go 1.27.1 toolchain. The direct dependency pulls one indirect closure: google/jsonschema-go (schema inference and validation for typed tool handlers), segmentio/encoding and segmentio/asm (JSON wire encoding), yosida95/uritemplate/v3 (resource templates), and golang.org/x/oauth2 plus golang.org/x/time (SDK auth/rate machinery the stdio adapter does not use).
- Decision: Pin github.com/modelcontextprotocol/go-sdk v1.7.0. The MCP transport is stdio only (newline-delimited JSON-RPC 2.0) through the SDK's IOTransport: the protocol output stream carries frames only, every SDK diagnostic goes to an slog logger bound to stderr, and no native remote listener is created. The bootstrap server registers no tools at all — no generic SQL, shell or file tool exists at any point — and domain tools arrive in tasks 0038-0041 as typed handlers that call the shared service (internal/app) and render outcomes through the adapter's Result/Failure translation, which keeps the transport-visible wire error object (code, message, details, retryable) shared by every adapter.
- Consequences: The SDK owns protocol framing and lifecycle, so its failure semantics are the contract: a syntactically broken stream line is a fatal transport error (the session ends and the process exits with a distinguishable non-zero code), a well-formed request for an unknown method is answered with a JSON-RPC method-not-found while the session continues, and a clean client EOF ends the session with exit zero. Protocol traffic never mutates the database because the transport owns no domain rules. Upgrading to a new SDK major/minor line requires a new decision entry and a re-run of the subprocess lifecycle tests.

## ADR-0018 — Pin @playwright/test v1.65.1 for the web E2E suite

- Date: 2026-11-15
- Status: Accepted
- Context: Task 0045 verifies the anime-source and duplicate workflows through the web UI in addition to the Go acceptance and MCP/HTTP parity tests. ADR-0009 keeps Node as build tooling only (no production Node server), and ADR-0012's security boundary accepts only the listener's own Host spelling and, on unsafe methods, only the loopback http origin (an explicit public origin must be https). The Vite dev proxy forwards the browser's `Host: 127.0.0.1:4173` to the API on 8787, which the boundary rejects, so the suite cannot drive the UI through the dev-server proxy. @playwright/test 1.65.1 is the newest release at selection time; its chromium headless shell is downloaded to the user cache by `playwright install chromium` without system packages (the sandbox has no sudo), and the launch smoke test passes.
- Decision: Pin @playwright/test 1.65.1 as a web devDependency (web/pnpm-lock.yaml carries the closure). The suite lives in web/e2e/library.spec.ts with a minimal web/playwright.config.ts: one worker, no retries, baseURL http://127.0.0.1:8787. The spec's beforeAll builds the Go binary and the web bundle, starts `media-core serve` on a private loopback port, and serves the built UI and the API from one browser-facing origin through an in-process proxy that rewrites the Host header (always) and Origin header (unsafe methods) to the listener's own spelling; it then seeds the Scenario A library through that same origin. The suite uses the seeded state across its three tests (Scenario A walkthrough, Scenario C quick-add walkthrough, wrong-secret rejection), and afterAll tears down the proxy, the API process and the temp state dir.
- Consequences: The E2E suite is a dev-only dependency; it never runs in the Go module build and adds nothing to the embedded production UI path of task 0047. The single-origin proxy mirrors the future embedded-UI topology (one host serves UI and API), so when task 0047 lands the proxy can be deleted and the baseURL pointed at the Go binary. Upgrading the Playwright major line requires a new decision entry, a fresh `playwright install chromium`, and a re-run of the suite.

## ADR-0019 — Hosted CI and a non-publishing release gate

- Date: 2026-11-16
- Status: Accepted
- Context: The post-implementation audit confirmed that no hosted CI, release gate, service units or scheduled backup existed. AGENTS.md discourages mandated hosted CI for discovery/MVP without a concrete reason; the operator explicitly requested CI and a separate release gate for this audit, which is that reason. The repository already requires Go, pnpm/Node build tooling and Python for static checks; no new application dependency is introduced.
- Decision: Add `.github/workflows/ci.yml` on push/PR with `contents: read` only, and `.github/workflows/release-gate.yml` on tags/manual dispatch with the same permission. Both pin third-party actions to major versions (`actions/checkout@v4`, `actions/setup-go@v5`, `pnpm/action-setup@v4`, `actions/setup-node@v4`, `actions/upload-artifact@v4`). CI runs build, vet, tests, race tests, shell syntax, structural checks, TypeScript, Vitest, Playwright and a local release build plus backup/restore smoke. The release gate re-runs verification, builds local artifacts with the pinned version and uploads them as workflow artifacts only: it never creates a tag, pushes, opens a GitHub Release, logs into a registry or uses secrets.
- Consequences: Hosted CI is now an explicit quality contract, not an implied deployment step. NAS deployment remains an operator action using the example units in `deploy/`, which carry no secrets and restrict writable paths. Release artifacts remain local until an operator deliberately publishes them outside this workflow.

## ADR-0020 — Explicit Trusted LAN mode on a private interface

- Date: 2026-11-23
- Status: Accepted target for task 0077; implementation/deployment evidence belongs to that task and to docs/progress.md.
- Context: A single-owner Web UI on a NAS should be reachable from other home devices without a reverse proxy, container, public HTTPS or per-application IPs. ADR-0012 intentionally kept the default loopback and made non-loopback require the allow-remote + https public-origin + TLS trio. Plain HTTP on a LAN is a distinct, narrower transport that must not weaken that default or that trio.
- Decision: Add an explicit `media-core serve --trusted-lan` mode. It binds one concrete RFC1918 IPv4 address or IPv6 ULA (`fc00::/7`) on an explicit port; wildcards, loopback, link-local, multicast, public, hostname and mapped addresses are rejected before binding. `--lan-host` accepts one lowercase DNS name without scheme, port or path and is recommended in `home.arpa`, never `.local`. The only accepted `Host` values are the listener IP and that name on the same port; the only accepted unsafe `Origin` values are their `http://` forms. Owner login, in-memory sessions, `HttpOnly`/`SameSite=Strict` cookies (deliberately not `Secure` on HTTP), exact CSRF, rate limiting, CSP, body limits and safe errors remain mandatory. Trusted LAN cannot be combined with `--allow-remote`, `--public-origin` or TLS files. DNS resolution, DHCP reservation and firewall policy stay operator responsibilities outside the binary. The web client mints UUID v4 request ids from `crypto.getRandomValues` because `crypto.randomUUID` is a secure-context API unavailable on HTTP LAN origins. The systemd example is an optional drop-in, leaving the loopback default unit unchanged.
- Consequences: `http://media.home.arpa:8787` works with the same Go binary and embedded UI on any permitted LAN device, with no external web server. HTTP exposes the owner secret, cookie and traffic to anyone on the LAN; it is not secure context and does not prove isolation from the internet, so firewall restriction and trusted-network-only operation are mandatory. Public HTTPS mode, other transports and the data schema are unchanged. No NAS deployment is claimed until a real smoke is performed there.

## ADR-0021 — Explicit dark-first UI and bounded cover discovery

- Date: 2026-11-24
- Status: Accepted target for task 0079; implementation evidence belongs to that task and to docs/progress.md.
- Context: The MVP UI is functional but flat, with a light-default stylesheet and a text-first library. A personal media library benefits from cover-first visual hierarchy, but the product runs on a resource-limited NAS with no Node runtime, no reverse proxy and strict security boundaries. Earlier ADR-0006/0008 require external metadata to be optional, explicit, provenance-bearing and never blocking local data; ADR-0004 forbids automatic merging on fuzzy title similarity. Provider research found usable public APIs for Kitsu, Shikimori, MangaDex and Open Library, each with different limits and attribution duties, and rules that exclude AniList and unofficial Jikan/HTML scraping.
- Decision: Make a dark graphite theme the default without consulting the OS, add a small shared component layer with visible focus states, and keep Library filters, debounce, cursors and retry intact while adding a grid/list view and URL-persisted state. Add four bounded provider adapters behind one allowlisted HTTPS client. Cover search is user-triggered; candidate images are downloaded server-side into short-lived opaque previews, and only a user's explicit selection copies bytes into a state-directory cache and writes a provenance row. Kind must match, no first match is auto-bound, ambiguous results are presented for choice, and a failed provider never blocks record creation. `--no-artwork` or `MEDIA_CORE_ARTWORK=false` disables discovery routes and omits saved artwork URLs (ADR-0022 also supersedes the backup exclusion below). Cached bytes are regenerable; SQLite rows are backed up. No new runtime dependency, image-processing library or background worker is introduced.
- Consequences: A saved library renders with zero outbound requests, staying compatible with loopback, Trusted LAN and remote HTTPS modes and the existing CSP. The cache cannot grow past 64 MiB through current writes and is pruned only for unreferenced files; selected bytes travel in archive v2 (ADR-0022). Provider terms remain an operator-visible document, and adding TMDB or another source requires a new ADR with its key/attribution obligations. The UI changes are presentational plus one provenance table; personal history, idempotency, state transitions and backup semantics are unchanged. The cache accounting, backup inclusion, `--no-artwork` behavior and candidate limits below are superseded by ADR-0022.

## ADR-0022 — Artwork reliability remediation: hard cache cap, keyset discovery, v2 backups and bounded requests

- Date: 2026-11-24
- Status: Accepted target for task 0080; implementation evidence belongs to that task and to docs/progress.md.
- Context: A post-0079 audit found that the cache cap excluded protected selections, so saved covers could grow without limit; Find missing covers used OFFSET over a set that shrinks when a cover is selected, skipping works; backup archives kept artwork metadata but not the selected image bytes, so restored libraries showed no covers and the missing-cover action ignored them; title matching compared a candidate's main title against its own alternative titles; Cancel did not abort the in-flight request and a slow provider batch could exceed the 30 second WriteTimeout; Shikimori manga was implemented but not registered; domain kinds such as manhwa and web_novel returned 400; a missing cache file rendered a broken image; `--no-artwork` still emitted image URLs; unselectable candidates were returned; and docs claimed a hard cap and a clean candidate list that the code did not provide.
- Decision: Enforce the cache cap over protected and unreferenced files together; evict only unreferenced files and reject a new selection with a stable `cache_full` error instead of deleting a user choice. Serialize cache operations. Replace OFFSET with an opaque keyset cursor over `(created_at, id)`. Publish archive format v2 that includes only the cache files referenced by active `work_artwork` rows, with per-file size and SHA-256 in the manifest, while restore still accepts v1. Score user titles against candidate main and alternative titles pairwise. Add an AbortController on the client, a per-request deadline below WriteTimeout, bounded provider/preview concurrency, and partial timeout results for find-missing. Register Shikimori manga, canonicalize domain kinds, reject embedded/special IP ranges, render a placeholder on image load failure, omit artwork views when `--no-artwork` is set, return only previewable candidates, and require score >= 0.9 for the confident label. Remove the dead WorkCard progress field and correct the documentation.
- Consequences: The cache is a real hard limit; a full cache asks the operator to remove a selection rather than silently losing one. Backup archives grow by the selected-cover cache and restore covers offline; current cache writes are capped at 64 MiB, while a legacy over-cap cache is archived as-is rather than dropping a selection. v1 archives remain readable. Discovery pages never skip works after a selection. A slow provider cannot hold a request past the budget, and Cancel stops the server work when the browser disconnects. No new dependency, background worker, image processor or NAS resource class is added. The archive format marker changes to `media-core-snapshot-v2`; older binaries refuse newer archives and v2-aware binaries read both.

## ADR-0023 — Unified Media Library: content inventory, library root and Library API

- Date: 2026-12-01
- Status: Accepted (operator-approved scope expansion); implementation tracked by tasks 0083–0085 and not deployed.
- Context: Four separate applications exist: media-core (catalog), release-watcher (monitoring), translator-agent (translation runtime) and narou-text-downloader (acquisition). The operator approved a unified media library in which media-core also owns canonical content inventory, a configurable library root, a Library API and download orchestration, while translation execution, LLM inference and arbitrary command execution stay out of media-core. The full approved proposal is retained in `docs/proposals/unified-media-library/`; the canonical refined contract is [content library](engineering/content-library.md).
- Decision: Expand media-core's scope, by explicit operator decision, to include original/translation content inventory. Keep separate repositories and separate SQLite databases. Add a configurable `MEDIA_CORE_LIBRARY_ROOT` with an immutable, content-addressed source-revision store (`blobs/` + `revisions/<inventory_sha256>`) that de-duplicates unchanged chapters, stable `(source, number)` chapter identity with canonical `NNNN.txt` filenames, multi-version translations, staged validated atomic publication, DB/filesystem reconciliation that fails closed, and an authenticated scoped-bearer Library API. The DB remains on local disk only; only immutable content may live on a network-mounted root. release-watcher continues to own versioned publication events, the downloader owns acquisition into media-core staging, and translator-agent owns translation execution and publishes approved versions through the API. No LLM inference, translation pipeline, built-in reader, remote translation job queue or arbitrary remote command execution is added to media-core.
- Consequences: media-core gains a new schema area, filesystem contract and machine API (largest single work item), plus coordinated DB/content backups. media-core and release-watcher remain usable with translator-agent and the DEV machine offline. The narou downloader must implement completion protocol v1 and incremental acquisition; translator-agent must replace conflict-only import for an existing N-code with revision-aware reconciliation. NAS deployment remains a separate, manual, unperformed operator step; the DEV integration sandbox is the phase-1 environment.

## ADR-0024 — Bounded non-resident acquisition tick and opt-in systemd timer

- Date: 2026-12-02
- Status: Accepted (operator-approved); implementation tracked by task 0092, not deployed.
- Context: M3 added a typed acquisition engine, lease recovery, event reconciliation and bounded result upload, but queued jobs only drained when an operator explicitly ran `media-core acquire run`, and event ingestion only happened through an explicit `acquire sync --from <file|->`. The operator requested unattended acquisition scheduling without changing the architecture rule that `serve` has no background scheduler. NAS access, SSH and deployment remain prohibited.
- Decision: Add one bounded, non-resident `media-core acquire tick` command that executes exactly one cycle per invocation: recover stale runs, synchronize operator-configured Release Watcher events with a persistent opaque cursor, reconcile inventory, and run eligible queued jobs through the existing engine with a bounded limit. Scheduling lives entirely outside the binary in opt-in systemd service/timer units (oneshot, `Persistent=true`, interval via drop-in, resource limits, overlap prevention). No resident daemon, no ticker or background goroutine in `serve`, no arbitrary command or path from a request, and no weakening of event/job idempotency, the per-source run lock or the local-disk database rule.
- Consequences: Missed timer runs catch up once; an interrupted tick is recovered by the next invocation. Operators control the cadence and enablement; disabled configuration is a no-op. Deployment and NAS execution remain manual, unperformed operator actions. The cursor and all config live in the state directory; no new runtime dependency is introduced.

## ADR-0025 — Browser-session library adapters and mutations with bearer-only machine API

- Date: 2026-12-02
- Status: Accepted (operator-approved scope expansion); implementation tracked by tasks 0095 and 0096, not deployed.
- Context: ADR-0023 added an authenticated Library API whose bearer keys are deliberately unsuitable for browsers. M5 needs owner-visible content sources, revisions, translation progress and download-job status, plus explicit user actions for manual import, source binding, download/update requests, policy and translation-version management.
- Decision: Add narrowly scoped browser-session routes under a separate namespace, protected by the existing live session, exact Origin and per-session CSRF boundary, that delegate to the same application services used by the machine API. Browser mutations reuse those services' idempotency and conflict semantics; the transport owns no domain rule. Machine Library API routes remain exclusively bearer-key and TLS/loopback scoped, and no bearer credential is accepted from, stored in, or exposed to a browser. No built-in reader, remote translation execution, arbitrary command execution or arbitrary path input is added.
- Consequences: The dark-first UI and cover grid are preserved, and the content library degrades cleanly when no library root is configured. The browser mutation surface grows, so the risk register records it and the HTTP tests must cover missing/stale session, CSRF and Origin mismatches and strict decoding. Separate credentials for humans and machines remain authoritative.

## ADR-0026 — Pure-Go PDF text extraction dependency for single-file manual import

- Date: 2026-12-14
- Status: Accepted (task 0099 contract pre-authorized one pure-Go dependency with this record).
- Context: M5 extends the manual ImportInbox to single-file works (.epub, .pdf, .txt). EPUB parses on the stdlib (archive/zip + encoding/xml). No stdlib path extracts text from real-world PDFs: content streams are flate-compressed and font-encoded, and a hand-rolled extractor would be unreliable exactly where imports must be trustworthy.
- Decision: Add `github.com/ledongthuc/pdf` (pseudo-version v0.0.0-20261209143936-5d80f2d4399e, BSD-3-Clause-style license derived from the Go authors, pure Go, single dependency on golang.org/x/text which the module already requires) as the PDF text extractor for single-file imports. Extraction is best-effort: an unextractable or encrypted PDF quarantines with a reason like any other invalid import; extracted text is never published without operator confirmation through the preview flow.
- Consequences: One new direct dependency in go.mod/go.sum, recorded here per the no-dependencies-without-decisions rule. The dependency executes no commands and touches no network at runtime. If it proves unreliable in practice, the fallback is quarantining PDFs with an explicit reason, which the import flow already supports.

## ADR-0027 — APK for Supervised tasks · 0107

Pin the root development CLI to `773b69aee32ba1882299dcc8db797da3dbfa6eaa`.
Orchestrator checks the source, tarball integrity and installed CLI before
it selects a task. A version banner of `0.6.6` alone cannot identify that
build. Keep application dependencies and deployment unchanged.

To roll back, restore `github:HaidaDaniel/AgenticProjectKit#v0.6.6` and its lockfile together.
Run a frozen install before using the restored CLI. Keep local task
evidence and recheck eligibility before delegating work.

## ADR-0028 — Reader, chapter identity and local request ledger

Accepted in three independent parts on 2026-12-26, task 0112. These
decisions amend ADR-0023 and ADR-0025 only within the boundaries below.
Closing the card alone grants no capability. If one decision is withdrawn,
hold the affected tasks, preserve stored data and keep the other two
decisions independent. This record changes no running installation.

### Reader decision

[Owner response R](#owner-response-r) permits a session-authenticated
text reader and persistence of reading position across devices. Expose
bounded chapter and TOC reads from verified original revisions and selected
published translations. Retain the edition, content revision, chapter key
and position. A stale save must not silently replace a newer device's
position. Keep existing manual progress and notes. Never advance progress
on import, discovery or prefetch. Hold unresolved or corrupt content.
This supersedes the built-in reader exclusion for books only.

The current [browser adapters](../internal/httpapi/browser_library.go)
register summaries and mutations. The [library service](../internal/app/library_api.go)
has ReadLibrarySourceChapter and ReadLibraryTranslationChapter. Reuse
those boundaries with edition and publication checks. Preserve session
reads and exact Origin plus CSRF for mutations. Never send machine keys
or filesystem paths to browsers. A draft stays outside normal reading.
Implementations begin with 0160 and 0161. Durable continuation also
depends on chapter identity.

### Chapter identity decision

[Owner response K](#owner-response-k) permits a stable source-scoped
chapter key and explicit revision order alongside existing positive
integer aliases. The [chapter model](../internal/library/types.go)
and [immutable rows](../internal/store/migrations/0015_library.sql)
preserve existing source, number, filename and digest. Add mappings
without rewriting any historical inventory, hash, publication or v1
response. Alias collisions, renumbering without identity evidence and
unsupported labels require review. Never synthesize a key by filling a
numeric gap. Use a separate migration in 0120. Old readers continue to
use supported numbered chapters and cannot write ambiguous mappings.

### Request ledger decision

[Owner response L](#owner-response-l) permits a bounded local request
ledger and test handlers only. Record intent, exact revision and chapter
membership, input digests, profile reference, status and receipts with
bounded attempts. Explicitly separate replay from a new attempt, reject
changed inputs and stale generations, retain manual edits and require
separate publication. Use disposable local fixtures to exercise any
handler or lease. No production dispatch, live worker enrollment,
automatic inference, remote translation queue, harness modifications,
provider connections or Translator Agent changes are authorized.

The [existing translation lifecycle](../internal/library/translations.go)
records versions and finalization. A draft is not evidence of a request,
execution or approval. Task 0140 may persist the disabled ledger after
0136. Further worker routes or automation require a separate disposition
for any behavior beyond a local test handler. Existing bearer scopes and
the manual import path stay unchanged. A missing or expired profile must
never fall back to a live endpoint.

### Operator evidence

Direct responses in the Media Core campaign conversation on 2026-12-26
to the three questions for 0112, recorded verbatim. Each answer applies
only to the corresponding question.

#### Owner response R

Вопрос — «Разрешаешь встроенную читалку Media Core с сохранением позиции?»

> Да, разрешаю читалку и позицию

#### Owner response K

Вопрос — «Разрешаешь добавить стабильные ключи глав и порядок чтения, сохранив действующие числовые идентификаторы и совместимость API?»

> Да, расширить с сохранением совместимости

#### Owner response L

Вопрос — «Разрешаешь локальный журнал запросов на перевод в Media Core с ограниченными попытками и выключенным запуском переводов? Реальные переводы и изменения Translator Agent сюда не входят.»

> Да, только журнал и тестовые обработчики

### Verification of scope

Reviewed the three code boundaries above against the responses. A request
to run a real translation, expose a draft as a published book or renumber
a stored inventory remains outside the accepted changes. The decision
itself requires neither a migration nor a service restart.

For 0112 candidate `fa8ae382016e3fa3a831ff18f502765919a99211`, APK
0.6.6 reported both automated checks passing on Linux amd64.
`test -s docs/decisions.md && git diff --check HEAD~1 HEAD` passed
with Git 2.43.0 and `python3 scripts/check-planning.py` passed with
Python 3.12.3. These check the record and planning consistency. The
three operator replies above supply the separate manual evidence.
No application behaviour or deployment was tested by these checks.

## ADR-0029 — Book titles, posters and adaptations

On 2026-12-29 the operator requested automatic title and cover lookup for
new books and approved applying it to existing books after a backup.
This extends the earlier manual-only artwork scope. Web creation offers an
enabled-by-default option to query Shikimori with titles. Existing work
and edition pages make the same operation available on demand. Viewing a
record, ordinary edits, scans and reading never request remote metadata.

The session endpoint runs separately after a successful create. Require an
unambiguous exact novel and use its catalog ID as an immutable anchor.
Migration 0025 stores bounded evidence links independently from personal
editions and relations. Add sourced aliases without replacing preferred
or retired titles. Commit changes under a work revision check and only fill
an empty cover slot with a validated cached image. Preserve manual choices,
reading state, monitoring and source bindings. A lookup failure leaves
the saved book available for immediate use and retry.

## ADR-0030 — Read-only subscription visibility and localized cards

On 2026-12-29 the operator requested localized card names, visible tags,
subscriptions and a per-work check log. Add optional derived `labels` to
library cards and `watch_sources` to work detail. Use local catalog and
binding rows in the library. The display name does not change title storage,
search keys, ordering, tag assignments or external identities.

Use the configured MCP client only when the owner opens the subscription
overview or requests history. List up to 200 watches and indicate truncation.
Use get_watch for bounded scan summaries. Reuse the read-only, generation-
pinned inventory reader for the latest active numbered chapter. An incomplete,
inconsistent or unavailable inventory leaves that field absent. Keep the
observation time distinct from the last scan time. Preserve the separation
of producer checks, release events and personal reading state.

## ADR-0031 — Isolated Foliate.js paginator qualification

On 2026-12-30 select the [upstream commit 78914aef4466eb960965702401634c2cb348e9b1](https://github.com/johnfactotum/foliate-js/tree/78914aef4466eb960965702401634c2cb348e9b1)
for a browser experiment only. Pin the codeload tarball as a web development
dependency with an integrity hash in the lockfile. The upstream package
version is 0.0.0. The commit and archive integrity identify the code.
The [MIT license](https://github.com/johnfactotum/foliate-js/blob/78914aef4466eb960965702401634c2cb348e9b1/LICENSE)
credits John Factotum, 2022. Keep the upstream copyright and license with
distributed copies. No runtime dependency or build hook is required.
Use only `paginator.js`, which imports no other modules. Leave the format
parsers, ZIP, PDF, demo UI and high-level view outside the trial bundle.

Run only against synthetic, previously verified text with the production
CSP. Require a successful trial before any default change. Keep the plain
renderer as the sole production entry. Roll back the trial by removing
its adapter, types and fixtures, and reverting its package and lock entries.
No stored data or configuration changes are required.

## ADR-0032 — Transactional library history

Accepted for 0198. Use the existing SQLite database. Store and library
already open write transactions with database/sql. The store exposes
AppendChange on *sql.Tx so the library can call it without introducing a
second writer. Record the change after the domain write and any replay
reservation, before commit. Return any append error so the deferred
rollback covers all three. There is no delivery process to operate or
second store to restore.

Migration 0026 assigns sequence numbers inside serialized writes. A rolled
back number has no meaning. Time is descriptive, with observed time on
the referenced observation. Server request IDs and parts identify members
of a group. The original client key and hash remain in mutation_journal.
A retry resolves there before a new event is written. An unknown caller
gets an isolated group and explicit unknown attribution.

Keep only typed operation identifiers, revisions and row references.
Disallow replacement or mutation of recorded events. A later correction
adds a new event, with a unique link to the reversed event for the same
target. Old state remains readable in its existing tables without invented
actors or prior values. Readable export projects private operational
tables. Exact recovery uses a verified backup of the full database.

## ADR-0033 — Preserve catalog corrections before commit

Accepted for 0201. Titles keep their text and provenance but selection and
retirement flags change in place. Edition attributes and archive timestamps
can also be overwritten. Migration 0027 adds catalog_changes and
catalog_title_changes. Both are append-only and keyed by the sequence
of their change_log event. Only changed title states and retained IDs
are stored, with one bounded row per affected title. Never serialize a
full catalog request, external identity or title text into these tables.
The readable export includes both in deterministic sequence order.

Capture active title states before and after each correction inside the
write transaction. An ignored detail insert also aborts the command. Old
catalog events remain without detail. Reconstruction from current state
would incorrectly attribute later edits to earlier commands.

## ADR-0034 — Keep a single event for a cross-work change

Accepted for 0202. Schema 28 allows imported evidence without a work
target. Release bindings, imports and the replaced part of an edge or
claim have no separate entity revision. SQLite 3.54.1 in the pinned Go
driver supports dropping these NOT NULL constraints transactionally.
An insert trigger restricts the exceptions. Do not use a placeholder work
or attach past imports to the current binding.

Keep secondary endpoints and the lifecycle transition in link_changes.
A query can test membership with EXISTS on change_targets without counting
an event twice when both endpoints are editions of the same work. The
readable export includes the detail table. The view is derived.
A replacement retains both actions in the same group. Raw payloads,
labels and actor claims stay out of the change summary.

## ADR-0035 — Retain cover references and discovery effects

One catalog discovery commits one event with immutable details for the
inserted aliases and links. Schema 29 uses the existing catalog link key
because SQLite may change implicit row IDs. A manual selection references
the retained artwork rows and does not increment a catalog revision.
Cache eviction is independent. Use the image digest as part of new cache
keys so a changed provider image cannot silently rewrite retained bytes.
Existing keys remain readable. No new dependencies.

## ADR-0036 — Correlate acquisition attempts through durable job IDs

The source, job, run, translation version and selection have different lifetimes.
Append a typed content detail and its parent event inside each owning SQLite
transaction (migration 0031). Group the effects of one command. Follow a job
across commands by its indexed ID, retaining the real actor on each transition.
Keep the edition revision unchanged when only library objects change. Avoid
backfill from untrusted provenance or mutable job status.

The database records committed source revisions and selection pointers.
Filesystem staging may survive a rollback. A job receipt alone gives no
assurance that the user can read a chapter. Keep these changes ineligible
for automatic undo because storage, external work and retained evidence
have separate recovery rules.

## ADR-0037 — Retain Watcher commands across lost replies

Migration 0032 stores append-only command details in SQLite. Reserve a
link revision and commit the pending intent before remote I/O. Resolve a
later observation against the original internal source, producer, watch,
publication, remote source and edition. Continue its original group while
keeping the observing actor and request ID. Disconnect supersedes pending
actions locally and disables acquisition atomically. Opposite decisions and
new intervals supersede earlier requests of the corresponding kind.

The unresolved view coordinates separate processes. A pending write gets a
30-second window for the existing bounded HTTP operation. An explicit
uncertain result permits immediate readback. Reconciliation observes state
and cannot prove causation or confer ownership. Missing remote add receipts
require discovery of the actual watch. No automatic retry or remote undo.
For paused links awaiting confirmation, replay rotates through the same
bounded scheduler and only requests watch status. It skips metadata,
inventory and downloads.

## ADR-0038 — Confirm each pinned book export

The owner reviews the exact edition, source revision, published version if any, confirmed chapter order, included keys and omissions. A short-lived preview is bound to this selection and the authenticated caller with a service-local signing key. The final request explicitly affirms export rights and, separately, any declared gaps. Neither reading nor transferring a chapter for translation grants export permission. This is the owner's permission for this export only. The service cannot establish third-party rights for them. Session changes and process restarts invalidate existing previews. A five-minute lifetime bounds retries.

TXT and EPUB use the same verified snapshot and distinct download MIME types. The library verifies the inventory once per planning pass, resolves only published choices for the selected version and checks content hashes for every selected file. Freshness is rechecked before publishing any bytes. A request spans at most 128 positions in confirmed reading order, with an 8 MiB limit on the selected text, generated contents and final artifact. A larger book requires smaller ranges. The response is assembled in memory, leaving no partial file on the server. Export includes public-facing source and chapter labels only. JSON backup, publication state and reading progress remain independent.

## ADR-0039 — Optional page layout within the plain reader

The 0234 qualification ruled out deploying the pinned Foliate.js adapter
with our CSP. Keep that experiment isolated. The ordinary reader continues
to render text nodes and defaults to scrolling. Its optional page layout
uses CSS columns in a local module imported on demand. Both layouts receive
the same verified chapter and logical Unicode position. Only the layout
preference lives on this device. The host still owns progress and navigation.
The module has no library, network or storage API of its own.

A failed module or unavailable column layout falls back to scrolling. Keep
this mode opt-in pending 0241. Withdrawing the import and mode control
requires no data changes. Retain normal scrolling on unsupported browsers.

## ADR-0040 — Separate named MCP clients from machine and owner credentials

Migration 0035 stores stable client IDs, explicit assignments, expiry and a
purpose-specific verifier. A random 256-bit bearer is printed once by the local
operator CLI. Only an HMAC-SHA256 verifier enters SQLite. Its random local key
is a user extended attribute on the private database file. Named client keys
require a state filesystem with user xattrs. Owner access is independent.
Readable export omits verifiers and labels. Both official restore procedures
install a new file without the attribute, including forced replacement in an
existing directory. Reusing a raw filesystem snapshot that includes extended
attributes can restore old grants. Protect such snapshots as credentials.

The server derives timeline attribution from the authenticated record on each
HTTP request. Display labels and declared tool actors have no authority. Stdio
and the existing owner bearer retain shared-owner attribution.

## ADR-0041 — Enforce explicit MCP assignments and work locks

Migration 0036 stores the policy revision, per-work locks and separate redacted
decision and refusal records. A process-shared advisory lock next to SQLite
coordinates all participating Media Core processes. MCP mutations hold the
shared side from revalidation through handler return. Policy decisions, client
rotation and revocation hold the exclusive side. A waiting operation must pass
the latest grant, target and pause checks before it can start. Policy changes
can return a busy conflict. Old binaries cannot serve the new schema.

Resolve stable IDs from typed inputs and persisted targets. Resolve both ends
of a relation and every affected member before a batch. Refuse uncertain scope
under a lock. Protect the owner recovery path outside MCP. Reads remain
available. This controls starts by the MCP service, not independent workers or
already accepted remote effects. No identity or assignment depends on a model.

## ADR-0042 — Keep optional proposals with the local edit journal

Migration 0037 stores a separate bounded personal-edit diff. The same
SQLite transaction that authors the approval also writes the ordinary
batch journal and decision. Validation uses the batch planner in a
savepoint. A rejected or obsolete proposal produces no library event.
Expiry is computed when reading and finalized on a decision attempt.
A new decision needs the version of the exact immutable diff. Version
identifies reviewed content and grants no authority. Profile checks run
under the policy fence. A changed or revoked proposer grant invalidates
a pending approval. No new dependencies or background scheduler.

## ADR-0043 — Pin the standalone APK CLI and pnpm together

Task 0252 updates the root development dependency to APK 0.6.14 at
`aa78143ffb026042a0827e400c3bb5d463497039`. The [tooling guide](engineering/apk-tooling.md#pinned-version)
records the upstream tag, package checks and rollback procedure.

APK requires pnpm `^12.29.0`. Set `packageManager` to `pnpm@12.31.0`
and let both GitHub workflows read it from the root manifest. This
replaces their separate 10.30.3 settings and preserves all gate steps.

This supersedes the local development pin in ADR-0027. Its supervised
profile still requires the exact 0392 build. A local upgrade grants no
Orchestrator admission and cannot migrate an existing operation.
