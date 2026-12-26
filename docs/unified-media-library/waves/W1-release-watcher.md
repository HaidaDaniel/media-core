# W1 · release-watcher

Сначала 0111 без записи. Параллельно реализация на временных данных. До cutover 0116, 0117 и отдельная RW 0041. TA standby — необязательная отдельная ветвь. 0133 доказывает 5→8 и replay, 0135 — разрешённый источник, Safe и чтение оригинала на телефоне. Не подменять источник фикстурой в live-отчёте.

[Проверить зависимости](../execution/dependency-graph.md) перед claim.

- [RW 0035](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0035-guard-source-access-before-any-catalog-request.md) · W1 · P0 · Guard source access before any catalog request
- [RW 0036](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0036-persist-source-observation-generation-and-completeness.md) · W1 · P0 · Persist source observation generation and completeness
- [RW 0037](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0037-finish-incomplete-first-observations-without-false-additions.md) · W1 · P0 · Finish incomplete first observations without false additions
- [RW 0038](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0038-expose-bounded-release-inventory-through-existing-mcp.md) · W1 · P0 · Expose bounded release inventory through existing MCP
- [RW 0039](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0039-allow-a-single-watch-scan-through-the-mcp-write-gate.md) · W1 · P0 · Allow a single watch scan through the MCP write gate
- [RW 0040](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0040-pin-mcp-inventory-and-events-against-restart-fixtures.md) · W1 · P0 · Pin MCP inventory and events against restart fixtures
- [MC 0111](../../../.tasks/0111-inventory-the-running-nas-and-safe-volume-read-only.md) · W1 · P0 · Inventory the running NAS and Safe volume read only
- [MC 0112](../../../.tasks/0112-record-scoped-decisions-for-reader-and-translation-requests.md) · W1 · P0 · Record scoped decisions for reader and translation requests
- [MC 0113](../../../.tasks/0113-unify-service-paths-and-refuse-an-absent-library-mount.md) · W1 · P0 · Unify service paths and refuse an absent library mount
- [MC 0114](../../../.tasks/0114-capture-a-coherent-library-root-beside-the-database-archive.md) · W1 · P0 · Capture a coherent library root beside the database archive
- [MC 0115](../../../.tasks/0115-verify-paired-recovery-on-a-completely-empty-destination.md) · W1 · P0 · Verify paired recovery on a completely empty destination
- [MC 0116](../../../.tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md) · W1 · P0 · Prove rollback before updating the existing NAS library
- [MC 0117](../../../.tasks/0117-stage-safe-storage-and-validate-the-installed-catalog-rollout.md) · W1 · P0 · Stage Safe storage and validate the installed catalog rollout
- [MC 0118](../../../.tasks/0118-enforce-source-permission-at-the-acquisition-boundary.md) · W1 · P0 · Enforce source permission at the acquisition boundary
- [MC 0119](../../../.tasks/0119-respect-manual-policy-and-a-single-acquisition-budget-per-tick.md) · W1 · P0 · Respect manual policy and a single acquisition budget per tick
- [MC 0120](../../../.tasks/0120-keep-stable-chapter-keys-and-snapshot-order-alongside-integer-aliases.md) · W1 · P1 · Keep stable chapter keys and snapshot order alongside integer aliases
- [MC 0121](../../../.tasks/0121-freeze-watcher-inventory-and-replay-consumer-examples.md) · W1 · P0 · Freeze watcher inventory and replay consumer examples
- [MC 0122](../../../.tasks/0122-persist-explicit-watch-ownership-and-observation-checkpoints.md) · W1 · P0 · Persist explicit watch ownership and observation checkpoints
- [MC 0123](../../../.tasks/0123-connect-media-core-to-the-existing-watcher-mcp-tools.md) · W1 · P0 · Connect Media Core to the existing watcher MCP tools
- [MC 0124](../../../.tasks/0124-bind-an-approved-url-or-existing-watch-through-browser-services.md) · W1 · P0 · Bind an approved URL or existing watch through browser services
- [MC 0125](../../../.tasks/0125-expose-bounded-check-now-and-honest-scan-diagnostics.md) · W1 · P1 · Expose bounded check now and honest scan diagnostics
- [MC 0126](../../../.tasks/0126-reconcile-a-silent-inventory-without-assuming-one-through-count.md) · W1 · P0 · Reconcile a silent inventory without assuming one through count
- [MC 0127](../../../.tasks/0127-resume-both-event-projections-after-cursor-loss-or-disconnect.md) · W1 · P0 · Resume both event projections after cursor loss or disconnect
- [MC 0128](../../../.tasks/0128-add-and-manage-a-supported-source-from-work-details.md) · W1 · P0 · Add and manage a supported source from work details
- [MC 0129](../../../.tasks/0129-request-sparse-downloads-and-recover-a-failed-job-by-identity.md) · W1 · P0 · Request sparse downloads and recover a failed job by identity
- [MC 0130](../../../.tasks/0130-show-inventory-differences-and-download-history-in-content.md) · W1 · P0 · Show inventory differences and download history in Content
- [MC 0131](../../../.tasks/0131-preserve-producer-identity-and-paginate-release-history.md) · W1 · P1 · Preserve producer identity and paginate release history
- [MC 0132](../../../.tasks/0132-bind-inbox-confirmation-to-the-previewed-file-and-edition.md) · W1 · P1 · Bind inbox confirmation to the previewed file and edition
- [MC 0133](../../../.tasks/0133-qualify-the-first-watch-and-acquisition-through-the-real-ui.md) · W1 · P0 · Qualify the first watch and acquisition through the real UI
- [MC 0134](../../../.tasks/0134-verify-downloader-provenance-and-permitted-source-access.md) · W1 · P0 · Verify downloader provenance and permitted source access
- [MC 0135](../../../.tasks/0135-activate-the-qualified-acquisition-path-on-the-existing-nas.md) · W1 · P0 · Activate the qualified acquisition path on the existing NAS
- [RW 0041](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0041-qualify-watcher-upgrade-and-private-mcp-on-nas.md) · W1 · P0 · Qualify watcher upgrade and private MCP on NAS
- [MC 0181](../../../.tasks/0181-fail-closed-on-changed-storage-identity-in-every-content-writer.md) · W1 · P0 · Fail closed on changed storage identity in every content writer
- [MC 0182](../../../.tasks/0182-choose-a-staged-book-and-edition-without-entering-internal-ids.md) · W1 · P1 · Choose a staged book and edition without entering internal IDs
- [TA ta-stage](../execution/pending-translator.md#ta-stage) · W1 · P1 · Подготовить выключенный артефакт для NAS
