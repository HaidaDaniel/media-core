# Implementation plan and requirement coverage

The inventory covers implementation tasks from 0005 onward, including follow-up fixes and tooling. No task here authorizes production deployment.

Task Markdown defines context, editable paths, steps, invariants, acceptance, negative cases, focused verification and review questions. Each task records its own evidence against JSON verification entries. Use the [pinned local APK build](engineering/apk-tooling.md#pinned-version) and the [file ownership rules](task-system.md).

The [handoff for 0195–0244](engineering/agent-work-plan.md) groups work by
dependency and risk. It includes the existing reader prerequisites, opt-in
policies and the distinction between deployment preparation and activation.

## Task inventory and explicit dependency summary

Each row lists direct dependencies; numbering is not execution order (0049 is an early M1 task). The Initial state column records the state at registration, not the current lifecycle state; owners and evidence are managed by APK.

| Task | Title | Depends on | Risk | Milestone | Initial state |
| --- | --- | --- | --- | --- | --- |
| [0005](../.tasks/0005-bootstrap-go-executable-and-build-identity.md) | Bootstrap Go executable and build identity | 0004 | low | M1 | todo |
| [0006](../.tasks/0006-resolve-explicit-configuration-and-local-state-paths.md) | Resolve explicit configuration and local state paths | 0005 | medium | M1 | todo |
| [0007](../.tasks/0007-freeze-typed-application-dtos-errors-and-contract-fixtures.md) | Freeze typed application DTOs errors and contract fixtures | 0005 | medium | M1 | todo |
| [0008](../.tasks/0008-open-sqlite-with-bounded-connections-and-maintenance-locks.md) | Open SQLite with bounded connections and maintenance locks | 0006 | high | M1 | todo |
| [0009](../.tasks/0009-run-embedded-transactional-migrations-under-exclusive-maintenance.md) | Run embedded transactional migrations under exclusive maintenance | 0008, 0007 | high | M1 | todo |
| [0010](../.tasks/0010-persist-works-and-sourced-multilingual-titles.md) | Persist works and sourced multilingual titles | 0009, 0007 | medium | M1 | todo |
| [0011](../.tasks/0011-persist-edition-lines-and-sourced-publication-observations.md) | Persist edition lines and sourced publication observations | 0010 | medium | M1 | todo |
| [0012](../.tasks/0012-create-library-entries-with-explicit-duplicate-resolution.md) | Create library entries with explicit duplicate resolution | 0011, 0007 | high | M1 | todo |
| [0013](../.tasks/0013-search-and-retrieve-the-persistent-library-through-cli.md) | Search and retrieve the persistent library through CLI | 0012 | medium | M1 | todo |
| [0014](../.tasks/0014-record-personal-consumption-status-with-recoverable-history.md) | Record personal consumption status with recoverable history | 0013 | medium | M1 | todo |
| [0015](../.tasks/0015-record-edition-progress-by-unit-with-correction-history.md) | Record edition progress by unit with correction history | 0012, 0014 | medium | M1 | todo |
| [0016](../.tasks/0016-store-intentions-and-simple-audited-tag-assignments.md) | Store intentions and simple audited tag assignments | 0013, 0014, 0015 | medium | M4 | todo |
| [0017](../.tasks/0017-add-plain-text-notes-with-immutable-revisions.md) | Add plain-text notes with immutable revisions | 0012, 0016 | medium | M4 | todo |
| [0018](../.tasks/0018-add-rating-observations-and-rating-search-filters.md) | Add rating observations and rating search filters | 0013, 0017 | medium | M4 | todo |
| [0019](../.tasks/0019-attach-multiple-sourced-external-references-safely.md) | Attach multiple sourced external references safely | 0012, 0018 | medium | M4 | todo |
| [0020](../.tasks/0020-validate-explicit-relation-graph-and-original-source-claims.md) | Validate explicit relation graph and original-source claims | 0011, 0012, 0019 | high | M4 | todo |
| [0021](../.tasks/0021-project-recent-personal-activity-and-complete-history-queries.md) | Project recent personal activity and complete history queries | 0014, 0015, 0016, 0017, 0018, 0019, 0020 | medium | M4 | todo |
| [0022](../.tasks/0022-create-consistent-sqlite-snapshot-backups-with-manifests.md) | Create consistent SQLite snapshot backups with manifests | 0009, 0015, 0012 | high | M1 | todo |
| [0023](../.tasks/0023-restore-validated-backups-under-exclusive-maintenance.md) | Restore validated backups under exclusive maintenance | 0022 | high | M1 | todo |
| [0024](../.tasks/0024-secure-http-lifecycle-and-single-owner-session-boundary.md) | Secure HTTP lifecycle and single-owner session boundary | 0006, 0007, 0009 | high | M2 | todo |
| [0025](../.tasks/0025-expose-catalog-search-and-detail-http-reads.md) | Expose catalog search and detail HTTP reads | 0024, 0013 | medium | M2 | todo |
| [0026](../.tasks/0026-expose-quick-add-and-catalog-correction-http-writes.md) | Expose quick-add and catalog correction HTTP writes | 0024, 0012, 0013 | medium | M2 | todo |
| [0027](../.tasks/0027-expose-progress-consumption-and-history-http-routes.md) | Expose progress consumption and history HTTP routes | 0024, 0014, 0015 | medium | M2 | todo |
| [0028](../.tasks/0028-expose-personal-annotation-http-adapter-group.md) | Expose personal annotation HTTP adapter group | 0024, 0016, 0017, 0018, 0019 | medium | M4 | todo |
| [0029](../.tasks/0029-expose-relation-origin-and-recent-activity-http-reads-and-writes.md) | Expose relation origin and recent-activity HTTP reads and writes | 0024, 0020, 0021 | medium | M4 | todo |
| [0030](../.tasks/0030-bootstrap-react-shell-typed-api-client-and-login.md) | Bootstrap React shell typed API client and login | 0007, 0024 | medium | M2 | todo |
| [0031](../.tasks/0031-build-library-list-search-filters-and-counts.md) | Build library list search filters and counts | 0030, 0025, 0014 | medium | M2 | todo |
| [0032](../.tasks/0032-build-manual-quick-add-and-duplicate-choice-screen.md) | Build manual quick-add and duplicate choice screen | 0030, 0026 | medium | M2 | todo |
| [0033](../.tasks/0033-build-work-details-and-explicit-related-media-navigation.md) | Build work details and explicit related-media navigation | 0030, 0025, 0029, 0028 | medium | M4 | todo |
| [0034](../.tasks/0034-build-edition-details-with-progress-status-and-history-controls.md) | Build edition details with progress status and history controls | 0030, 0025, 0026, 0027 | medium | M2 | todo |
| [0035](../.tasks/0035-build-edition-personal-panels-for-notes-ratings-intentions-and-sources.md) | Build edition personal panels for notes ratings intentions and sources | 0034, 0028, 0031 | medium | M4 | todo |
| [0036](../.tasks/0036-build-recent-activity-and-history-screen.md) | Build recent-activity and history screen | 0030, 0029 | low | M4 | todo |
| [0037](../.tasks/0037-bootstrap-mcp-stdio-and-shared-service-adapter-boundary.md) | Bootstrap MCP stdio and shared-service adapter boundary | 0005, 0006, 0007, 0009 | medium | M3 | todo |
| [0038](../.tasks/0038-expose-typed-mcp-search-and-catalog-read-tools.md) | Expose typed MCP search and catalog read tools | 0037, 0013 | medium | M3 | todo |
| [0039](../.tasks/0039-expose-typed-mcp-addition-and-catalog-correction-tools.md) | Expose typed MCP addition and catalog correction tools | 0037, 0012, 0013 | medium | M3 | todo |
| [0040](../.tasks/0040-expose-typed-mcp-progress-status-and-history-tools.md) | Expose typed MCP progress status and history tools | 0037, 0014, 0015 | medium | M3 | todo |
| [0041](../.tasks/0041-expose-mcp-personal-annotations-and-confirmed-relation-tools.md) | Expose MCP personal annotations and confirmed relation tools | 0037, 0016, 0017, 0018, 0019, 0020, 0021 | medium | M4 | todo |
| [0042](../.tasks/0042-stage-immutable-release-watcher-events-idempotently.md) | Stage immutable Release Watcher events idempotently | 0009, 0012, 0020 | high | M5 | todo |
| [0043](../.tasks/0043-bind-imported-releases-and-expose-release-history-across-interfaces.md) | Bind imported releases and expose release history across interfaces | 0042, 0019, 0021, 0024, 0037, 0036, 0033 | high | M5 | todo |
| [0044](../.tasks/0044-verify-multi-process-concurrency-and-migration-integrity.md) | Verify multi-process concurrency and migration integrity | 0012, 0015, 0023, 0037, 0043 | high | M5 | todo |
| [0045](../.tasks/0045-verify-anime-source-and-duplicate-workflows-through-web-and-mcp.md) | Verify anime-source and duplicate workflows through Web and MCP | 0031, 0032, 0033, 0034, 0035, 0038, 0039, 0040, 0041 | medium | M5 | todo |
| [0046](../.tasks/0046-verify-progress-and-negative-impression-history-through-both-interfaces.md) | Verify progress and negative-impression history through both interfaces | 0034, 0035, 0036, 0038, 0039, 0040, 0041, 0045 | medium | M5 | todo |
| [0047](../.tasks/0047-embed-web-assets-and-verify-complete-deployable-backup-round-trip.md) | Embed Web assets and verify complete deployable backup round trip | 0023, 0024, 0033, 0035, 0036, 0041, 0043, 0044, 0045, 0046, 0049 | high | M5 | todo |
| [0048](../.tasks/0048-document-hermes-connections-and-smoke-stdio-ssh-framing.md) | MCP connectivity for any agent: stdio and Streamable HTTP, documented and smoked | 0038, 0039, 0040, 0041, 0047 | high | M5 | todo |
| [0049](../.tasks/0049-provide-readable-library-export-and-read-only-doctor.md) | Provide readable library export and read-only doctor | 0013, 0015 | medium | M1 | todo |
| [0050](../.tasks/0050-exclude-playwright-e2e-specs-from-the-vitest-run.md) | Exclude Playwright e2e specs from the Vitest run | 0045 | low | M5 | todo |
| [0051](../.tasks/0051-restore-generated-agent-instruction-freshness.md) | Restore generated agent instruction freshness | 0063 | low | M5 | todo |
| [0052](../.tasks/0052-replace-the-frozen-planning-check-with-implementation-state-checks.md) | Replace the frozen planning check with implementation-state checks | none | medium | M5 | todo |
| [0053](../.tasks/0053-reserve-the-idempotency-key-on-identity-match-no-ops.md) | Reserve the idempotency key on identity-match no-ops | 0012 | high | M5 | todo |
| [0054](../.tasks/0054-bound-progress-decimal-parsing-against-int64-overflow.md) | Bound progress decimal parsing against int64 overflow | 0015 | high | M5 | todo |
| [0055](../.tasks/0055-verify-the-full-migration-ledger-in-checkschema.md) | Verify the full migration ledger in CheckSchema | 0009, 0023 | high | M5 | todo |
| [0056](../.tasks/0056-configure-origin-protection-for-streamable-http-mcp.md) | Configure Origin protection for Streamable HTTP MCP | 0048 | medium | M5 | todo |
| [0057](../.tasks/0057-stop-echoing-raw-internal-errors-to-clients.md) | Stop echoing raw internal errors to clients | 0024, 0037 | medium | M5 | todo |
| [0058](../.tasks/0058-make-the-release-manifest-and-cross-build-report-truthful.md) | Make the release manifest and cross-build report truthful | 0047 | medium | M5 | todo |
| [0059](../.tasks/0059-verify-restore-paths-before-creating-directories.md) | Verify restore paths before creating directories | 0023 | medium | M5 | todo |
| [0060](../.tasks/0060-freeze-the-quickadd-retry-payload-with-its-request-id.md) | Freeze the QuickAdd retry payload with its request id | 0050, 0032 | medium | M5 | todo |
| [0061](../.tasks/0061-align-graceful-shutdown-error-semantics.md) | Align graceful-shutdown error semantics | 0024, 0048 | low | M5 | todo |
| [0062](../.tasks/0062-refresh-cli-usage-text-and-doctor-capability-detection.md) | Refresh CLI usage text and doctor capability detection | 0049 | low | M5 | todo |
| [0063](../.tasks/0063-refresh-stale-product-and-progress-documentation.md) | Refresh stale product and progress documentation | 0050, 0052, 0053, 0054, 0055, 0056, 0057, 0058, 0059, 0060, 0061, 0062 | medium | M5 | todo |
| [0064](../.tasks/0064-preserve-uncheckpointed-wal-data-on-interrupted-restore.md) | Preserve uncheckpointed WAL data on interrupted restore | 0023, 0059 | high | M5 | todo |
| [0065](../.tasks/0065-prevent-late-session-inspection-from-clearing-the-csrf-token.md) | Prevent late session inspection from clearing the CSRF token | 0030, 0050 | medium | M5 | todo |
| [0066](../.tasks/0066-make-the-release-gate-verify-real-artifacts-and-manifest-json.md) | Make the release gate verify real artifacts and manifest.json | 0047, 0058 | medium | M5 | todo |
| [0067](../.tasks/0067-prepare-ci-hardened-service-units-and-a-backup-runbook.md) | Prepare CI, hardened service units and a backup runbook | 0047, 0058, 0066 | high | M5 | todo |
| [0068](../.tasks/0068-reconcile-operator-documentation-with-the-implemented-cli.md) | Reconcile operator documentation with the implemented CLI | 0064, 0065, 0066, 0067 | medium | M5 | todo |
| [0069](../.tasks/0069-disambiguate-the-playwright-note-text-assertion.md) | Disambiguate the Playwright note-text assertion | 0046, 0067 | medium | M5 | todo |
| [0070](../.tasks/0070-make-the-backup-unit-independent-of-path.md) | Make the backup unit independent of PATH | 0067 | high | M5 | todo |
| [0071](../.tasks/0071-add-safe-backup-retention-with-dry-run.md) | Add safe backup retention with dry-run | 0067, 0070 | high | M5 | todo |
| [0072](../.tasks/0072-verify-staged-assets-recursively-in-the-release-manifest-gate.md) | Verify staged assets recursively in the release manifest gate | 0066 | medium | M5 | todo |
| [0073](../.tasks/0073-fsync-the-staged-database-before-restore-publication.md) | Fsync the staged database before restore publication | 0064 | high | M5 | todo |
| [0074](../.tasks/0074-serialize-backup-archive-publication-by-name.md) | Serialize backup archive publication by name | 0022 | high | M5 | todo |
| [0075](../.tasks/0075-advance-session-generation-before-awaiting-login-or-logout.md) | Advance session generation before awaiting login or logout | 0065 | medium | M5 | todo |

| [0076](../.tasks/0076-isolate-systemd-unit-verification-from-the-runner.md) | Isolate systemd unit verification from the runner | 0070 | medium | M5 | todo |

| [0077](../.tasks/0077-trusted-lan-local-dns-access-and-deployment-readiness.md) | Trusted LAN, local DNS access and deployment readiness | none | high | M5 | todo |

| [0078](../.tasks/0078-publish-verified-linux-release-assets-from-version-tags.md) | Publish verified Linux release assets from version tags | none | high | M5 | todo |

| [0079](../.tasks/0079-dark-first-media-library-ui-and-provider-based-cover-discovery.md) | Dark-first media library UI and provider-based cover discovery | none | high | M5 | todo |

| [0080](../.tasks/0080-remediate-artwork-cache-pagination-backup-matching-and-request-boundary-defects.md) | Remediate artwork cache pagination backup matching and request-boundary defects | 0079 | high | M5 | todo |

| [0081](../.tasks/0081-upgrade-agenticprojectkit-to-v062.md) | Upgrade AgenticProjectKit to v0.6.2 | none | medium | M5 | todo |

| [0082](../.tasks/0082-fix-planning-contract-for-the-apk-upgrade-task.md) | Fix planning contract for the APK upgrade task | 0081 | low | M5 | todo |

| [0083](../.tasks/0083-upgrade-agenticprojectkit-to-v063.md) | Upgrade AgenticProjectKit to v0.6.3 | none | medium | M5 | todo |

| [0084](../.tasks/0084-build-immutable-source-revision-store-and-library-root.md) | Build immutable source revision store and library root | 0083 | high | M1 | todo |

| [0085](../.tasks/0085-expose-authenticated-library-api-and-translation-versions.md) | Expose authenticated Library API and translation versions | 0084 | high | M1 | todo |

| [0086](../.tasks/0086-register-library-content-tables-in-the-export-registry.md) | Register library content tables in the export registry | 0084 | medium | M1 | todo |

| [0087](../.tasks/0087-implement-typed-narou-acquisition-engine-and-bounded-result-transport.md) | Implement typed Narou acquisition engine and bounded result transport | 0085 | high | M3 | todo |

| [0088](../.tasks/0088-integrate-release-watcher-events-with-acquisition-reconciliation.md) | Integrate Release Watcher events with acquisition reconciliation | 0087 | high | M3 | todo |

| [0089](../.tasks/0089-correct-0085-documentation-and-finalize-manifest-race.md) | Correct 0085 documentation and finalize manifest race | 0085 | medium | M1 | todo |

| [0090](../.tasks/0090-upgrade-agenticprojectkit-to-v064.md) | Upgrade AgenticProjectKit to v0.6.4 | none | medium | M5 | todo |

| [0091](../.tasks/0091-remediate-m3-residual-risks.md) | Remediate M3 residual risks and reconcile contracts | 0090 | medium | M3 | todo |

| [0092](../.tasks/0092-add-bounded-acquire-tick-command.md) | Add bounded non-resident acquire tick command and opt-in systemd units | 0091 | high | M3 | todo |

| [0093](../.tasks/0093-package-downloader-locally.md) | Package maintained Narou downloader locally with reproducible artifacts | 0091 | medium | M3 | todo |

| [0094](../.tasks/0094-build-local-integration-harness.md) | Build isolated local cross-repository integration harness | 0091 | high | M6 | todo |

| [0095](../.tasks/0095-implement-manual-library-import-backend.md) | Implement manual library inbox import backend | 0091 | high | M5 | todo |

| [0096](../.tasks/0096-build-browser-library-ui.md) | Build browser-session library read adapters and M5 UI screens | 0095 | high | M5 | todo |

| [0097](../.tasks/0097-upgrade-agenticprojectkit-to-v066.md) | Upgrade AgenticProjectKit to v0.6.6 | none | medium | M5 | todo |

| [0098](../.tasks/0098-fix-confirmed-m3-residual-runtime-defects.md) | Fix confirmed M3 residual runtime defects | none | high | M3 | todo |

| [0099](../.tasks/0099-extend-manual-import-to-external-editions-and-translations.md) | Extend manual import to external editions and translations | 0098 | high | M5 | todo |

| [0100](../.tasks/0100-review-and-fix-the-browser-library-content-ui.md) | Review and fix the browser library content UI | 0099 | medium | M5 | todo |

| [0101](../.tasks/0101-qualify-multi-process-unified-library-integration.md) | Qualify multi-process unified library integration | 0098, 0099 | high | M6 | todo |

| [0102](../.tasks/0102-prepare-deployment-qualification-and-nas-migration-runbook.md) | Prepare deployment qualification and NAS migration runbook | 0101 | medium | M7 | todo |

| [0103](../.tasks/0103-fix-production-machine-library-api-routing.md) | Fix production Machine Library API route registration | 0101, 0102 | high | M6 | todo |

| [0104](../.tasks/0104-fix-import-test-seed-ordering-flake.md) | Fix order-dependent seed flake in import duplicate test | 0103 | low | M5 | todo |

| [0105](../.tasks/0105-split-ci-go-checks-and-surface-failures.md) | Split CI Go checks and surface test failures | 0104 | low | M6 | todo |

| [0106](../.tasks/0106-fix-rating-test-recorded-at-ordering-flake.md) | Fix rating test recorded_at ordering flake | 0105 | low | M4 | todo |
| [0107](../.tasks/0107-pin-the-reviewed-apk-build-for-supervised-tasks.md) | Pin the reviewed APK build for Supervised tasks | 0106 | low | M4 | todo |
| [0108](../.tasks/0108-separate-supervised-edits-from-apk-lifecycle-files.md) | Separate supervised edits from APK lifecycle files | 0107 | low | M4 | todo |
| [0109](../.tasks/0109-document-supervised-apk-handoff-for-media-core.md) | Document supervised APK handoff for media-core | 0108 | low | M4 | todo |
| [0110](../.tasks/0110-document-supervised-completion-for-media-core.md) | Document supervised completion for media-core | 0109 | low | M4 | todo |
| [0111](../.tasks/0111-inventory-the-running-nas-and-safe-volume-read-only.md) | Inventory the running NAS and Safe volume read only | 0102 | high | W1 | todo |
| [0112](../.tasks/0112-record-scoped-decisions-for-reader-and-translation-requests.md) | Record scoped decisions for reader and translation requests | 0103 | medium | W1 | todo |
| [0113](../.tasks/0113-unify-service-paths-and-refuse-an-absent-library-mount.md) | Unify service paths and refuse an absent library mount | 0102 | high | W1 | todo |
| [0114](../.tasks/0114-capture-a-coherent-library-root-beside-the-database-archive.md) | Capture a coherent library root beside the database archive | 0086 | high | W1 | todo |
| [0115](../.tasks/0115-verify-paired-recovery-on-a-completely-empty-destination.md) | Verify paired recovery on a completely empty destination | 0114 | high | W1 | todo |
| [0116](../.tasks/0116-prove-rollback-before-updating-the-existing-nas-library.md) | Prove rollback before updating the existing NAS library | 0111, 0115 | critical | W1 | todo |
| [0117](../.tasks/0117-stage-safe-storage-and-validate-the-installed-catalog-rollout.md) | Stage Safe storage and validate the installed catalog rollout | 0116, 0113, 0181 | critical | W1 | todo |
| [0118](../.tasks/0118-enforce-source-permission-at-the-acquisition-boundary.md) | Enforce source permission at the acquisition boundary | 0098 | high | W1 | todo |
| [0119](../.tasks/0119-respect-manual-policy-and-a-single-acquisition-budget-per-tick.md) | Respect manual policy and a single acquisition budget per tick | 0092, 0118 | high | W1 | todo |
| [0120](../.tasks/0120-keep-stable-chapter-keys-and-snapshot-order-alongside-integer-aliases.md) | Keep stable chapter keys and snapshot order alongside integer aliases | 0084, 0112 | high | W1 | todo |
| [0121](../.tasks/0121-freeze-watcher-inventory-and-replay-consumer-examples.md) | Freeze watcher inventory and replay consumer examples | 0088 | medium | W1 | todo |
| [0122](../.tasks/0122-persist-explicit-watch-ownership-and-observation-checkpoints.md) | Persist explicit watch ownership and observation checkpoints | 0121 | high | W1 | todo |
| [0123](../.tasks/0123-connect-media-core-to-the-existing-watcher-mcp-tools.md) | Connect Media Core to the existing watcher MCP tools | 0121 | high | W1 | todo |
| [0124](../.tasks/0124-bind-an-approved-url-or-existing-watch-through-browser-services.md) | Bind an approved URL or existing watch through browser services | 0122, 0123 | high | W1 | todo |
| [0125](../.tasks/0125-expose-bounded-check-now-and-honest-scan-diagnostics.md) | Expose bounded check now and honest scan diagnostics | 0124, 0128 | medium | W1 | todo |
| [0126](../.tasks/0126-reconcile-a-silent-inventory-without-assuming-one-through-count.md) | Reconcile a silent inventory without assuming one through count | 0122, 0123 | high | W1 | todo |
| [0127](../.tasks/0127-resume-both-event-projections-after-cursor-loss-or-disconnect.md) | Resume both event projections after cursor loss or disconnect | 0126, 0119 | high | W1 | todo |
| [0128](../.tasks/0128-add-and-manage-a-supported-source-from-work-details.md) | Add and manage a supported source from work details | 0124 | medium | W1 | todo |
| [0129](../.tasks/0129-request-sparse-downloads-and-recover-a-failed-job-by-identity.md) | Request sparse downloads and recover a failed job by identity | 0126, 0119, 0118 | high | W1 | todo |
| [0130](../.tasks/0130-show-inventory-differences-and-download-history-in-content.md) | Show inventory differences and download history in Content | 0129, 0128 | medium | W1 | todo |
| [0131](../.tasks/0131-preserve-producer-identity-and-paginate-release-history.md) | Preserve producer identity and paginate release history | 0043 | medium | W1 | todo |
| [0132](../.tasks/0132-bind-inbox-confirmation-to-the-previewed-file-and-edition.md) | Bind inbox confirmation to the previewed file and edition | 0099 | medium | W1 | todo |
| [0133](../.tasks/0133-qualify-the-first-watch-and-acquisition-through-the-real-ui.md) | Qualify the first watch and acquisition through the real UI | 0130, 0127 | high | W1 | todo |
| [0134](../.tasks/0134-verify-downloader-provenance-and-permitted-source-access.md) | Verify downloader provenance and permitted source access | 0111 | high | W1 | todo |
| [0135](../.tasks/0135-activate-the-qualified-acquisition-path-on-the-existing-nas.md) | Activate the qualified acquisition path on the existing NAS | 0117, 0134, 0133, 0161 | critical | W1 | todo |
| [0136](../.tasks/0136-freeze-translation-exchange-v1-with-offline-fixtures.md) | Freeze translation exchange v1 with offline fixtures | 0103 | medium | W2-B | todo |
| [0137](../.tasks/0137-fence-chapter-writes-and-finalization-against-source-changes.md) | Fence chapter writes and finalization against source changes | 0089 | high | W2-A | todo |
| [0138](../.tasks/0138-select-an-immutable-readable-translation-per-verified-chapter.md) | Select an immutable readable translation per verified chapter | 0137, 0112 | high | W2-A | todo |
| [0139](../.tasks/0139-retain-distinct-external-translations-and-manual-revisions.md) | Retain distinct external translations and manual revisions | 0138 | high | W2-A | todo |
| [0140](../.tasks/0140-store-bounded-translation-requests-and-fenced-execution-attempts.md) | Store bounded translation requests and fenced execution attempts | 0112, 0136 | high | W2-A | todo |
| [0141](../.tasks/0141-serve-assigned-immutable-inputs-to-a-scoped-worker.md) | Serve assigned immutable inputs to a scoped worker | 0140 | high | W2-A | todo |
| [0142](../.tasks/0142-accept-attributed-chapter-results-with-repeatable-receipts.md) | Accept attributed chapter results with repeatable receipts | 0141, 0137 | high | W2-A | todo |
| [0143](../.tasks/0143-reconcile-monotone-worker-progress-and-interruption-states.md) | Reconcile monotone worker progress and interruption states | 0141 | high | W2-A | todo |
| [0144](../.tasks/0144-expose-profile-choice-and-sparse-requests-to-browser-sessions.md) | Expose profile choice and sparse requests to browser sessions | 0140, 0138, 0143 | medium | W2-A | todo |
| [0145](../.tasks/0145-review-and-publish-attributed-selections-through-a-session.md) | Review and publish attributed selections through a session | 0138, 0142 | high | W2-A | todo |
| [0146](../.tasks/0146-choose-profile-and-chapters-and-follow-a-request-in-content.md) | Choose profile and chapters and follow a request in Content | 0144 | medium | W2-A | todo |
| [0147](../.tasks/0147-present-quality-and-publish-a-selected-translation-version.md) | Present quality and publish a selected translation version | 0145, 0146, 0143 | medium | W2-A | todo |
| [0148](../.tasks/0148-recover-interrupted-requests-and-preserve-manual-changes-in-ui.md) | Recover interrupted requests and preserve manual changes in UI | 0147, 0139 | medium | W2-A | todo |
| [0149](../.tasks/0149-prove-a-complete-browser-round-trip-with-a-fixture-worker.md) | Prove a complete browser round trip with a fixture worker | 0147 | high | W2-B | todo |
| [0150](../.tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md) | Require the real Translator adapter with loopback inference | 0149 | high | W2-E | todo |
| [0151](../.tasks/0151-qualify-one-authorized-real-translation-and-publication.md) | Qualify one authorized real translation and publication | 0150, 0117, 0180 | critical | W2-E | todo |
| [0152](../.tasks/0152-persist-one-effective-automation-policy-per-source-and-edition.md) | Persist one effective automation policy per source and edition | 0119, 0140 | high | W3 | todo |
| [0153](../.tasks/0153-compute-bounded-readable-windows-from-ordered-keys.md) | Compute bounded readable windows from ordered keys | 0120, 0138 | medium | W3 | todo |
| [0154](../.tasks/0154-reconcile-download-and-translation-demand-in-bounded-ticks.md) | Reconcile download and translation demand in bounded ticks | 0152, 0153, 0127, 0129, 0164 | high | W3 | todo |
| [0155](../.tasks/0155-bound-retries-and-share-capacity-across-active-books.md) | Bound retries and share capacity across active books | 0154, 0143 | high | W3 | todo |
| [0156](../.tasks/0156-reconcile-publication-after-source-changes-without-replacing-edits.md) | Reconcile publication after source changes without replacing edits | 0152, 0145, 0139, 0120 | high | W3 | todo |
| [0157](../.tasks/0157-expose-effective-policy-preview-and-automation-activity.md) | Expose effective policy preview and automation activity | 0154, 0156, 0155 | medium | W3 | todo |
| [0158](../.tasks/0158-configure-automation-and-resolve-blocked-chapters-in-activity.md) | Configure automation and resolve blocked chapters in Activity | 0157, 0130, 0148, 0131 | medium | W3 | todo |
| [0159](../.tasks/0159-qualify-unattended-replenishment-across-restart-with-no-inference.md) | Qualify unattended replenishment across restart with no inference | 0158, 0149 | high | W3 | todo |
| [0160](../.tasks/0160-expose-verified-original-chapters-and-a-paged-browser-toc.md) | Expose verified original chapters and a paged browser TOC | 0112, 0103 | medium | W4 | todo |
| [0161](../.tasks/0161-read-originals-in-a-mobile-first-routed-view.md) | Read originals in a mobile first routed view | 0160 | medium | W4 | todo |
| [0162](../.tasks/0162-resolve-readable-translations-without-exposing-drafts.md) | Resolve readable translations without exposing drafts | 0160, 0138 | medium | W4 | todo |
| [0163](../.tasks/0163-open-a-published-translation-and-switch-readable-versions.md) | Open a published translation and switch readable versions | 0162, 0161 | medium | W4 | todo |
| [0164](../.tasks/0164-persist-a-revisioned-reading-anchor-across-devices.md) | Persist a revisioned reading anchor across devices | 0120, 0160 | high | W4 | todo |
| [0165](../.tasks/0165-continue-reading-on-a-second-device-after-a-closed-session.md) | Continue reading on a second device after a closed session | 0164, 0163 | medium | W4 | todo |
| [0166](../.tasks/0166-make-reading-typography-and-themes-accessible.md) | Make reading typography and themes accessible | 0161 | medium | W4 | todo |
| [0167](../.tasks/0167-bookmark-a-versioned-passage-without-changing-progress.md) | Bookmark a versioned passage without changing progress | 0165 | medium | W4 | todo |
| [0168](../.tasks/0168-export-a-verified-selection-as-epub-or-plain-text.md) | Export a verified selection as EPUB or plain text | 0162 | medium | W4 | todo |
| [0169](../.tasks/0169-offer-book-exports-and-targeted-retranslation-from-reader.md) | Offer book exports and targeted retranslation from Reader | 0168, 0163, 0148 | medium | W4 | todo |
| [0170](../.tasks/0170-compare-two-published-versions-in-a-wide-reader.md) | Compare two published versions in a wide reader | 0163 | low | W4 | todo |
| [0171](../.tasks/0171-verify-mobile-continuation-and-large-books-with-isolated-browsers.md) | Verify mobile continuation and large books with isolated browsers | 0165, 0166 | medium | W4 | todo |
| [0172](../.tasks/0172-expose-read-only-readiness-and-redacted-operational-status.md) | Expose read only readiness and redacted operational status | 0113, 0157 | medium | W5 | todo |
| [0173](../.tasks/0173-witness-the-first-real-book-in-the-installed-mobile-reader.md) | Witness the first real book in the installed mobile reader | 0151, 0163, 0135 | critical | W5 | todo |
| [0174](../.tasks/0174-rehearse-upgrades-and-restore-the-integrated-nas-installation.md) | Rehearse upgrades and restore the integrated NAS installation | 0172, 0159, 0171, 0117, 0180 | critical | W5 | todo |
| [0175](../.tasks/0175-witness-stage-a-on-three-to-five-permitted-chapters.md) | Witness stage A on three to five permitted chapters | 0173, 0174, 0125, 0134 | critical | W5 | todo |
| [0176](../.tasks/0176-witness-stage-b-restart-and-replay-on-ten-chapters.md) | Witness stage B restart and replay on ten chapters | 0175 | critical | W5 | todo |
| [0177](../.tasks/0177-measure-sustained-acquisition-and-translation-on-fifty-chapters.md) | Measure sustained acquisition and translation on fifty chapters | 0176 | critical | W5 | todo |
| [0178](../.tasks/0178-prove-daily-reading-and-replenishment-on-a-hundred-or-more-chapters.md) | Prove daily reading and replenishment on a hundred or more chapters | 0177 | critical | W5 | todo |
| [0179](../.tasks/0179-record-operator-disposition-and-daily-maintenance-procedure.md) | Record operator disposition and daily maintenance procedure | 0178 | high | W5 | todo |
| [0180](../.tasks/0180-install-the-verified-reader-and-exchange-with-dispatch-disabled.md) | Install the verified reader and exchange with dispatch disabled | 0150, 0163, 0117 | critical | W2-E | todo |
| [0181](../.tasks/0181-fail-closed-on-changed-storage-identity-in-every-content-writer.md) | Fail closed on changed storage identity in every content writer | 0113, 0114 | high | W1 | todo |
| [0182](../.tasks/0182-choose-a-staged-book-and-edition-without-entering-internal-ids.md) | Choose a staged book and edition without entering internal IDs | 0132, 0128 | medium | W1 | todo |
| [0183](../.tasks/0183-stabilize-download-history-refresh-after-a-retry.md) | Stabilize download history refresh after a retry | 0130 | low | W1 | todo |
| [0184](../.tasks/0184-qualify-the-transferred-narou-downloader-with-watcher-and-reader.md) | Qualify the transferred Narou downloader with Watcher and Reader | 0133, 0134, 0181 | high | W1 | todo |
| [0185](../.tasks/0185-stage-the-private-safe-library-and-offline-narou-package.md) | Stage the private Safe library and offline Narou package | 0111, 0184 | high | W1 | todo |
| [0186](../.tasks/0186-prepare-and-rehearse-the-nas-backup-and-rollback-kit.md) | Prepare and rehearse the NAS backup and rollback kit | 0185 | medium | W1 | todo |
| [0187](../.tasks/0187-open-guarded-library-paths-under-systemd-hardening.md) | Open guarded library paths under systemd hardening | 0181 | high | W1 | todo |
| [0188](../.tasks/0188-repair-cover-selection-and-anime-discovery.md) | Repair cover selection and anime discovery | 0080 | high | W1 | todo |
| [0189](../.tasks/0189-confirm-cover-saves-and-support-alternate-title-searches.md) | Confirm cover saves and support alternate title searches | 0188 | medium | W1 | todo |
| [0190](../.tasks/0190-improve-library-cards-and-show-work-tags-and-monitoring-settings.md) | Improve library cards and show work tags and monitoring settings | 0189 | high | W1 | todo |
| [0191](../.tasks/0191-fix-library-search-and-restore-paged-results-after-navigation.md) | Fix library search and restore paged results after navigation | 0190 | medium | W1 | todo |
| [0192](../.tasks/0192-enrich-book-titles-covers-and-adaptation-links.md) | Enrich book titles covers and adaptation links | 0191 | high | W1 | todo |
| [0193](../.tasks/0193-localize-library-cards-and-show-release-watcher-history.md) | Localize library cards and show Release Watcher history | 0192 | high | W1 | todo |
| [0194](../.tasks/0194-plan-mcp-parity-history-recovery-and-reading.md) | Plan MCP parity, history, recovery and reading | 0193 | low | W6 | todo |
| [0195](../.tasks/0195-map-web-actions-to-mcp.md) | Map web operations to MCP contracts and fixtures | 0194 | low | W6 | todo |
| [0196](../.tasks/0196-read-library-inventory-and-download-state.md) | Read library inventory and job state through MCP | 0195 | medium | W6 | todo |
| [0197](../.tasks/0197-attribute-and-group-library-changes.md) | Attribute library requests at trusted entry points | 0195 | high | W6 | todo |
| [0198](../.tasks/0198-record-transactional-change-events.md) | Append durable history in the same SQLite transaction | 0197 | high | W6 | todo |
| [0199](../.tasks/0199-track-progress-consumption-and-intention.md) | Track progress, consumption and intention changes | 0198 | medium | W6 | todo |
| [0200](../.tasks/0200-track-tags-ratings-and-notes.md) | Track tag, rating and note revisions | 0198 | medium | W6 | todo |
| [0201](../.tasks/0201-track-catalog-and-archive-changes.md) | Track catalog creation, titles, metadata and archive changes | 0198 | high | W6 | todo |
| [0202](../.tasks/0202-track-relations-references-and-release-bindings.md) | Track references, relationships and release binding changes | 0198 | high | W6 | todo |
| [0203](../.tasks/0203-track-cover-and-metadata-changes.md) | Record cover selection and metadata discovery effects | 0198, 0201 | high | W6 | todo |
| [0204](../.tasks/0204-track-content-and-acquisition-state.md) | Track inbox imports, acquisition and translation changes | 0198 | high | W6 | todo |
| [0205](../.tasks/0205-track-watcher-actions-and-reconciliation.md) | Track Watcher commands and uncertain remote results | 0198 | high | W6 | todo |
| [0206](../.tasks/0206-expose-a-filtered-change-timeline.md) | Expose a filtered change timeline on HTTP and MCP | 0199, 0200, 0201, 0202, 0203, 0204, 0205 | medium | W6 | todo |
| [0207](../.tasks/0207-show-library-and-work-change-history.md) | Show global and per-work change history | 0206 | medium | W6 | todo |
| [0208](../.tasks/0208-undo-reading-and-intention-changes.md) | Undo reading, consumption and intention changes | 0199, 0206 | high | W6 | todo |
| [0209](../.tasks/0209-undo-supported-catalog-corrections.md) | Reverse supported catalog corrections without deleting works | 0201, 0208 | high | W6 | todo |
| [0210](../.tasks/0210-restore-retained-cover-selections.md) | Restore retained covers with explicit availability checks | 0203, 0208 | high | W6 | todo |
| [0211](../.tasks/0211-preview-and-reverse-a-change-group.md) | Preview and reverse one command as a group | 0208, 0209, 0210, 0243 | high | W6 | todo |
| [0212](../.tasks/0212-share-undo-between-web-and-mcp.md) | Share batch edits and confirmed undo across web and MCP | 0211 | high | W6 | todo |
| [0213](../.tasks/0213-review-and-undo-edits-in-history.md) | Review and undo changes from the timeline | 0207, 0212 | medium | W6 | todo |
| [0214](../.tasks/0214-prove-paired-backup-exclusion-and-restore.md) | Prove paired backup and restore boundaries with fixtures | 0194 | medium | W7 | todo |
| [0215](../.tasks/0215-verify-and-retain-scheduled-paired-archives.md) | Verify and retain scheduled paired archives separately | 0214 | high | W7 | todo |
| [0216](../.tasks/0216-coordinate-an-opt-in-paired-backup-window.md) | Coordinate an opt-in daily paired backup window | 0215 | critical | W7 | todo |
| [0217](../.tasks/0217-rehearse-content-recovery-and-failures.md) | Rehearse paired recovery and scheduler failures offline | 0216 | medium | W7 | todo |
| [0218](../.tasks/0218-read-watcher-subscriptions-and-history-via-mcp.md) | Read Watcher subscriptions and verification logs over MCP | 0195 | medium | W6 | todo |
| [0219](../.tasks/0219-summarize-book-availability-without-guessing.md) | Summarize book availability without guessing | 0196, 0218 | medium | W6 | todo |
| [0220](../.tasks/0220-read-verified-original-chapters-via-mcp.md) | Read verified original chapters and contents over MCP | 0196 | medium | W6 | todo |
| [0221](../.tasks/0221-manage-watcher-subscriptions-via-mcp.md) | Manage Watcher subscriptions from MCP with web semantics | 0205, 0218 | high | W6 | todo |
| [0222](../.tasks/0222-search-and-preview-artwork-via-mcp.md) | Search, preview and retrieve covers via MCP | 0195 | medium | W6 | todo |
| [0223](../.tasks/0223-select-and-discover-artwork-via-mcp.md) | Select covers and discover titles and adaptations from MCP | 0203, 0222 | high | W6 | todo |
| [0224](../.tasks/0224-bind-and-import-staged-books-via-mcp.md) | Bind sources and import staged books through MCP | 0196, 0204 | high | W6 | todo |
| [0225](../.tasks/0225-manage-download-plans-and-policy-via-mcp.md) | Manage download history, requests and acquisition policy over MCP | 0196, 0204 | high | W6 | todo |
| [0226](../.tasks/0226-create-and-import-translation-drafts-via-mcp.md) | Create translation drafts and import staged translations via MCP | 0196, 0204, 0224 | high | W6 | todo |
| [0227](../.tasks/0227-reduce-mcp-schema-and-response-overhead.md) | Reduce MCP description and response overhead for every client | 0195, 0196, 0218, 0219, 0220, 0221, 0222, 0223, 0224, 0225, 0226 | medium | W6 | todo |
| [0228](../.tasks/0228-manage-optional-client-identities-and-profiles.md) | Add explicitly assigned client identities and optional profiles | 0197, 0198, 0232 | high | W6 | todo |
| [0229](../.tasks/0229-enforce-explicit-profiles-and-write-locks.md) | Enforce explicit profiles and owner-controlled write locks | 0228, 0212, 0227 | high | W6 | todo |
| [0230](../.tasks/0230-stage-optional-change-proposals.md) | Stage edits for optional proposal review | 0229, 0211 | high | W6 | todo |
| [0231](../.tasks/0231-review-proposals-through-web-and-mcp.md) | Review optional proposals through web and MCP | 0230, 0213, 0242 | high | W6 | todo |
| [0232](../.tasks/0232-verify-full-web-and-mcp-parity.md) | Verify complete web and MCP product parity | 0206, 0212, 0213, 0227 | medium | W6 | todo |
| [0233](../.tasks/0233-isolate-the-plain-reader-renderer.md) | Isolate a renderer interface around the working text reader | 0194 | medium | W8 | todo |
| [0234](../.tasks/0234-qualify-a-pinned-foliate-renderer.md) | Qualify a pinned Foliate.js adapter on synthetic chapters | 0233 | high | W8 | todo |
| [0235](../.tasks/0235-integrate-switchable-paged-reading.md) | Offer switchable paged and scrolling reading | 0234, 0236 | medium | W8 | todo |
| [0236](../.tasks/0236-resume-original-chapters-across-devices.md) | Resume verified originals before translation work is ready | 0164, 0233 | medium | W8 | todo |
| [0237](../.tasks/0237-expose-reading-positions-and-bookmarks-via-mcp.md) | Expose reading positions and bookmarks through MCP | 0167, 0198, 0220, 0236 | high | W8 | todo |
| [0238](../.tasks/0238-read-published-translations-via-mcp.md) | Read published translations and compare versions via MCP | 0162, 0163, 0220, 0219 | medium | W8 | todo |
| [0239](../.tasks/0239-download-book-exports-before-retranslation.md) | Download verified EPUB and TXT before retranslation support | 0168, 0233, 0163 | medium | W8 | todo |
| [0240](../.tasks/0240-share-verified-exports-via-mcp.md) | Share verified book exports over MCP | 0239, 0238 | medium | W8 | todo |
| [0241](../.tasks/0241-qualify-renderers-and-cross-device-reading.md) | Qualify mobile reading, fallback and exported books | 0235, 0237, 0238, 0240, 0170, 0171 | medium | W8 | todo |
| [0242](../.tasks/0242-control-optional-profiles-and-locks-in-both-clients.md) | Manage explicit access and locks from both clients | 0229, 0207 | high | W6 | todo |
| [0243](../.tasks/0243-undo-personal-tags-ratings-and-notes.md) | Undo tags, notes and ratings using immutable prior evidence | 0200, 0208 | high | W6 | todo |
| [0244](../.tasks/0244-verify-upgrade-recovery-and-release-handoff.md) | Verify upgrade, recovery and an owner-controlled release handoff | 0217, 0232, 0241 | high | W9 | todo |
| [0245](../.tasks/0245-prepare-sequential-opencode-handoff-after-inventory-review.md) | Prepare sequential OpenCode handoff after inventory review | 0195 | low | W6 | todo |
| [0246](../.tasks/0246-fix-batch-reader-and-mcp-read-contracts.md) | Fix MCP read results and reader position after batch review | 0196, 0218, 0219, 0220, 0222, 0214, 0233 | high | W6 | todo |
| [0247](../.tasks/0247-reconcile-browser-tests-with-localized-library.md) | Verify localized reading links, library titles and both Watcher panels | 0193, 0246 | medium | W6 | todo |
| [0248](../.tasks/0248-isolate-browser-origins-for-history-and-dark-ui.md) | Allocate isolated loopback ports for history and dark UI tests | 0045 | medium | W6 | todo |
| [0249](../.tasks/0249-explain-unresolved-watcher-scans.md) | Explain unresolved Watcher scans before another explicit check | 0205, 0247 | medium | W6 | todo |
| [0250](../.tasks/0250-keep-paged-text-in-view-on-rotation.md) | Keep paged text in view during mobile rotation | 0235 | medium | W8 | todo |
| [0251](../.tasks/0251-isolate-systemd-verification-from-local-overrides.md) | Ignore host overrides when checking deployment units | 0076, 0244 | medium | W9 | todo |
| [0252](../.tasks/0252-upgrade-agenticprojectkit-to-v0614.md) | Upgrade AgenticProjectKit to v0.6.14 | 0107 | medium | M5 | todo |

## Execution path and observable increments

First five recommended implementation tasks: **0005 → 0006 → 0007 → 0008 → 0009**. After 0005, 0006 and 0007 may run in separate worktrees. Task 0004 must pass review/gate and be done before 0005 is claimable. Do not start 0003 implicitly or mark it done as part of this plan.

A dependency-critical trunk (no time estimates are implied) is **0005 → 0006 → 0008 → 0009 → 0010 → 0011 → 0012 → 0013** with the 0007 contract prerequisite. It yields the first small useful **CLI add/search/show** application. Add **0014 → 0015 → 0022 → 0023**, plus 0049, for the complete M1 persistent/progress/backup milestone.

The Web branch is **0024 → 0025/0026/0027**, plus **0030 → 0031/0032/0034**, with each route's domain prerequisites. It yields M2: authenticated manual add, search, edition card and progress/status (Vite dev tooling initially; embedded production artifact in 0047). Advanced annotation filters and related work details land in M4, not on this first-use path.

The Hermes branch is **0037 → 0038/0039/0040**, with the same 0012–0015 services. At the intersection of M2 and M3 both interfaces support the same basic library operations. They may arrive in either order; neither is a reason to defer the other. **M4 adds 0016–0021, 0028–0029, 0033, 0035–0036, 0041** for complete practical notes/ratings/intentions/sources/relations. Both Web and MCP support scenario A at M4. **M5 adds 0042–0048** for releases, cross-interface acceptance, comprehensive maintenance safety and a distributable one-binary MVP.

M1 does not require M4 records. Its restore fixture covers available works/editions/progress/request keys. Task 0047 extends scenario F and export to all later annotation/relationship/import tables. Tasks 0045/0046 create real-browser and MCP acceptance, rather than treating component fixtures as proof of complete workflows. M5 is not feature-complete until both interfaces and all scenarios pass.

## Parallel work and merge boundaries

- After 0009, HTTP security/lifecycle 0024 and MCP bootstrap 0037 can progress alongside domain persistence. After 0024, UI shell 0030 can use the frozen 0007 fixtures while catalog routes/services finish.
- After 0013–0015, HTTP read/add/reading adapters and MCP read/add/reading adapters are independent of each other; backup/export can proceed independently. UI add and edition-reading screens depend only on their concrete APIs, not on the whole domain.
- Notes, ratings, tags and relations are separate tasks but their **numbered SQL migration commits integrate in order**: 0010 → 0011 → 0012 → 0014 → 0015 → 0016 → 0017 → 0018 → 0019 → 0020 → 0042 → 0043. Explicit prerequisites encode this intentional serialization. It avoids unsupported out-of-order migrations without building a migration dependency engine. Read/adapters/UI are free to branch from completed capabilities.
- Parallel=true means eligible work in isolated Git worktrees, never multiple mutable tasks in one checkout. Runtime dispatch, route/tool registries, go.mod/go.sum, web routes/styles and docs/progress.md are known merge points. Keep wiring changes small and integrate deliberately; do not absorb another task's dirty files. A parallel flag is not a resource reservation.
- Task 0044 depends on 0043 so its all-migrations report covers the final MVP schema. Task 0043 explicitly permits the named ActivityPage/WorkPage and typed API integration files and tests, making new controls reachable.
- Task 0043 is a deliberately narrow integration vertical slice across already-built interfaces: pending binding/release list only. Task 0028/0041 bind existing annotation services; they do not implement domain persistence or whole HTTP/MCP interfaces. Task 0047 is artifact/complete-state validation, not frontend implementation. Split a task further if actual implementation exceeds these bounds; do not expand it into a backend/frontend omnibus.

## Requirement → design → owner → acceptance

Every requirement has implementation ownership. Scenarios A–G live in docs/product/requirements.md; these references are obligations, not passing test evidence.

| Requirement | Design document | Implementation task(s) | Acceptance scenario |
| --- | --- | --- | --- |
| R01 | [Architecture](architecture.md), [contracts](application-contract.md) | 0005, 0006, 0007, 0009, 0049, 0051, 0052, 0062, 0063, 0068, 0081, 0082, 0083, 0090, 0091, 0097 | G |
| R02 | [Domain](domain-model.md), [Web](web-ui.md) | 0010, 0011, 0012, 0013, 0026, 0032, 0039, 0084, 0096, 0201, 0209 | A, C |
| R03 | [Domain](domain-model.md), [contracts](application-contract.md) | 0010, 0013, 0016, 0018, 0031, 0035, 0038, 0201, 0203, 0209 | A, C |
| R04 | [Domain](domain-model.md) | 0011, 0014, 0016, 0027, 0034, 0040, 0106, 0199, 0208 | A, D, E |
| R05 | [Domain](domain-model.md), [contracts](application-contract.md) | 0015, 0027, 0034, 0040, 0046, 0054, 0161, 0163, 0164, 0165, 0166, 0167, 0169, 0170, 0199, 0208, 0219, 0220, 0233, 0235, 0236, 0237, 0238, 0239, 0241 | B |
| R06 | [Domain](domain-model.md), [Web](web-ui.md) | 0016, 0017, 0018, 0021, 0028, 0035, 0036, 0041, 0046, 0200, 0243 | A, D |
| R07 | [Domain](domain-model.md), [integration](integration-contract.md) | 0019, 0028, 0035, 0041, 0085, 0202 | A, C |
| R08 | [Domain](domain-model.md), [contracts](application-contract.md) | 0020, 0029, 0033, 0041, 0045, 0202 | A, C |
| R09 | [Domain](domain-model.md), [contracts](application-contract.md) | 0012, 0019, 0026, 0032, 0039, 0044, 0045, 0053, 0201, 0209 | C |
| R10 | [Web](web-ui.md), [contracts](application-contract.md) | 0024, 0025, 0026, 0027, 0028, 0029, 0030, 0031, 0032, 0033, 0034, 0035, 0036, 0045, 0046, 0050, 0060, 0065, 0069, 0075, 0079, 0080, 0100, 0128, 0130, 0131, 0146, 0147, 0148, 0158, 0182, 0183, 0188, 0189, 0190, 0191, 0192, 0193, 0203, 0206, 0207, 0210, 0212, 0213, 0231, 0232, 0233, 0234, 0235, 0236, 0239, 0241, 0242, 0247, 0248, 0249, 0250 | A, B, C, D, G |
| R11 | [Hermes](hermes.md) | 0037, 0038, 0039, 0040, 0041, 0048, 0056, 0194, 0195, 0196, 0197, 0206, 0212, 0218, 0219, 0220, 0221, 0222, 0223, 0224, 0225, 0226, 0227, 0228, 0229, 0231, 0232, 0237, 0238, 0240, 0242, 0245, 0246 | A, B, C, D, G |
| R12 | [Contracts](application-contract.md), [architecture](architecture.md) | 0007, 0012, 0025, 0026, 0027, 0028, 0029, 0038, 0039, 0040, 0041, 0045, 0046, 0057, 0149, 0150, 0153, 0154, 0155, 0156, 0157, 0159, 0160, 0162, 0168, 0171, 0195, 0196, 0197, 0198, 0199, 0200, 0203, 0204, 0205, 0206, 0208, 0210, 0211, 0212, 0224, 0227, 0230, 0231, 0232, 0237, 0243, 0244 | A, B, C, D |
| R13 | [Architecture](architecture.md) | 0006, 0024, 0030, 0047, 0061, 0076, 0077, 0197, 0228, 0229, 0230, 0242, 0251 | G |
| R14 | [Architecture](architecture.md), [requirements](product/requirements.md) | 0022, 0023, 0049, 0047, 0064, 0070, 0071, 0073, 0074, 0080, 0086, 0087, 0089, 0095, 0099, 0104, 0112, 0114, 0115, 0116, 0151, 0173, 0175, 0176, 0177, 0178, 0179, 0198, 0214, 0215, 0216, 0217, 0239, 0240, 0241, 0244 | F |
| R15 | [Architecture](architecture.md), [risks](engineering/risk-register.md) | 0008, 0009, 0022, 0023, 0044, 0055, 0059, 0098, 0152, 0198, 0211, 0214, 0229 | B, C, F |
| R16 | [Integration](integration-contract.md) | 0042, 0043, 0087, 0088, 0092, 0093, 0094, 0098, 0101, 0103, 0105, 0118, 0119, 0120, 0122, 0123, 0124, 0125, 0126, 0127, 0129, 0132, 0133, 0181, 0184, 0202, 0204, 0205, 0218, 0219, 0221, 0225 | E |
| R17 | [Architecture](architecture.md), [technology](engineering/tech-options.md) | 0030, 0047, 0048, 0058, 0066, 0067, 0072, 0078, 0102, 0107, 0108, 0109, 0110, 0111, 0113, 0117, 0134, 0135, 0172, 0174, 0180, 0185, 0186, 0187, 0194, 0216, 0217, 0234, 0244, 0252 | F, G |
| R18 | [Scope](scope.md), [integration](integration-contract.md), [contracts](application-contract.md) | 0012, 0019, 0020, 0032, 0041, 0045, 0048, 0121, 0136, 0137, 0138, 0139, 0140, 0141, 0142, 0143, 0144, 0145, 0204, 0222, 0223, 0226, 0238 | A, C, G |

## Planning verification boundary

`python3 scripts/check-planning.py` checks the current task graph: unique IDs, dependency existence/acyclicity, inventory agreement, required task sections and runnable-command declarations, existing context paths, safe repo-relative allowed paths, requirement/acceptance coverage and local Markdown links. It no longer asserts a frozen planning state; APK owns lifecycle, ownership and verification evidence. Static checks do not prove domain implementation or runtime security. Independent review is required only when a task's policy says so.

The inventory's Initial state column records registration state. Current states, owners, evidence and gates are read from `pnpm exec apk status --detail`; do not infer them from this document.
