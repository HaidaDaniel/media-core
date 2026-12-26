# Индекс APK · MC, RW, TA

Источник исполнения — локальная карточка по ссылке. Числа без префикса в Depends on принадлежат её репозиторию. См. [полный граф](dependency-graph.md). Для новых проверок команды описывают будущие ожидания.

|Ключ|Волна|Приоритет|Риск|Lane|Работа|
|---|---|---|---|---|---|
|[RW 0035](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0035-guard-source-access-before-any-catalog-request.md)|W1|P0|high|D|Guard source access before any catalog request|
|[RW 0036](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0036-persist-source-observation-generation-and-completeness.md)|W1|P0|high|D|Persist source observation generation and completeness|
|[RW 0037](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0037-finish-incomplete-first-observations-without-false-additions.md)|W1|P0|high|D|Finish incomplete first observations without false additions|
|[RW 0038](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0038-expose-bounded-release-inventory-through-existing-mcp.md)|W1|P0|high|D|Expose bounded release inventory through existing MCP|
|[RW 0039](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0039-allow-a-single-watch-scan-through-the-mcp-write-gate.md)|W1|P0|high|D|Allow a single watch scan through the MCP write gate|
|[RW 0040](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0040-pin-mcp-inventory-and-events-against-restart-fixtures.md)|W1|P0|medium|H|Pin MCP inventory and events against restart fixtures|
|[MC 0111](../../../.tasks/0111-inventory-the-running-nas-and-safe-volume-read-only.md)|W1|P0|high|I|Inventory the running NAS and Safe volume read only|
|[MC 0112](../../../.tasks/0112-record-scoped-decisions-for-reader-and-translation-requests.md)|W1|P0|medium|J|Record scoped decisions for reader and translation requests|
|[MC 0113](../../../.tasks/0113-unify-service-paths-and-refuse-an-absent-library-mount.md)|W1|P0|high|I|Unify service paths and refuse an absent library mount|
|[MC 0114](../../../.tasks/0114-capture-a-coherent-library-root-beside-the-database-archive.md)|W1|P0|high|I|Capture a coherent library root beside the database archive|
|[MC 0115](../../../.tasks/0115-verify-paired-recovery-on-a-completely-empty-destination.md)|W1|P0|high|I|Verify paired recovery on a completely empty destination|
|[MC 0116](../../../.tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md)|W1|P0|critical|I|Prove rollback before updating the existing NAS library|
|[MC 0117](../../../.tasks/0117-stage-safe-storage-and-validate-the-installed-catalog-rollout.md)|W1|P0|critical|I|Stage Safe storage and validate the installed catalog rollout|
|[MC 0118](../../../.tasks/0118-enforce-source-permission-at-the-acquisition-boundary.md)|W1|P0|high|A|Enforce source permission at the acquisition boundary|
|[MC 0119](../../../.tasks/0119-respect-manual-policy-and-a-single-acquisition-budget-per-tick.md)|W1|P0|high|A|Respect manual policy and a single acquisition budget per tick|
|[MC 0120](../../../.tasks/0120-keep-stable-chapter-keys-and-snapshot-order-alongside-integer-aliases.md)|W1|P1|high|A|Keep stable chapter keys and snapshot order alongside integer aliases|
|[MC 0121](../../../.tasks/0121-freeze-watcher-inventory-and-replay-consumer-examples.md)|W1|P0|medium|E|Freeze watcher inventory and replay consumer examples|
|[MC 0122](../../../.tasks/0122-persist-explicit-watch-ownership-and-observation-checkpoints.md)|W1|P0|high|A|Persist explicit watch ownership and observation checkpoints|
|[MC 0123](../../../.tasks/0123-connect-media-core-to-the-existing-watcher-mcp-tools.md)|W1|P0|high|D|Connect Media Core to the existing watcher MCP tools|
|[MC 0124](../../../.tasks/0124-bind-an-approved-url-or-existing-watch-through-browser-services.md)|W1|P0|high|B|Bind an approved URL or existing watch through browser services|
|[MC 0125](../../../.tasks/0125-expose-bounded-check-now-and-honest-scan-diagnostics.md)|W1|P1|medium|B|Expose bounded check now and honest scan diagnostics|
|[MC 0126](../../../.tasks/0126-reconcile-a-silent-inventory-without-assuming-one-through-count.md)|W1|P0|high|A|Reconcile a silent inventory without assuming one through count|
|[MC 0127](../../../.tasks/0127-resume-both-event-projections-after-cursor-loss-or-disconnect.md)|W1|P0|high|A|Resume both event projections after cursor loss or disconnect|
|[MC 0128](../../../.tasks/0128-add-and-manage-a-supported-source-from-work-details.md)|W1|P0|medium|C|Add and manage a supported source from work details|
|[MC 0129](../../../.tasks/0129-request-sparse-downloads-and-recover-a-failed-job-by-identity.md)|W1|P0|high|B|Request sparse downloads and recover a failed job by identity|
|[MC 0130](../../../.tasks/0130-show-inventory-differences-and-download-history-in-content.md)|W1|P0|medium|C|Show inventory differences and download history in Content|
|[MC 0131](../../../.tasks/0131-preserve-producer-identity-and-paginate-release-history.md)|W1|P1|medium|C|Preserve producer identity and paginate release history|
|[MC 0132](../../../.tasks/0132-bind-inbox-confirmation-to-the-previewed-file-and-edition.md)|W1|P1|medium|B|Bind inbox confirmation to the previewed file and edition|
|[MC 0133](../../../.tasks/0133-qualify-the-first-watch-and-acquisition-through-the-real-ui.md)|W1|P0|high|H|Qualify the first watch and acquisition through the real UI|
|[MC 0134](../../../.tasks/0134-verify-downloader-provenance-and-permitted-source-access.md)|W1|P0|high|I|Verify downloader provenance and permitted source access|
|[MC 0135](../../../.tasks/0135-activate-the-qualified-acquisition-path-on-the-existing-nas.md)|W1|P0|critical|I|Activate the qualified acquisition path on the existing NAS|
|[RW 0041](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0041-qualify-watcher-upgrade-and-private-mcp-on-nas.md)|W1|P0|critical|I|Qualify watcher upgrade and private MCP on NAS|
|[MC 0136](../../../.tasks/0136-freeze-translation-exchange-v1-with-offline-fixtures.md)|W2-B|P0|medium|E|Freeze translation exchange v1 with offline fixtures|
|[MC 0137](../../../.tasks/0137-fence-chapter-writes-and-finalization-against-source-changes.md)|W2-A|P0|high|A|Fence chapter writes and finalization against source changes|
|[MC 0138](../../../.tasks/0138-select-an-immutable-readable-translation-per-verified-chapter.md)|W2-A|P0|high|A|Select an immutable readable translation per verified chapter|
|[MC 0139](../../../.tasks/0139-retain-distinct-external-translations-and-manual-revisions.md)|W2-A|P1|high|A|Retain distinct external translations and manual revisions|
|[MC 0140](../../../.tasks/0140-store-bounded-translation-requests-and-fenced-execution-attempts.md)|W2-A|P0|high|A|Store bounded translation requests and fenced execution attempts|
|[MC 0141](../../../.tasks/0141-serve-assigned-immutable-inputs-to-a-scoped-worker.md)|W2-A|P0|high|B|Serve assigned immutable inputs to a scoped worker|
|[MC 0142](../../../.tasks/0142-accept-attributed-chapter-results-with-repeatable-receipts.md)|W2-A|P0|high|B|Accept attributed chapter results with repeatable receipts|
|[MC 0143](../../../.tasks/0143-reconcile-monotone-worker-progress-and-interruption-states.md)|W2-A|P0|high|B|Reconcile monotone worker progress and interruption states|
|[MC 0144](../../../.tasks/0144-expose-profile-choice-and-sparse-requests-to-browser-sessions.md)|W2-A|P0|medium|B|Expose profile choice and sparse requests to browser sessions|
|[MC 0145](../../../.tasks/0145-review-and-publish-attributed-selections-through-a-session.md)|W2-A|P0|high|B|Review and publish attributed selections through a session|
|[MC 0146](../../../.tasks/0146-choose-profile-and-chapters-and-follow-a-request-in-content.md)|W2-A|P0|medium|C|Choose profile and chapters and follow a request in Content|
|[MC 0147](../../../.tasks/0147-present-quality-and-publish-a-selected-translation-version.md)|W2-A|P0|medium|C|Present quality and publish a selected translation version|
|[MC 0148](../../../.tasks/0148-recover-interrupted-requests-and-preserve-manual-changes-in-ui.md)|W2-A|P1|medium|C|Recover interrupted requests and preserve manual changes in UI|
|[MC 0149](../../../.tasks/0149-prove-a-complete-browser-round-trip-with-a-fixture-worker.md)|W2-B|P0|high|H|Prove a complete browser round trip with a fixture worker|
|[MC 0150](../../../.tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md)|W2-E|P0|high|H|Require the real Translator adapter with loopback inference|
|[MC 0151](../../../.tasks/0151-qualify-one-authorized-real-translation-and-publication.md)|W2-E|P0|critical|J|Qualify one authorized real translation and publication|
|[MC 0152](../../../.tasks/0152-persist-one-effective-automation-policy-per-source-and-edition.md)|W3|P1|high|A|Persist one effective automation policy per source and edition|
|[MC 0153](../../../.tasks/0153-compute-bounded-readable-windows-from-ordered-keys.md)|W3|P1|medium|A|Compute bounded readable windows from ordered keys|
|[MC 0154](../../../.tasks/0154-reconcile-download-and-translation-demand-in-bounded-ticks.md)|W3|P1|high|A|Reconcile download and translation demand in bounded ticks|
|[MC 0155](../../../.tasks/0155-bound-retries-and-share-capacity-across-active-books.md)|W3|P1|high|A|Bound retries and share capacity across active books|
|[MC 0156](../../../.tasks/0156-reconcile-publication-after-source-changes-without-replacing-edits.md)|W3|P1|high|A|Reconcile publication after source changes without replacing edits|
|[MC 0157](../../../.tasks/0157-expose-effective-policy-preview-and-automation-activity.md)|W3|P1|medium|B|Expose effective policy preview and automation activity|
|[MC 0158](../../../.tasks/0158-configure-automation-and-resolve-blocked-chapters-in-activity.md)|W3|P1|medium|C|Configure automation and resolve blocked chapters in Activity|
|[MC 0159](../../../.tasks/0159-qualify-unattended-replenishment-across-restart-with-no-inference.md)|W3|P1|high|H|Qualify unattended replenishment across restart with no inference|
|[MC 0160](../../../.tasks/0160-expose-verified-original-chapters-and-a-paged-browser-toc.md)|W4|P0|medium|B|Expose verified original chapters and a paged browser TOC|
|[MC 0161](../../../.tasks/0161-read-originals-in-a-mobile-first-routed-view.md)|W4|P0|medium|G|Read originals in a mobile first routed view|
|[MC 0162](../../../.tasks/0162-resolve-readable-translations-without-exposing-drafts.md)|W4|P0|medium|B|Resolve readable translations without exposing drafts|
|[MC 0163](../../../.tasks/0163-open-a-published-translation-and-switch-readable-versions.md)|W4|P0|medium|G|Open a published translation and switch readable versions|
|[MC 0164](../../../.tasks/0164-persist-a-revisioned-reading-anchor-across-devices.md)|W4|P1|high|G|Persist a revisioned reading anchor across devices|
|[MC 0165](../../../.tasks/0165-continue-reading-on-a-second-device-after-a-closed-session.md)|W4|P1|medium|G|Continue reading on a second device after a closed session|
|[MC 0166](../../../.tasks/0166-make-reading-typography-and-themes-accessible.md)|W4|P1|medium|G|Make reading typography and themes accessible|
|[MC 0167](../../../.tasks/0167-bookmark-a-versioned-passage-without-changing-progress.md)|W4|P2|medium|G|Bookmark a versioned passage without changing progress|
|[MC 0168](../../../.tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md)|W4|P2|medium|B|Export a verified selection as EPUB or plain text|
|[MC 0169](../../../.tasks/0169-offer-book-exports-and-targeted-retranslation-from-reader.md)|W4|P2|medium|G|Offer book exports and targeted retranslation from Reader|
|[MC 0170](../../../.tasks/0170-compare-two-published-versions-in-a-wide-reader.md)|W4|P3|low|G|Compare two published versions in a wide reader|
|[MC 0171](../../../.tasks/0171-verify-mobile-continuation-and-large-books-with-isolated-browsers.md)|W4|P1|medium|H|Verify mobile continuation and large books with isolated browsers|
|[MC 0172](../../../.tasks/0172-expose-read-only-readiness-and-redacted-operational-status.md)|W5|P1|medium|I|Expose read only readiness and redacted operational status|
|[MC 0173](../../../.tasks/0173-witness-the-first-real-book-in-the-installed-mobile-reader.md)|W5|P0|critical|J|Witness the first real book in the installed mobile reader|
|[MC 0174](../../../.tasks/0174-rehearse-upgrades-and-restore-the-integrated-nas-installation.md)|W5|P1|critical|I|Rehearse upgrades and restore the integrated NAS installation|
|[MC 0175](../../../.tasks/0175-witness-stage-a-on-three-to-five-permitted-chapters.md)|W5|P1|critical|J|Witness stage A on three to five permitted chapters|
|[MC 0176](../../../.tasks/0176-witness-stage-b-restart-and-replay-on-ten-chapters.md)|W5|P1|critical|J|Witness stage B restart and replay on ten chapters|
|[MC 0177](../../../.tasks/0177-measure-sustained-acquisition-and-translation-on-fifty-chapters.md)|W5|P1|critical|J|Measure sustained acquisition and translation on fifty chapters|
|[MC 0178](../../../.tasks/0178-prove-daily-reading-and-replenishment-on-a-hundred-or-more-chapters.md)|W5|P1|critical|J|Prove daily reading and replenishment on a hundred or more chapters|
|[MC 0179](../../../.tasks/0179-record-operator-disposition-and-daily-maintenance-procedure.md)|W5|P1|high|J|Record operator disposition and daily maintenance procedure|
|[MC 0180](../../../.tasks/0180-install-the-verified-reader-and-exchange-with-dispatch-disabled.md)|W2-E|P0|critical|I|Install the verified reader and exchange with dispatch disabled|
|[MC 0181](../../../.tasks/0181-fail-closed-on-changed-storage-identity-in-every-content-writer.md)|W1|P0|high|A|Fail closed on changed storage identity in every content writer|
|[MC 0182](../../../.tasks/0182-choose-a-staged-book-and-edition-without-entering-internal-ids.md)|W1|P1|medium|C|Choose a staged book and edition without entering internal IDs|
|[TA ta-stage](pending-translator.md#ta-stage)|W1|P1|high|F|Подготовить выключенный артефакт для NAS|
|[TA ta-map](pending-translator.md#ta-map)|W2-B|P0|medium|F|Сопоставить доступные возможности сервиса и требования v1|
|[TA ta-fixtures](pending-translator.md#ta-fixtures)|W2-B|P0|medium|F|Закрепить двусторонние примеры обмена|
|[TA ta-snapshot](pending-translator.md#ta-snapshot)|W2-C|P0|high|F|Скачать закреплённый snapshot в приватный кэш|
|[TA ta-publish](pending-translator.md#ta-publish)|W2-C|P0|medium|F|Вернуть проверенные главы и восстановить потерянную квитанцию|
|[TA ta-profile](pending-translator.md#ta-profile)|W2-D|P0|medium|F|Показать одобренные профили без адресов и секретов|
|[TA ta-run](pending-translator.md#ta-run)|W2-D|P0|high|F|Связать claim с одним допущенным запуском TranslationService|
|[TA ta-state](pending-translator.md#ta-state)|W2-C|P0|medium|F|Спроецировать статусы и поддержанные команды остановки|
|[TA ta-conformance](pending-translator.md#ta-conformance)|W2-E|P0|high|F|Проверить адаптер со штатным admission и MockProvider|
|[TA ta-admit](pending-translator.md#ta-admit)|W2-E|P0|high|F|Зафиксировать допуск конкретного адаптера и профиля|
