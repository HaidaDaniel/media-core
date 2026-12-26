# DAG и фронты готовности

Слева задача, справа все её прямые prerequisites. Исторические листья уже есть в соответствующих реестрах. Уровень равен 1 + максимальный уровень новой предпосылки. Уровни показывают возможность, а не команду на параллельный запуск. Сначала проверить пересечения файлов и внешние разрешения.

|Уровень|Задача|После|Допуск поверх зависимостей|
|---|---|---|---|
|1|[RW 0035](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0035-guard-source-access-before-any-catalog-request.md)|release-watcher:0016|offline|
|1|[RW 0036](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0036-persist-source-observation-generation-and-completeness.md)|release-watcher:0017|offline|
|1|[MC 0111](../../../.tasks/0111-inventory-the-running-nas-and-safe-volume-read-only.md)|media-core:0102|operator-window|
|1|[MC 0112](../../../.tasks/0112-record-scoped-decisions-for-reader-and-translation-requests.md)|media-core:0103|owner-ADR|
|1|[MC 0113](../../../.tasks/0113-unify-service-paths-and-refuse-an-absent-library-mount.md)|media-core:0102|offline|
|1|[MC 0114](../../../.tasks/0114-capture-a-coherent-library-root-beside-the-database-archive.md)|media-core:0086|offline|
|1|[MC 0118](../../../.tasks/0118-enforce-source-permission-at-the-acquisition-boundary.md)|media-core:0098|offline|
|1|[MC 0121](../../../.tasks/0121-freeze-watcher-inventory-and-replay-consumer-examples.md)|media-core:0088|offline|
|1|[MC 0131](../../../.tasks/0131-preserve-producer-identity-and-paginate-release-history.md)|media-core:0043|offline|
|1|[MC 0132](../../../.tasks/0132-bind-inbox-confirmation-to-the-previewed-file-and-edition.md)|media-core:0099|offline|
|1|[MC 0136](../../../.tasks/0136-freeze-translation-exchange-v1-with-offline-fixtures.md)|media-core:0103|offline|
|1|[MC 0137](../../../.tasks/0137-fence-chapter-writes-and-finalization-against-source-changes.md)|media-core:0089|offline|
|1|[TA ta-map](pending-translator.md#ta-map)|translator-agent:0556|SAFE_TO_START|
|2|[RW 0037](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0037-finish-incomplete-first-observations-without-false-additions.md)|release-watcher:0036|offline|
|2|[MC 0134](../../../.tasks/0134-verify-downloader-provenance-and-permitted-source-access.md)|media-core:0111|source-rights|
|2|[TA ta-stage](pending-translator.md#ta-stage)|media-core:0111|REQUIRES_OWNER_COORDINATION|
|2|[MC 0120](../../../.tasks/0120-keep-stable-chapter-keys-and-snapshot-order-alongside-integer-aliases.md)|media-core:0084, media-core:0112|accepted-ADR|
|2|[MC 0160](../../../.tasks/0160-expose-verified-original-chapters-and-a-paged-browser-toc.md)|media-core:0112, media-core:0103|accepted-ADR|
|2|[MC 0115](../../../.tasks/0115-verify-paired-recovery-on-a-completely-empty-destination.md)|media-core:0114|offline|
|2|[MC 0181](../../../.tasks/0181-fail-closed-on-changed-storage-identity-in-every-content-writer.md)|media-core:0113, media-core:0114|offline|
|2|[MC 0119](../../../.tasks/0119-respect-manual-policy-and-a-single-acquisition-budget-per-tick.md)|media-core:0092, media-core:0118|offline|
|2|[MC 0122](../../../.tasks/0122-persist-explicit-watch-ownership-and-observation-checkpoints.md)|media-core:0121|offline|
|2|[MC 0123](../../../.tasks/0123-connect-media-core-to-the-existing-watcher-mcp-tools.md)|media-core:0121|offline|
|2|[MC 0140](../../../.tasks/0140-store-bounded-translation-requests-and-fenced-execution-attempts.md)|media-core:0112, media-core:0136|accepted-ADR|
|2|[MC 0138](../../../.tasks/0138-select-an-immutable-readable-translation-per-verified-chapter.md)|media-core:0137, media-core:0112|accepted-ADR|
|2|[TA ta-fixtures](pending-translator.md#ta-fixtures)|pending:translator-agent:ta-map, media-core:0136|SAFE_WITH_FIXTURES|
|3|[RW 0038](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0038-expose-bounded-release-inventory-through-existing-mcp.md)|release-watcher:0037|offline|
|3|[MC 0161](../../../.tasks/0161-read-originals-in-a-mobile-first-routed-view.md)|media-core:0160|offline|
|3|[MC 0164](../../../.tasks/0164-persist-a-revisioned-reading-anchor-across-devices.md)|media-core:0120, media-core:0160|offline|
|3|[MC 0116](../../../.tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md)|media-core:0111, media-core:0115|operator-window|
|3|[MC 0124](../../../.tasks/0124-bind-an-approved-url-or-existing-watch-through-browser-services.md)|media-core:0122, media-core:0123|offline|
|3|[MC 0126](../../../.tasks/0126-reconcile-a-silent-inventory-without-assuming-one-through-count.md)|media-core:0122, media-core:0123|offline|
|3|[MC 0141](../../../.tasks/0141-serve-assigned-immutable-inputs-to-a-scoped-worker.md)|media-core:0140|offline|
|3|[MC 0152](../../../.tasks/0152-persist-one-effective-automation-policy-per-source-and-edition.md)|media-core:0119, media-core:0140|offline|
|3|[MC 0139](../../../.tasks/0139-retain-distinct-external-translations-and-manual-revisions.md)|media-core:0138|offline|
|3|[MC 0153](../../../.tasks/0153-compute-bounded-readable-windows-from-ordered-keys.md)|media-core:0120, media-core:0138|offline|
|3|[MC 0162](../../../.tasks/0162-resolve-readable-translations-without-exposing-drafts.md)|media-core:0160, media-core:0138|offline|
|3|[TA ta-snapshot](pending-translator.md#ta-snapshot)|pending:translator-agent:ta-fixtures|SAFE_AFTER_CONTRACT_FREEZE|
|3|[TA ta-profile](pending-translator.md#ta-profile)|pending:translator-agent:ta-fixtures|REQUIRES_OWNER_COORDINATION|
|3|[TA ta-state](pending-translator.md#ta-state)|pending:translator-agent:ta-fixtures|SAFE_AFTER_CONTRACT_FREEZE|
|4|[RW 0039](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0039-allow-a-single-watch-scan-through-the-mcp-write-gate.md)|release-watcher:0035, release-watcher:0038|offline|
|4|[RW 0040](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0040-pin-mcp-inventory-and-events-against-restart-fixtures.md)|release-watcher:0038, release-watcher:0035|offline|
|4|[MC 0166](../../../.tasks/0166-make-reading-typography-and-themes-accessible.md)|media-core:0161|offline|
|4|[MC 0117](../../../.tasks/0117-stage-safe-storage-and-validate-the-installed-catalog-rollout.md)|media-core:0116, media-core:0113, media-core:0181|operator-window|
|4|[MC 0128](../../../.tasks/0128-add-and-manage-a-supported-source-from-work-details.md)|media-core:0124|offline|
|4|[MC 0127](../../../.tasks/0127-resume-both-event-projections-after-cursor-loss-or-disconnect.md)|media-core:0126, media-core:0119|offline|
|4|[MC 0129](../../../.tasks/0129-request-sparse-downloads-and-recover-a-failed-job-by-identity.md)|media-core:0126, media-core:0119, media-core:0118|offline|
|4|[MC 0142](../../../.tasks/0142-accept-attributed-chapter-results-with-repeatable-receipts.md)|media-core:0141, media-core:0137|offline|
|4|[MC 0143](../../../.tasks/0143-reconcile-monotone-worker-progress-and-interruption-states.md)|media-core:0141|offline|
|4|[MC 0163](../../../.tasks/0163-open-a-published-translation-and-switch-readable-versions.md)|media-core:0162, media-core:0161|offline|
|4|[MC 0168](../../../.tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md)|media-core:0162|offline|
|4|[TA ta-publish](pending-translator.md#ta-publish)|pending:translator-agent:ta-snapshot|SAFE_AFTER_CONTRACT_FREEZE|
|4|[TA ta-run](pending-translator.md#ta-run)|pending:translator-agent:ta-snapshot, pending:translator-agent:ta-profile|BLOCKED_BY_ACTIVE_DEVELOPMENT|
|5|[RW 0041](https://github.com/HaidaDaniel/release-watcher/blob/planning/unified-media-library-w0/.tasks/0041-qualify-watcher-upgrade-and-private-mcp-on-nas.md)|release-watcher:0040, release-watcher:0039, media-core:0111|operator-window|
|5|[MC 0125](../../../.tasks/0125-expose-bounded-check-now-and-honest-scan-diagnostics.md)|media-core:0124, release-watcher:0039, media-core:0128|offline|
|5|[MC 0182](../../../.tasks/0182-choose-a-staged-book-and-edition-without-entering-internal-ids.md)|media-core:0132, media-core:0128|offline|
|5|[MC 0130](../../../.tasks/0130-show-inventory-differences-and-download-history-in-content.md)|media-core:0129, media-core:0128|offline|
|5|[MC 0154](../../../.tasks/0154-reconcile-download-and-translation-demand-in-bounded-ticks.md)|media-core:0152, media-core:0153, media-core:0127, media-core:0129, media-core:0164|offline|
|5|[MC 0145](../../../.tasks/0145-review-and-publish-attributed-selections-through-a-session.md)|media-core:0138, media-core:0142|offline|
|5|[MC 0144](../../../.tasks/0144-expose-profile-choice-and-sparse-requests-to-browser-sessions.md)|media-core:0140, media-core:0138, media-core:0143|offline|
|5|[MC 0165](../../../.tasks/0165-continue-reading-on-a-second-device-after-a-closed-session.md)|media-core:0164, media-core:0163|offline|
|5|[MC 0170](../../../.tasks/0170-compare-two-published-versions-in-a-wide-reader.md)|media-core:0163|offline|
|5|[TA ta-conformance](pending-translator.md#ta-conformance)|pending:translator-agent:ta-run, pending:translator-agent:ta-state, pending:translator-agent:ta-publish, media-core:0142, media-core:0143|REQUIRES_OWNER_COORDINATION|
|6|[MC 0133](../../../.tasks/0133-qualify-the-first-watch-and-acquisition-through-the-real-ui.md)|media-core:0130, release-watcher:0040, media-core:0127|offline|
|6|[MC 0155](../../../.tasks/0155-bound-retries-and-share-capacity-across-active-books.md)|media-core:0154, media-core:0143|offline|
|6|[MC 0156](../../../.tasks/0156-reconcile-publication-after-source-changes-without-replacing-edits.md)|media-core:0152, media-core:0145, media-core:0139, media-core:0120|offline|
|6|[MC 0146](../../../.tasks/0146-choose-profile-and-chapters-and-follow-a-request-in-content.md)|media-core:0144|offline|
|6|[MC 0167](../../../.tasks/0167-bookmark-a-versioned-passage-without-changing-progress.md)|media-core:0165|offline|
|6|[MC 0171](../../../.tasks/0171-verify-mobile-continuation-and-large-books-with-isolated-browsers.md)|media-core:0165, media-core:0166|offline|
|7|[MC 0135](../../../.tasks/0135-activate-the-qualified-acquisition-path-on-the-existing-nas.md)|media-core:0117, media-core:0134, media-core:0133, release-watcher:0041, media-core:0161|NAS-source|
|7|[MC 0157](../../../.tasks/0157-expose-effective-policy-preview-and-automation-activity.md)|media-core:0154, media-core:0156, media-core:0155|offline|
|7|[MC 0147](../../../.tasks/0147-present-quality-and-publish-a-selected-translation-version.md)|media-core:0145, media-core:0146, media-core:0143|offline|
|8|[MC 0172](../../../.tasks/0172-expose-read-only-readiness-and-redacted-operational-status.md)|media-core:0113, media-core:0157|offline|
|8|[MC 0148](../../../.tasks/0148-recover-interrupted-requests-and-preserve-manual-changes-in-ui.md)|media-core:0147, media-core:0139|offline|
|8|[MC 0149](../../../.tasks/0149-prove-a-complete-browser-round-trip-with-a-fixture-worker.md)|media-core:0147|offline|
|9|[MC 0158](../../../.tasks/0158-configure-automation-and-resolve-blocked-chapters-in-activity.md)|media-core:0157, media-core:0130, media-core:0148, media-core:0131|offline|
|9|[MC 0169](../../../.tasks/0169-offer-book-exports-and-targeted-retranslation-from-reader.md)|media-core:0168, media-core:0163, media-core:0148|offline|
|9|[MC 0150](../../../.tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md)|media-core:0149, pending:translator-agent:ta-conformance|owner-loopback|
|10|[MC 0159](../../../.tasks/0159-qualify-unattended-replenishment-across-restart-with-no-inference.md)|media-core:0158, media-core:0149|offline|
|10|[MC 0180](../../../.tasks/0180-install-the-verified-reader-and-exchange-with-dispatch-disabled.md)|media-core:0150, media-core:0163, media-core:0117|NAS-disabled|
|10|[TA ta-admit](pending-translator.md#ta-admit)|pending:translator-agent:ta-conformance, media-core:0150|REQUIRES_OWNER_COORDINATION|
|11|[MC 0174](../../../.tasks/0174-rehearse-upgrades-and-restore-the-integrated-nas-installation.md)|media-core:0172, media-core:0159, media-core:0171, media-core:0117, release-watcher:0041, media-core:0180|operator-window|
|11|[MC 0151](../../../.tasks/0151-qualify-one-authorized-real-translation-and-publication.md)|media-core:0150, media-core:0117, pending:translator-agent:ta-admit, media-core:0180|owner-real-model|
|12|[MC 0173](../../../.tasks/0173-witness-the-first-real-book-in-the-installed-mobile-reader.md)|media-core:0151, media-core:0163, media-core:0135|operator-window|
|13|[MC 0175](../../../.tasks/0175-witness-stage-a-on-three-to-five-permitted-chapters.md)|media-core:0173, media-core:0174, media-core:0125, media-core:0134|operator-window, owner-real-model|
|14|[MC 0176](../../../.tasks/0176-witness-stage-b-restart-and-replay-on-ten-chapters.md)|media-core:0175|operator-window, owner-real-model|
|15|[MC 0177](../../../.tasks/0177-measure-sustained-acquisition-and-translation-on-fifty-chapters.md)|media-core:0176|operator-window, owner-real-model|
|16|[MC 0178](../../../.tasks/0178-prove-daily-reading-and-replenishment-on-a-hundred-or-more-chapters.md)|media-core:0177|operator-window, owner-real-model|
|17|[MC 0179](../../../.tasks/0179-record-operator-disposition-and-daily-maintenance-procedure.md)|media-core:0178|operator-window|
