# Протокол W0 · 26 декабря 2026 UTC

Все приложения из срезов 00-baselines, Linux, отдельные worktrees и временные состояния. M, R, T — абсолютные пути planning checkout MC, RW, TA. Изолировать TMPDIR внутри tmp/apk каждого прогона. Вывод без токенов и пользовательских данных. SHA сборки MC linux-amd64 a4395f9c1f83f2da9d11e49458b1c65b7e2ed84dfa5545af03bebf877dbdefa1 (dev 6b61457), arm64 только формат. Локальные checks не являются сертификатом для этой сборки на NAS.

|Уровень|Статус|Команда, наблюдение и предел|
|---|---|---|
|Static|PASS|Трассировка в audit, git ls-tree/status/log, pnpm exec apk --version, task --help, проверены рабочие и удалённые ветки. Обнаруженные дефекты перечислены отдельно.|
|Unit и component MC|PASS|GOMAXPROCS=3 go test -count=1 -json ./internal/... ./tests/{acceptance,concurrency,contracts,integration,migrations} в bash. Exit 0, 651 верхнеуровневый PASS, 19 пакетов. internal/webassets без тестов SKIPPED. Не race suite.|
|UI component|PASS|pnpm --dir web exec vitest run — 21 файл, 170 тестов, jsdom.|
|Browser|PASS|Сначала e2e/content.spec.ts BLOCKED отсутствовал Chromium 1255. PLAYWRIGHT_BROWSERS_PATH в scratch, pnpm --dir web exec playwright install chromium --only-shell, затем pnpm --dir web exec playwright test — 11 из 11. Проверяет в том числе 360 px, HTTP LAN и ненастроенную библиотеку. Браузер со скачанной книгой NOT_RUN.|
|RW component|PASS|RELEASE_WATCHER_LIVE_NARO=0 GOPROXY=off go test -count=1 -json ./internal/source/httpx ./tests/{app,cli,e2e,mcp,scan,source,store}. 151 верхнеуровневый PASS, TestLiveNaroBaselineSmoke SKIPPED.|
|RW counterexample|FAIL|add с count=211, 1 запись затем scan --id с 211 выдал 210 ложных добавлений. Методика в audit/release-watcher.md.|
|TA component|PASS|PYTHONPATH=$T/src .venv/bin/python -m pytest -q tests/test_source_import.py tests/test_narou_invocation.py tests/test_library.py tests/test_api.py tests/test_worker.py tests/test_mcp.py tests/test_connections.py. Exit 0, 143 точки прогресса, deprecation warnings. Часть legacy по tests/conftest.py.|
|Contract|PARTIAL|MC tests/contracts и RW CLI/SDK отдельно. Проба TA NarouFilesystemAdapter с синтетическим заголовком MC — FAIL. Имя файла допустимо. Нет взаимного теста полного запроса перевода.|
|Multi-process|PASS для ограниченного сценария|PYTHONPATH=$T/src QUALIFY_WATCHER_REPO=$R QUALIFY_TRANSLATOR_REPO=$T bash tests/integration/run-qualification.sh. Сначала проверено расположение novel_harness.__file__. Exit 0. Итог ниже. Нужны Go, Node и web lockfile, pnpm, RW module, python venv TA с openai. Скрипт обновляет собственный scratch, вызывать только в отдельном checkout.|
|Real source|BLOCKED|Нет подтверждения допустимости автоматизации. Работал loopback fakenaro.|
|Real model|NOT_RUN|Запуск выключен по поручению владельца. Литературное качество NOT_APPLICABLE к mock.|
|NAS / operator|NOT_RUN|Не выполнялись инвентаризация узла, проверка существующей версии, изменение служб, миграция, restore или операторская приёмка.|

Записанные стадии summary.json: build, fake-provider, watcher-add, watcher-emit, mediacore-serve, mediacore-sync, download-publish, production-machine-api и translator-mock — все pass, skipped_stages пуст. Пять базовых глав, добавлены 6–8, queued=1, опубликовано 3 главы. MockProvider получил 1 запрос, 340 символов, finish_reason stop. Это PARTIAL для кампании. Полная цепочка W2 не исполнялась. В scratch остались технические журналы с временными секретами, не переносить в Git.

Первичный apk lint --json MC дал три path-pattern-invalid в закрытой 0101. В W0 ограничения записи в соседние репозитории сохранены словами в Notes вместо недопустимых ../ glob. State, Owner, результаты и старые commit неизменны. Это синтаксическая правка контракта и не переаттестация старого кандидата. Первичный RW/TA lint чист по hasErrors.
