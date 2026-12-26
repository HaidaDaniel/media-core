# Unified Media Library · W0

**Результат на 26 декабря 2026** — 79 зарегистрированных APK задач в двух изолированных ветках и 10 отдельных спецификаций Translator Agent. Все новые карточки todo, без исполнителей. Первая цель на существующем NAS — проверенный оригинал на телефоне, подключённый Safe и выключенный перевод. [Начать с короткого маршрута](execution/first-working-book.md) или [открыть реестр](execution/apk-task-index.md).

## Что обнаружено

Первоначальная идея 1 декабря — один каталог и канонический контент при независимых службах наблюдения, загрузки и перевода. Основы уже есть. Важнейший пробел — сквозное управление, восстановление и показ проверенного результата. Тест 0101 получает только новые 6–8, минуя первые пять, использует protocol candidate и передаёт отрывок прямо в runner. TA не имеет обнаруженного опубликованного MC client. У раннего RW неполный baseline может превратить 210 старых глав в «новые». Восстановление БД с прежним каталогом не доказывает восстановимость файлов. Наличие запущенного MC сообщил владелец, версия на NAS неизвестна.

Сохранить Go/SQLite, React, отдельный RW, сторонний downloader, TranslationService, существующие API и нерезидентный tick. Пересмотреть только требуемые ограничения ADR-0023/25. Согласовать у владельца Reader и журнал поручений независимо. До согласования никаких переводов. Условия внешнего доступа требуют отдельной проверки.

## Карта материалов

- [Границы W0](00-campaign-charter.md), [исходные SHA и семантика ID](00-baselines.md), [инвентарь и хронология](00-existing-decisions.md), [старые задачи](00-existing-task-inventory.md).
- [Возможности, пробелы и UJ → APK](00-capability-matrix.md), [испытания](00-verification-matrix.md), [риски](00-risk-register.md).
- Аудиты [хранения и API](audit/media-core.md), [маршрутов и действий Web UI](audit/media-core-ui.md), [Release Watcher](audit/release-watcher.md), [Translator Agent](audit/translator-agent.md), [стыков процессов](audit/cross-repository-integration.md), [NAS](audit/nas-and-operations.md).
- Архитектура и открытые решения в [RFC и матрице вариантов](architecture/target-architecture.md), [владении и состояниях](architecture/domain-ownership.md), [контрактах и версиях](architecture/integration-contracts.md), [восстановлении](architecture/failure-recovery.md).
- Продуктовые области, контент, управление переводом, Reader и [22 сценария](product/user-journeys.md). [Политики и окно чтения](product/automation-policies.md). [Три MVP](product/mvp-definition.md).
- [W1](waves/W1-release-watcher.md) · [W2 A–E](waves/W2-translator-integration.md) · [W3](waves/W3-automation.md) · [W4](waves/W4-reader.md) · [W5](waves/W5-deployment.md).
- [Manifest JSON](execution/campaign-manifest.json), [DAG и группы](execution/dependency-graph.md), [межрепозиторные контракты](execution/cross-repo-dependencies.md), [критические цепочки](execution/critical-path.md), [исполнители, конфликты и порядок принятия](execution/parallel-lanes.md).
- [Параллельная работа владельца TA](execution/translator-parallel-development.md), [pending без ID](execution/pending-translator.md), [развёртывание и операторская приёмка A–D](execution/operator-acceptance.md).
- [Независимые Review A и B](review/findings-and-resolutions.md), [готовность и пределы](review/final-readiness.md).
- Стартовые инструкции для [Codex](handoff/codex.md), [Claude Code](handoff/claude.md), [OpenCode](handoff/opencode.md) и [владельца](handoff/operator.md).

## Как читать план

|Волна|MC|RW|TA pending|Доказательство выхода|
|---|---:|---:|---:|---|
|W1|27|7|1|0133 воспроизводимый цикл, 0135 разрешённый источник на NAS и оригинал без TA|
|W2|17|0|9|0149 synthetic, 0150 TA mock, 0180 disabled, 0151 real, 0173 чтение|
|W3|8|0|0|0159 restart, 0176 и 0178 на оборудовании|
|W4|12|0|0|0171 два браузера и нагрузка, 0178 устройства|
|W5|8|0|0|0174 restore, 0175–78 A–D, 0179 решение|
|Всего|72|7|10|79 APK и 10 pending|

Ни одна из этих задач не начиналась. P0/P1/P2/P3 зарегистрировано 49/26/3/1. Среди pending 9/1/0/0. MC 0111–0182 и RW 0035–0041 — фактические ID, номер не задаёт порядок. Волны пересекаются. В частности, 0181 нужна до 0117. Для каждой карточки проверять граф и шлюзы оператора поверх локального Depends on. Срез registry привязан к веткам. Если после W0 основная ветка получит другую задачу под тем же номером, остановить интеграцию и согласовать отдельную процедуру с владельцем.
