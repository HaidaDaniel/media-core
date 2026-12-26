# W2 · translator-integration

A — MC сервисы, B — примеры и fake worker, C — отделённый адаптер, D — допуск владельца, E — совместный запуск и проверка. Сначала 0149, затем отдельно разрешённая 0150, выключенный rollout 0180 и только с допуском 0151. Видимый результат 0173.

[Проверить зависимости](../execution/dependency-graph.md) перед claim.

- [MC 0136](../../../.tasks/0136-freeze-translation-exchange-v1-with-offline-fixtures.md) · W2-B · P0 · Freeze translation exchange v1 with offline fixtures
- [MC 0137](../../../.tasks/0137-fence-chapter-writes-and-finalization-against-source-changes.md) · W2-A · P0 · Fence chapter writes and finalization against source changes
- [MC 0138](../../../.tasks/0138-select-an-immutable-readable-translation-per-verified-chapter.md) · W2-A · P0 · Select an immutable readable translation per verified chapter
- [MC 0139](../../../.tasks/0139-retain-distinct-external-translations-and-manual-revisions.md) · W2-A · P1 · Retain distinct external translations and manual revisions
- [MC 0140](../../../.tasks/0140-store-bounded-translation-requests-and-fenced-execution-attempts.md) · W2-A · P0 · Store bounded translation requests and fenced execution attempts
- [MC 0141](../../../.tasks/0141-serve-assigned-immutable-inputs-to-a-scoped-worker.md) · W2-A · P0 · Serve assigned immutable inputs to a scoped worker
- [MC 0142](../../../.tasks/0142-accept-attributed-chapter-results-with-repeatable-receipts.md) · W2-A · P0 · Accept attributed chapter results with repeatable receipts
- [MC 0143](../../../.tasks/0143-reconcile-monotone-worker-progress-and-interruption-states.md) · W2-A · P0 · Reconcile monotone worker progress and interruption states
- [MC 0144](../../../.tasks/0144-expose-profile-choice-and-sparse-requests-to-browser-sessions.md) · W2-A · P0 · Expose profile choice and sparse requests to browser sessions
- [MC 0145](../../../.tasks/0145-review-and-publish-attributed-selections-through-a-session.md) · W2-A · P0 · Review and publish attributed selections through a session
- [MC 0146](../../../.tasks/0146-choose-profile-and-chapters-and-follow-a-request-in-content.md) · W2-A · P0 · Choose profile and chapters and follow a request in Content
- [MC 0147](../../../.tasks/0147-present-quality-and-publish-a-selected-translation-version.md) · W2-A · P0 · Present quality and publish a selected translation version
- [MC 0148](../../../.tasks/0148-recover-interrupted-requests-and-preserve-manual-changes-in-ui.md) · W2-A · P1 · Recover interrupted requests and preserve manual changes in UI
- [MC 0149](../../../.tasks/0149-prove-a-complete-browser-round-trip-with-a-fixture-worker.md) · W2-B · P0 · Prove a complete browser round trip with a fixture worker
- [MC 0150](../../../.tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md) · W2-E · P0 · Require the real Translator adapter with loopback inference
- [MC 0151](../../../.tasks/0151-qualify-one-authorized-real-translation-and-publication.md) · W2-E · P0 · Qualify one authorized real translation and publication
- [MC 0180](../../../.tasks/0180-install-the-verified-reader-and-exchange-with-dispatch-disabled.md) · W2-E · P0 · Install the verified reader and exchange with dispatch disabled
- [TA ta-map](../execution/pending-translator.md#ta-map) · W2-B · P0 · Сопоставить доступные возможности сервиса и требования v1
- [TA ta-fixtures](../execution/pending-translator.md#ta-fixtures) · W2-B · P0 · Закрепить двусторонние примеры обмена
- [TA ta-snapshot](../execution/pending-translator.md#ta-snapshot) · W2-C · P0 · Скачать закреплённый snapshot в приватный кэш
- [TA ta-publish](../execution/pending-translator.md#ta-publish) · W2-C · P0 · Вернуть проверенные главы и восстановить потерянную квитанцию
- [TA ta-profile](../execution/pending-translator.md#ta-profile) · W2-D · P0 · Показать одобренные профили без адресов и секретов
- [TA ta-run](../execution/pending-translator.md#ta-run) · W2-D · P0 · Связать claim с одним допущенным запуском TranslationService
- [TA ta-state](../execution/pending-translator.md#ta-state) · W2-C · P0 · Спроецировать статусы и поддержанные команды остановки
- [TA ta-conformance](../execution/pending-translator.md#ta-conformance) · W2-E · P0 · Проверить адаптер со штатным admission и MockProvider
- [TA ta-admit](../execution/pending-translator.md#ta-admit) · W2-E · P0 · Зафиксировать допуск конкретного адаптера и профиля
