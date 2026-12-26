# Translator Agent · pending, без выделенных APK ID

Общий контракт для каждой записи. Репозиторий translator-agent, baseline origin/master 766b77e1, mode product, lane F. Каждое имя ниже — ключ плана. Переносить контракт целиком только по [процедуре синхронизации](translator-parallel-development.md). Исторические 0075,0086,0556, ADR-0041/44 и правила допуска пробы остаются в силе. Контекст AGENTS.md, docs/task-system.md, docs/current.md, docs/architecture.md, docs/media-core-w0.md, приведённые символы и v1 campaign fixtures.

Работает один Python-интегратор с опытом TranslationService и восстановления, для deployment — владелец окружения. Разрешены указанные пути плюс своя будущая карточка и docs/progress.md после согласования. Нельзя редактировать существующие исполняемые модули, конфигурацию, шаблоны, тестовые exemptions, методы DG/D0, profiles и owner experiments. Без миграции общей БД. Новые mapping, кэш и outbox только в приватном versioned workspace. Сериализовать изменения общего пакета и progress. Старый CLI и импорт не меняются. Остановка по несовместимому major, неизвестному исходу вызова, смене эпохи или отсутствии допуска. После restore новая внешняя эпоха и сверка старых receipts. Существующий запуск не повторять до сверки.

Тесты реализации — unit на указанное правило и отрицательный случай, contract с golden v1, component через fake local I/O. Проверять отказ и повтор после переоткрытия. E2E только ta-conformance и MC 0150. Для docs и deployment unit неприменим, проверять артефакт и обязательное ручное свидетельство. Указанные pytest команды — только focused feedback. Для реализации по docs/testing.md окончательный профиль `.venv/bin/python scripts/run_test_profile.py affected --base "$TASK_BASE_SHA" --task <allocated-id>` от реальной базы либо полный проверенный компонент. Если эффект не ограничен, выбирать full. Для docs — проверка документа и lint. Обязательны .venv/bin/python -m ruff check src tests и локальные gates. Новые файлы тестов появятся при выполнении. Зафиксировать в progress версию, SHA, результаты сбоев и пределы, без текстов и секретов. Done только после APK verify, независимого review и gate на SHA. Откат — выключить адаптер, вернуть предыдущий пакет и сохранить снимки для разбора. Запуск переводов не разрешён ни одной из этих спецификаций.

## ta-stage

**Подготовить выключенный артефакт для NAS** · W1 · REQUIRES_OWNER_COORDINATION · deployment · P1 · complexity 2/3 · risk high

Зависимости — media-core:0111.

docs/current.md. Наличие программы на NAS неизвестно, local master содержит невыпущенные эксперименты.

Только с разрешения снять версию CPU, среды и существующей установки. Сверить текущий origin/master с владельцем. Подготовить закреплённый опубликованный архив и SHA в отдельном каталоге Safe без установки зависимостей, копирования конфигурации, изменения активной ссылки или запуска.

Приёмка. Проверить содержимое и checksum без исполнения. Повтор не заменяет сторонний каталог. Нет service, timer, endpoint, ключей и процесса. При расхождении оставить пакет неактивным и прежнюю версию нетронутой.

Границы — docs/media-core-standby.md.

`test -s docs/media-core-standby.md && git diff --check HEAD~1 HEAD`

## ta-map

**Сопоставить доступные возможности сервиса и требования v1** · W2-B · SAFE_TO_START · docs · P0 · complexity 1/3 · risk medium

Зависимости — translator-agent:0556.

src/novel_harness/service.py TranslationService. Нет опубликованного MC клиента. В proposal занятые ID, локальный сервис уже имеет часть операций.

На опубликованном SHA задокументировать допустимые projection профилей, lifecycle, sample gates, ошибку stale и отсутствие отмены. Проверить простое чтение исходников и наличие символов. Выдать список несовместимостей для freeze.

Приёмка. Ссылки разрешаются на выбранном commit. Ни один публичный статус не выведен из имени файла. Неподдерживаемые операции явно недоступны. Откат только записки.

Границы — docs/media-core-capabilities.md.

`test -s docs/media-core-capabilities.md && git diff --check HEAD~1 HEAD`

## ta-fixtures

