# Существующая установка и границы проверки

Владелец сообщил, что Media Core уже работает на NAS. Это актуальнее раннего «not deployed» в docs/project.md. Версия, корень, права, конфигурация, наличие загрузчика и свободное место неизвестны. Safe — указанный владельцем диск, точка монтирования ещё не установлена. Слово «ноутера» трактуется как возможное упоминание загрузчика Narō, проверить наличие и название перед установкой. Никакого второго постоянного DEV-контура. Только временные данные тестов.

|Проверенная поверхность|Наблюдение|Статус|
|---|---|---|
|MC 0067,0092,0102 deploy/media-core.service, media-core-acquire.service, .timer, media-core-acquire.conf.example|serve из /opt/media-core, ReadWritePaths только /var/lib/media-core. tick из /usr/bin, EnvironmentFile /etc/media-core/acquire.env и другой allowlist /srv/media-core-library. Простая смена переменной недостаточна. Сверить фактические drop-ins, mount dependency, единый binary и state для всех режимов.|CONFLICTING_IMPLEMENTATION|
|MC docs/engineering/deployment.md, docs/proposals/unified-media-library/nas-deployment-runbook.md, 0102→0103|Исторический blocker 404 для bearer устранён локально в новой сборке. Обязательно проверить установленную версию и 401/200 отдельно. CI и release gate не показывают содержимое NAS.|IMPLEMENTED_NOT_VERIFIED на NAS|
|MC scripts/backup-smoke.sh, backup_retention.py, deploy/media-core-backup.timer|Есть restore smoke и ротация verified DB архивов. Не включать ротацию в пробу W0. Для Safe нужна отдельная согласованная копия всех blobs, переводов, личных правок и inbox. Другая папка на том же диске не защищает от отказа носителя.|PARTIALLY_IMPLEMENTED|
|RW docs/decisions.md ADR-0022–31, 0026,0032|Исторические данные отдельной службы и TLS. У MC нет основания читать приватный state RW. Локальный MCP на том же NAS предпочтителен. Не принимать неоконченную миграцию CA за выполненную.|UNKNOWN на текущем NAS|
|TA ADR-0041,0044, docs/current.md|Не подтверждена совместимость Python, архитектуры CPU и путей на NAS. Подготовить закреплённый опубликованный master только как неактивный артефакт. Никаких импортов owner config, запусков модели, worker, автозапуска или экспериментальных веток.|BLOCKED для запуска по указанию владельца|

Срезы и степень уверенности как в 00-baselines. Основание — inspection, не SSH. На первой операции W1 читать только инвентарь с разрешения. При отличии установки от руководства зафиксировать delta и обновить план до любого изменения. Цель W5 — доказательства длительной работы, первичная подготовка перенесена вперёд.
