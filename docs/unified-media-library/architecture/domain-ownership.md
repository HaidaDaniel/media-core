# Владение, инварианты и изменение данных

Это целевая карта. «Новый» обозначает предлагаемые данные. Владение включает право на запись только через сервис владельца. Все новые идентификаторы во внешнем контракте — непрозрачные строки без смысла пути. API consumer не разбирает внутренние UUID. Изменение смысла ключа требует новой версии контракта.

|Сущность|Где и кто пишет → кто читает|Ключ и версия, ссылки|Изменение, отключение и восстановление|
|---|---|---|---|
|Work|MC app → catalog, UI, MCP, CLI|works.id, revision, aliases|Явное создание и коррекция с ожидаемой версией, не сливать по названию. Восстановить SQL.|
|Edition и отношения|MC app → catalog, reader, policies|editions.id → work, отношение с provenance|Статус отдельный для каждой линии. Не удалять при unwatch. Восстановить историю.|
|Источник|MC library → RW adapter, reader, TA|content_sources.id ↔ (provider,external_id) → edition, current revision|Подтверждённая привязка. Disconnect выключает sync без каскада. Повторная проверка по внешнему ключу.|
|Watch и публикация|RW app → MC adapter|watch ID → publication ID → RW source, поколение наблюдения новое|Желаемый режим MC, фактический статус и next_check RW. Перед изменением принятого извне watch спросить о владении. Unbind не purge. После restore сверить show.|
|Внешняя глава|RW release inventory → MC|publication + external_id, release.id и generation, ordered key отдельно|Полный снимок либо явный tombstone. Не выводить удаление из timeout. При повторном появлении сверить hash.|
|Внутренняя глава|MC library → reader, jobs|Сегодня source + positive number. Новый stable key ↔ source + внешний ключ. Номер старого API — неизменный alias, не позиция.|Дополнять без перенумерации старых ссылок. При конфликте ключей manual mapping. Restore mapping вместе с ревизией.|
|Ревизия оригинала|MC library, FS и SQLite → TA, UI|source + inventory_sha256, member key + source_sha256|Публиковать при совпадении expected current. Не переписывать bytes. Восстановить manifest и все blobs, вернуть pointer по БД.|
|Загрузка|MC acquisition → оператор|download_jobs.id, request_sha256, попытка и lease → source|Повтор доставки не новая попытка. Явный refresh отличать токеном. Истёкший run восстановить, старый результат отклонить.|
|Поручение перевода новое|MC app → worker adapter, UI|request ID, generation, selection digest, revision, profile version|Отзыв запрещает publication. Пауза ожидает ack. Не воссоздавать запуск по одному таймауту. Восстановить journal и сверить TA.|
|Исполнение|TA TranslationService → local worker и adapter|run_id + frozen manifest ↔ request + attempt|TA один решает resume и retry. Не изменять run после потери связи из MC. Сверить terminal status и final.|
|Профиль и glossary|TA config и workspace → adapter, MC видит только проекцию|opaque profile id + version, optional context reference + digest|Нет секретов и адресов в UI. Отзыв запрещает новую работу, ранее записанная provenance остаётся. Восстановить утверждённый профиль или ждать.|
|Перевод|MC library → review и reader|translation_versions.id, source revision, language, origin, run, member hashes|Проверенный результат отдельно от draft. Ручные изменения создают дочернюю версию, не затирать её повтором. Восстановить blobs и происхождение.|
|Публикация новая|MC app → reader, export, automation|edition + source + chapter key + language → immutable version + selection revision|CAS при проверенных hashes и актуальном источнике. Предыдущий выбор хранить, rollback ссылкой. При stale оставить явный read-only доступ.|
|Чтение|MC app → устройства и planner|edition progress history + новый anchor(chapter, version, hash, paragraph, offset), revision|Серверная версия, конфликт явно, перечитывание допустимо. При смене текста предложить начало главы. История отдельно от закладок.|
|Политика|MC app → bounded tick и UI|edition + source + revision, pause overrides|Один writer, default off. После restore заморожена до сверки, никаких автоматических удалений.|

## Множества и переходы

Не один статус на книгу. P — опубликовано по данным источника, D — когда-либо обнаружено, A — сейчас доступно и разрешено, O — байты загружены, V — хэш и принадлежность проверены. Стадии по ключу: обнаружена → доступна → queued → leased → staging → verified → published original. Ветка недоступна временно не равна removed. Пробел описан явным ключом или неизвестен. Count без списка не порождает ключей.

По конкретной паре глава и исходная версия: requested → claimed → running → partial → complete → accepted draft → reviewed → selected. Замечание качества, blocked, stale, paused, retry-wait, withdrawn и read — независимые признаки. Отображать отдельно «переведено», «есть замечания» и «доступно для чтения». Уже выбранные неизменные главы при добавлении других сохраняют исходную provenance. Использовать их в новом представлении только после проверки stable key и равенства hash, без подмены bound revision. Поздний результат другой ревизии сам никогда не становится текущим.

Пример порядка V1: prologue, 1, 1.5, extra-A, 4, epilogue. V2 переносит extra-A в том 2 и переименовывает 4. Order и title атрибуты snapshot. Внешний ключ тот же — сохранить историю независимо от места. Если поставщик даёт лишь перенумерованный ordinal и содержание изменилось неоднозначно, заморозить соответствие. В v1 положительные integer aliases, никакого округления 1.5. До расширения API такие записи только отображать как неподдержанные. Обновление — side table и новый versioned projection, не менять сериализацию старого inventory digest.
