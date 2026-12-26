# Реестры до W0

Срезы из 00-baselines, git ls-files, включая архив. Состояние todo или blocked не даёт разрешения на запуск. Время и результаты в docs/progress.md и исходном Markdown каждого репозитория. Номера в таблицах локальны. Статус done отражает lifecycle, объём проверенных свойств ограничен аудитами.

## media-core

110 карточек. canceled 1, done 108, todo 1. В таблице релевантный срез и все незакрытые.

|ID|Срез|Фактическая задача|
|---|---|---|
|[0015](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0015-record-edition-progress-by-unit-with-correction-history.md)|done|Record edition progress by unit with correction history|
|[0022](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0022-create-consistent-sqlite-snapshot-backups-with-manifests.md)|done|Create consistent SQLite snapshot backups with manifests|
|[0023](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0023-restore-validated-backups-under-exclusive-maintenance.md)|done|Restore validated backups under exclusive maintenance|
|[0042](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0042-stage-immutable-release-watcher-events-idempotently.md)|done|Stage immutable Release Watcher events idempotently|
|[0043](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0043-bind-imported-releases-and-expose-release-history-across-interfaces.md)|done|Bind imported releases and expose release history across interfaces|
|[0045](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0045-verify-anime-source-and-duplicate-workflows-through-web-and-mcp.md)|done|Verify anime-source and duplicate workflows through Web and MCP|
|[0067](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0067-prepare-ci-hardened-service-units-and-a-backup-runbook.md)|done|Prepare CI, hardened service units and a backup runbook|
|[0079](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0079-dark-first-media-library-ui-and-provider-based-cover-discovery.md)|done|Dark-first media library UI and provider-based cover discovery|
|[0083](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0083-upgrade-agenticprojectkit-to-v063.md)|done|Upgrade AgenticProjectKit to v0.6.3|
|[0084](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0084-build-immutable-source-revision-store-and-library-root.md)|done|Build immutable source revision store and library root|
|[0085](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0085-expose-authenticated-library-api-and-translation-versions.md)|done|Expose authenticated Library API and translation versions|
|[0086](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0086-register-library-content-tables-in-the-export-registry.md)|done|Register library content tables in the export registry|
|[0087](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0087-implement-typed-narou-acquisition-engine-and-bounded-result-transport.md)|done|Implement typed Narou acquisition engine and bounded result transport|
|[0088](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0088-integrate-release-watcher-events-with-acquisition-reconciliation.md)|done|Integrate Release Watcher events with acquisition reconciliation|
|[0089](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0089-correct-0085-documentation-and-finalize-manifest-race.md)|done|Correct 0085 documentation and finalize manifest race|
|[0090](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0090-upgrade-agenticprojectkit-to-v064.md)|done|Upgrade AgenticProjectKit to v0.6.4|
|[0091](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0091-remediate-m3-residual-risks.md)|done|Remediate M3 residual risks and reconcile contracts|
|[0092](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0092-add-bounded-acquire-tick-command.md)|done|Add bounded non-resident acquire tick command and opt-in systemd units|
|[0093](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0093-package-downloader-locally.md)|done|Package maintained Narou downloader locally with reproducible artifacts|
|[0094](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0094-build-local-integration-harness.md)|done|Build isolated local cross-repository integration harness|
|[0095](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0095-implement-manual-library-import-backend.md)|done|Implement manual library inbox import backend|
|[0096](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0096-build-browser-library-ui.md)|done|Build browser-session library read adapters and M5 UI screens|
|[0097](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0097-upgrade-agenticprojectkit-to-v066.md)|done|Upgrade AgenticProjectKit to v0.6.6|
|[0098](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0098-fix-confirmed-m3-residual-runtime-defects.md)|done|Fix confirmed M3 residual runtime defects|
|[0099](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0099-extend-manual-import-to-external-editions-and-translations.md)|done|Extend manual import to external editions and translations|
|[0100](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0100-review-and-fix-the-browser-library-content-ui.md)|done|Review and fix the browser library content UI|
|[0101](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0101-qualify-multi-process-unified-library-integration.md)|done|Qualify multi-process unified library integration|
|[0102](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0102-prepare-deployment-qualification-and-nas-migration-runbook.md)|done|Prepare deployment qualification and NAS migration runbook|
|[0103](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0103-fix-production-machine-library-api-routing.md)|done|Fix production Machine Library API route registration|
|[0104](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0104-fix-import-test-seed-ordering-flake.md)|done|Fix order-dependent seed flake in import duplicate test|
|[0105](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0105-split-ci-go-checks-and-surface-failures.md)|done|Split CI Go checks and surface test failures|
|[0106](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0106-fix-rating-test-recorded-at-ordering-flake.md)|done|Fix rating test recorded_at ordering flake|
|[0107](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0107-pin-the-reviewed-apk-build-for-supervised-tasks.md)|done|Pin the reviewed APK build for Supervised tasks|
|[0108](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0108-separate-supervised-edits-from-apk-lifecycle-files.md)|done|Separate supervised edits from APK lifecycle files|
|[0109](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0109-document-supervised-apk-handoff-for-media-core.md)|done|Document supervised APK handoff for media-core|
|[0110](https://github.com/HaidaDaniel/media-core/blob/6b61457/.tasks/0110-document-supervised-completion-for-media-core.md)|todo|Document supervised completion for media-core|

## release-watcher

34 карточек. blocked 3, canceled 1, done 27, todo 3. В таблице релевантный срез и все незакрытые.

|ID|Срез|Фактическая задача|
|---|---|---|
|[0001](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0001-start.md)|canceled|Start Project|
|[0002](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0002-foundation-repository-docs-go-bootstrap-hooks-and-build.md)|done|Foundation: repository docs, Go bootstrap, hooks and build|
|[0003](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0003-persistence-domain-model-sqlite-schema-and-repositories.md)|done|Persistence: domain model, SQLite schema and repositories|
|[0004](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0004-sources-ssrf-safe-http-client-naro-and-rssatom-adapters.md)|done|Sources: SSRF-safe HTTP client, Naro and RSS/Atom adapters|
|[0005](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0005-vertical-slice-scan-detection-application-use-cases-and-cli-json.md)|done|Vertical slice: scan detection, application use cases and CLI JSON|
|[0006](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0006-notifications-durable-telegram-outbox-with-retries-and-ruen-messages.md)|done|Notifications: durable Telegram outbox with retries and RU/EN messages|
|[0007](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0007-installation-backuprestore-full-doctor-systemd-and-whoosh-assessment.md)|done|Installation: backup/restore, full doctor, systemd and Whoosh assessment|
|[0008](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0008-whoosh-core-deployment-spike.md)|blocked|Whoosh Core deployment spike|
|[0009](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0009-compare-whoosh-core-with-the-resledger-deployment-system.md)|todo|Compare Whoosh Core with the ResLedger deployment system|
|[0010](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0010-final-mvp-progress-and-handoff-status.md)|done|Final MVP progress and handoff status|
|[0011](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0011-correct-nar-api-status-semantics.md)|done|Correct Narō API status semantics|
|[0012](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0012-repository-and-local-verification-hardening.md)|done|Repository and local verification hardening|
|[0013](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0013-installation-and-scheduling-corrections.md)|done|Installation and scheduling corrections|
|[0014](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0014-preserve-event-history-when-removing-watches.md)|done|Preserve event history when removing watches|
|[0015](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0015-live-source-acceptance-and-end-to-end-regression.md)|done|Live source acceptance and end-to-end regression|
|[0016](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0016-mvp-acceptance-and-operational-readiness.md)|done|MVP acceptance and operational readiness|
|[0017](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0017-calendar-aware-daily-scheduling-without-skipped-runs.md)|done|Calendar-aware daily scheduling without skipped runs|
|[0018](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0018-cancel-pending-notifications-when-a-watch-is-removed.md)|done|Cancel pending notifications when a watch is removed|
|[0019](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0019-reconcile-apk-release-typing-with-functional-mvp-evidence.md)|done|Reconcile APK release typing with functional-MVP evidence|
|[0020](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0020-nas-resource-audit-and-deployment-safety-decision.md)|done|NAS resource audit and deployment safety decision|
|[0021](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0021-resource-limited-systemd-packaging-and-dev-side-artifact-delivery.md)|done|Resource-limited systemd packaging and dev-side artifact delivery|
|[0022](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0022-nas-installation-acceptance-and-whoosh-core-spike.md)|done|NAS installation acceptance and Whoosh Core spike|
|[0023](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0023-harden-system-installer-and-detect-system-level-timer-in-doctor.md)|done|Harden system installer and detect system-level timer in doctor|
|[0024](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0024-mcp-streamable-http-protocol-and-application-adapter.md)|done|MCP Streamable HTTP protocol and application adapter|
|[0025](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0025-mcp-authentication-http-hardening-and-systemd-packaging.md)|done|MCP authentication, HTTP hardening and systemd packaging|
|[0026](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0026-hermes-mcp-integration-and-deployment-acceptance.md)|blocked|Hermes MCP integration and deployment acceptance|
|[0027](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0027-document-adopted-repository.md)|todo|Document Adopted Repository|
|[0028](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0028-enable-mcp-service-autostart-by-default.md)|done|Enable MCP service autostart by default in the system installer|
|[0029](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0029-upgrade-agenticprojectkit-to-v063.md)|done|Upgrade AgenticProjectKit to v0.6.3|
|[0030](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0030-fix-tls-ca-and-leaf-certificate-generation.md)|done|Fix TLS CA and leaf certificate generation|
|[0031](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0031-add-strict-x509-regression-tests-for-tls-chain.md)|done|Add strict X.509 regression tests for TLS chain|
|[0032](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0032-safe-idempotent-tls-ca-migration-and-rollout-runbook.md)|blocked|Safe idempotent TLS CA migration and rollout runbook|
|[0033](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0033-pin-the-reviewed-apk-build-for-supervised-tasks.md)|done|Pin the reviewed APK build for Supervised tasks|
|[0034](https://github.com/HaidaDaniel/release-watcher/blob/f6c85a1/.tasks/0034-document-supervised-apk-handoff-for-release-watcher.md)|todo|Document supervised APK handoff for release-watcher|

## translator-agent

657 карточек. blocked 7, canceled 88, done 559, todo 3. В таблице релевантный срез и все незакрытые.

|ID|Срез|Фактическая задача|
|---|---|---|
|[0069](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0069-book-library-add-book-multi-project-registration.md)|canceled|Book library / Add Book / multi-project registration|
|[0074](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0074-novel-library-automatic-discovery-and-book-selection.md)|done|Novel Library automatic discovery and book selection|
|[0075](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0075-reconcile-product-architecture-and-bounded-roadmap.md)|done|Reconcile product architecture and bounded roadmap|
|[0076](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0076-connections-and-execution-profiles.md)|blocked|Connections and Execution Profiles|
|[0078](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0078-mcp-v2-service-workflow-surface.md)|blocked|MCP v2 Service Workflow Surface|
|[0080](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0080-provider-neutral-source-import-layer.md)|done|Provider Neutral Source Import Layer|
|[0084](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0084-multilingual-language-pair-architecture.md)|canceled|Multilingual Language Pair Architecture|
|[0086](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0086-narou-downloader-adapter-and-companion-source-contract.md)|done|Narou downloader invocation and companion completion contract|
|[0087](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0087-correct-product-roadmap-dependencies-and-novel-library-cli-contract.md)|done|Correct product roadmap dependencies and Novel Library CLI contract|
|[0111](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0111-clean-mcp-v2-service-workflow-revalidation.md)|blocked|Clean MCP v2 service workflow revalidation|
|[0131](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0131-audit-implemented-fixes-and-revalidate-the-current-mcp-workflow.md)|blocked|Audit implemented fixes and revalidate the current MCP workflow|
|[0151](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0151-add-terminal-search-and-a-source-library-view.md)|done|Add terminal search and a source Library view|
|[0154](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0154-shared-library-remaining-launch-operation.md)|canceled|Add one shared operation for remaining Library coverage|
|[0376](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0376-obtain-and-adjudicate-real-japanese-russian-human-reference-for-24-loci.md)|todo|Obtain and adjudicate real Japanese Russian human reference for 24 loci|
|[0421](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0421-migrate-retained-benchmark-storage-and-review-superseded-refs-after-hy4-closes.md)|blocked|Migrate retained benchmark storage and review superseded refs after HY4 closes|
|[0544](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0544-register-existing-external-translations-in-the-canonical-novel-library.md)|done|Register existing external translations in the canonical Novel Library|
|[0553](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0553-fix-cli-run-resolution-for-library-selected-books.md)|done|Fix CLI run resolution for library-selected books|
|[0554](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0554-allow-explicit-latin-acronyms-in-dg-mixed-script-validation.md)|done|Allow explicit Latin acronyms in DG mixed-script validation|
|[0555](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0555-upgrade-agenticprojectkit-to-v063.md)|done|Upgrade AgenticProjectKit to v0.6.3|
|[0556](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0556-accept-canonical-nnnntxt-completion-filenames.md)|done|Accept canonical NNNN.txt completion filenames|
|[0594](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0594-chapter-29-glossary-guided-recovery.md)|blocked|Chapter-29 glossary root cause and glossary-guided recovery|
|[0596](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0596-targeted-glossary-recovery-contract.md)|todo|Targeted, operator-gated glossary recovery for persistent source-script leaks|
|[0611](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/archive/0611-consolidate-repository-qualify-manuke-fps-source-and-add-universal-source-prefli.md)|done|Consolidate repository, qualify Manuke FPS source and add universal source preflight|
|[0701](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0701-support-opencode-2-cli-for-explicit-local-dg-runners-alongside-opencode-1.md)|todo|Support OpenCode 2 CLI for explicit local DG runners alongside OpenCode 1|
|[0720](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0720-keep-dg-short-names-intact-with-japanese-honorifics.md)|done|Keep DG short names intact with Japanese honorifics|
|[0721](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0721-audit-dg-meaning-and-capitalization-on-31-completed-chapters.md)|done|Audit DG meaning and capitalization on 31 completed chapters|
|[0722](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0722-test-glossary-repeat-penalty-and-d0-translation-fixes-on-local-qwen.md)|done|Test glossary repeat penalty and D0 translation fixes on local Qwen|
|[0723](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0723-compare-five-glossary-samplers-and-independently-test-selective-d0-semantic-chec.md)|done|Compare five glossary samplers and independently test selective D0 semantic checks|
|[0724](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0724-protect-legacy-dg-identities-and-prefer-exact-honorific-targets-after-0720.md)|blocked|Protect legacy DG identities and prefer exact honorific targets after 0720|
|[0725](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0725-retire-paused-arafo-dg-and-compare-qwen-glossary-and-translation-choices.md)|done|Retire paused Arafo DG and compare Qwen glossary and translation choices|
|[0726](https://github.com/HaidaDaniel/translator-agent/blob/766b77e1/.tasks/0726-qualify-an-isolated-dg-glossary-profile-and-source-aligned-d0-and-dg-corrections.md)|done|Qualify an isolated DG glossary profile and source-aligned D0 and DG corrections|

Дельта TA в рабочей master относительно origin — 0727 и 0728 закрыты локально, 0729 создана и затем занята вне опубликованного среза. У RW отдельный claim 0034. Ссылки на старые номера из proposal не являются зависимостями.