**Закрепить двусторонние примеры обмена** · W2-B · SAFE_WITH_FIXTURES · test · P0 · complexity 2/3 · risk medium

Зависимости — pending:translator-agent:ta-map, media-core:0136.

src/novel_harness/source_import.py NarouFilesystemAdapter. Проверка имени файла 0556 не гарантирует соответствие заголовка и связи ключей.

Проверить SHA набора MC, сохранить синтетические копии и тест декодирования без production-кода. Сравнить заголовок из 0101 и допустимый JA, пример с 1,3,7, разные digest, истёкшее задание и повтор квитанции.

Приёмка. Одинаковый digest совместимых examples на обеих сторонах. Unknown major и лишняя глава дают отказ. Повтор не пишет в настоящий workspace. Удаление fixtures из следующего релиза не влияет на пользовательские данные.

Границы — tests/fixtures/media_core/** tests/test_media_core_contract.py.

`.venv/bin/python -m pytest -q tests/test_media_core_contract.py tests/test_narou_invocation.py`

## ta-snapshot

**Скачать закреплённый snapshot в приватный кэш** · W2-C · SAFE_AFTER_CONTRACT_FREEZE · provider-integration · P0 · complexity 2/3 · risk high

Зависимости — pending:translator-agent:ta-fixtures.

src/novel_harness/translation/discovery.py discover. Обычный source_import конфликтует при другом содержимом того же N-code.

Принимать только назначение от настроенного MC. Загрузить точный список под claim, сверить длины, raw hashes и UTF-8, опубликовать готовый кэш атомарно. Сохранить карту key ↔ ordinal ↔ digest, не менять байты ради заголовка и не добавлять в живую библиотеку.

Приёмка. Loopback 1,3,7 даёт обратимую карту. Повтор переиспользует валидный snapshot. Вторая revision рядом, truncation, wrong key и битый hash не дают ready. Незавершённый кэш изолировать.

Границы — src/novel_harness/media_core/client.py src/novel_harness/media_core/snapshot.py tests/test_media_core_snapshot.py.

`.venv/bin/python -m pytest -q tests/test_media_core_snapshot.py tests/test_source_import.py`

## ta-publish

**Вернуть проверенные главы и восстановить потерянную квитанцию** · W2-C · SAFE_AFTER_CONTRACT_FREEZE · feature · P0 · complexity 2/3 · risk medium

Зависимости — pending:translator-agent:ta-snapshot.

src/novel_harness/service.py inspect_chapter. Exporting не связывает результат с поручением MC.

Считать только complete результат через service projection, зафиксировать слой final либо machine и quality, проверить исходник и сохранить неизменяемый outbox для repeat. Передавать bytes, digest, run, attempt, version и provenance по v1. Никогда не выбирать публикацию в MC.

Приёмка. Падение после ответа, до локального ack, приводит к той же квитанции. Новые bytes под тем же ключом дают конфликт. Partial, stale final и отсутствие атрибуции удерживаются, старое сохранённое не удаляется.

Границы — src/novel_harness/media_core/outbox.py src/novel_harness/media_core/results.py tests/test_media_core_results.py.

`.venv/bin/python -m pytest -q tests/test_media_core_results.py`

## ta-profile

**Показать одобренные профили без адресов и секретов** · W2-D · REQUIRES_OWNER_COORDINATION · feature · P0 · complexity 2/3 · risk medium

Зависимости — pending:translator-agent:ta-fixtures.

src/novel_harness/connections.py src/novel_harness/service.py runners. Локальные runners и профили меняются, а MC не должен выбирать endpoint.

Получить от владельца допустимое подмножество стабильных профилей. Сформировать allowlist projection ID, immutable version, expiry, capabilities и языки. Локально проверять pinned version до обращения к сервису. Запрещён произвольный URL.

Приёмка. Офлайн имитация удаления и смены профиля отзывает capability без fallback. В JSON и логах нет token, пути, prompt или endpoint. Откат выключает advertisement.

Границы — src/novel_harness/media_core/profiles.py tests/test_media_core_profiles.py.

`.venv/bin/python -m pytest -q tests/test_media_core_profiles.py tests/test_connections.py`

## ta-run

**Связать claim с одним допущенным запуском TranslationService** · W2-D · BLOCKED_BY_ACTIVE_DEVELOPMENT · async-worker · P0 · complexity 3/3 · risk high

Зависимости — pending:translator-agent:ta-snapshot, pending:translator-agent:ta-profile.

src/novel_harness/service.py create_run src/novel_harness/worker.py start_worker. 0727–29 меняют входы и воспроизводимость run. Нельзя самовольно стабилизировать параметры или выбирать другую методику.

Дождаться совместимой опубликованной линии либо явно выделенной владельцем стабильной границы. Реализовать выключенный по умолчанию адаптер поверх service с временным workspace, неизменным request→run журналом и корреляцией до создания. Соблюдать sample approval. При неопределённом результате reconcile, без автоматического повторного старта.

Приёмка. Два claim не запускают два run. Потеря связи после создания и авария до записи mapping восстанавливают тот же run либо требуют решения. Тест с локальным fake runner, штатный admission. При откате остановить выдачу, сохранить журнал.

Границы — src/novel_harness/media_core/dispatch.py src/novel_harness/media_core/journal.py tests/test_media_core_dispatch.py.

`.venv/bin/python -m pytest -q tests/test_media_core_dispatch.py`

## ta-state

**Спроецировать статусы и поддержанные команды остановки** · W2-C · SAFE_AFTER_CONTRACT_FREEZE · feature · P0 · complexity 2/3 · risk medium

Зависимости — pending:translator-agent:ta-fixtures.

src/novel_harness/service.py pause resume. Нет переносимого статуса прогресса с номером сообщения.

Сформировать локальный перевод статусов в v1, generation и seq, персистировать последний ack. Пауза до границы и resume через facade. Retry только разрешённым методом. Unsupported cancel вернуть явно. Никаких изменений recovery алгоритма.

Приёмка. Дубликат команды и старый seq игнорируются. Отложенная пауза не показана как завершённая. После обрыва и offline GPU нет нового запуска. В ошибке нет текста книги.

Границы — src/novel_harness/media_core/status.py tests/test_media_core_status.py.

`.venv/bin/python -m pytest -q tests/test_media_core_status.py`

## ta-conformance

**Проверить адаптер со штатным admission и MockProvider** · W2-E · REQUIRES_OWNER_COORDINATION · test · P0 · complexity 3/3 · risk high

Зависимости — pending:translator-agent:ta-run, pending:translator-agent:ta-state, pending:translator-agent:ta-publish, media-core:0142, media-core:0143.

tests/mock_endpoint.py MockProvider. Runner-only проба не доказывает путь через TranslationService.

Только после отдельного разрешения владельца на изолированный процесс TA и MockProvider. Связать адаптеры в явной однопроходной команде модуля. Проверить настоящий service против заглушки MC и loopback provider, получить receipt после restart. Зафиксировать точный entry point и версии для MC 0150. Не добавлять исключений в conftest.

Приёмка. Реальная граница валидации активна. Нулевые внешние вызовы, сохранённый run и receipt, отказ при отсутствии fixture. При несовместимости выключить точку входа и оставить mock-only режим.

Границы — src/novel_harness/media_core/__main__.py tests/test_media_core_exchange.py docs/media-core-adapter.md.

`.venv/bin/python -m pytest -q tests/test_media_core_exchange.py tests/test_media_core_contract.py`

## ta-admit

**Зафиксировать допуск конкретного адаптера и профиля** · W2-E · REQUIRES_OWNER_COORDINATION · deployment · P0 · complexity 2/3 · risk high

Зависимости — pending:translator-agent:ta-conformance, media-core:0150.

src/novel_harness/service.py TranslationService. Готовность пакета и mock не являются правом на inference.

После явного решения владельца сверить опубликованный SHA, архитектуру, контрольную сумму пакета, приватный workspace, права, лимиты и способ аварийного останова. Указать один разрешённый профиль и дату истечения допуска. Самостоятельно не запускать перевод.

Приёмка. Письменное согласование версии, узла и бюджета или blocked. Проверить выключенное исходное состояние, процедуру возврата, отдельное разрешение перед MC 0151. Не переносить экспериментальные настройки.

Границы — docs/media-core-admission.md.

`test -s docs/media-core-admission.md && git diff --check HEAD~1 HEAD`
