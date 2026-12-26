# История решений и инвентарь

- TA, 24 сентября, ADR-0041/0044 после 0075. Единый TranslationService и восстанавливаемый индекс локальных исходников. Отдельный реестр проектов 0069 отменён. Это локальная книга исполнителя. Центральной публикации здесь нет.
- RW, осень, ADR-0017/20 и 0018/21. Пользовательский календарь и сохранение истории при отключении. Ноябрь, ADR-0022–30. Отдельные systemd службы и authenticated MCP дополняют исходное CLI-first ограничение. История релизов, версий и SHA в аудите RW.
- MC ee2a3e9 → 709151b. Личная история и связи, раздельные БД, события без изменения личного статуса. ADR-0009 заменил ограничения ADR-0002/03 на web и MCP. ADR-0013 локальные SQLite, WAL и maintenance lock. ADR-0020–22 LAN, dark-first и artwork backup.
- 1 декабря. [Исходная концепция](../proposals/unified-media-library/adr-0001-unified-media-library.md), filesystem-contract, api-contract, dependency-graph и local-test-strategy разделили наблюдение, загрузку, публикацию и перевод. MC 38f4e54, ADR-0023 принял расширение инвентаря и API. Номера [предложений](../proposals/unified-media-library/apk-task-plan.md) расходятся с реестрами. MC 0083 фактически про APK, RW 0029 тоже, TA 0553–55 про resolution, validation и APK. Реальный TA 0556 (51b2a5ee) уже принимает NNNN.txt. Не регистрировать повторно.
- 2 декабря, MC c892403 ADR-0024/25. Bounded tick вне serve, отдельный browser surface. 0084–0098 дают хранение, acquisition, интеграционный harness, исправления и импорт. 1befdf3 / 0099 и 0100 расширили ручной импорт и UI. Это меняет старую оценку отсутствия content store и оценку conflict-only импорта в MC, но не добавляет TA client.
- Декабрь, 0101–03. 0102 зафиксировала проблему production routing, последующие исправления и a351d76 предшествуют 6228137. Production-shaped smoke повторён W0. 0104–06 тесты и CI, 0107–10 supervised workflow. Не подавать новые обычные карточки в занятый supervised slot.
- 26 декабря. Владелец подтвердил действующий MC на NAS. Целевой порядок — сначала этот NAS, каталог на Safe, проверка существующего загрузчика, подготовка опубликованного TA без запуска. Reader и удалённые запросы меняют явные исключения 0023/25, требуют отдельного решения до включения. Срез исходных задач в [реестре](00-existing-task-inventory.md).

## Где перепроверять

|Система|Контекст и дорожная карта|Исполняемые границы|Проверки / эксплуатация|
|---|---|---|---|
|MC|README, docs/{project,scope,roadmap,architecture,decisions,progress,implementation-plan,application-contract,integration-contract}.md, docs/product/requirements.md, docs/engineering|cmd/media-core, internal/{cli,httpapi,mcp,app,acquisition,library,store/migrations}, web/src/App.tsx|tests/{contracts,acceptance,concurrency,integration,migrations,packaging}, web/e2e, deploy, .github/workflows/{ci,release-gate}.yml|
|RW|README, docs/{project,scope,architecture,decisions,progress,integration-contract}.md|cmd/release-watcher, internal/{cli,mcp,app,scan,source,store}, migrations|tests/{cli,mcp,app,scan,source,store,e2e}, lefthook.yml и scripts/verify-push.sh|
|TA|README, docs/{current,project,scope,architecture,decisions,progress,task-system}.md, docs/adr, docs/history/tasks|src/novel_harness/{service,api,worker,connections,source_import,exporting}.py, runners, translation|tests, tests/mock_endpoint.py, .husky/pre-push, .github/workflows. Принимаются только локальные офлайн-свидетельства W0.|

Контрактные точки — реально зарегистрированные Go handlers и JSON DTO, структурированные MCP results, TA FastAPI и Python models. Общего OpenAPI либо общего сгенерированного клиента на три приложения не установлено. Изучены тематические разделы истории, не утверждается проверка каждого исторического эксперимента.
