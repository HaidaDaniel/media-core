# Границы и совместимость · проект

Владельцы публикуют небольшие golden fixtures и отрицательные варианты в своих пакетах тестов. Вторая сторона получает проверенную копию с SHA и указанием producer commit. Никакой зависимости build от соседнего checkout. Сопоставление карточек и порядка в execution/cross-repo-dependencies.md.

## RW → MC

Сохранить events schema_version 1.0, CLI и MCP list_events. Для новых tools согласовать именованную версию inventory v1 в structuredContent. Пример семантики — watch, publication, canonicalSource, generation, complete, observedAt, nextCursor, items с externalID, number при наличии, kind, title, order, updatedAt, removed. Не хранить cursor без имени producer, фильтра и watch. Пустая страница не сбрасывает checkpoint. При смене generation перечитать целиком. При неизвестном after или restore остановить автоматические последствия, перечитать полный каталог и bounded replay с dedupe. Периодическая сверка нужна даже при валидном cursor. Запись durable inbox предшествует продвижению checkpoint. Оба потребителя (metadata, acquisition) должны иметь подтверждение или durable pending. Неполный снимок не даёт права удаления и запуска backfill. При дубликате ID с иным содержимым остановить поток и предъявить расхождение.

Фикстуры — пустая страница, 1/211 → 211/211 без событий, новый 212, дубликат и иной payload с тем же ID, count-only, same timestamp, removed + re-add, перезапуск, потеря cursor, смешанные watch, partial scan. Сначала provider tests и capability detection. Прежний RW без inventory доступен для ручного импорта, кнопка полной синхронизации отключена.

## Downloader → MC

Сохранить narou-episode-download v1 и flat-utf8-txt-v1. Запрос задаёт идентичность, ровно запрошенные положительные номера и новый staging dir. Завершение содержит request_sha256, canonical filenames, lengths и SHA-256, без лишних файлов. Отдельные пробы на неполный результат, устаревшую ревизию, неверное имя, незавершённую публикацию и повтор. Нет автоматического fallback к альтернативному клиенту. Отдельная квалификация закреплённого пакета на разрешённом источнике.

## MC ↔ TA · proposed translation exchange v1

Владелец wire — MC, семантика возможностей и результатов — TA. Дополнительная группа scoped machine routes с отдельным минимальным правом на назначенные поручения. Обмен только loopback или проверенный TLS. Не расширять library:write для удалённого worker. Не принимать caller-controlled URLs, roots или shell. До утверждения RFC только file fixtures в тестах.

|Операция|Минимальные данные|Правило при повторе и ошибке|
|---|---|---|
|Advertise|protocol major/minor, worker, expiry, JA→RU, opaque profile/version, supported controls, limits|Профиль разрешает endpoint только внутри TA. Истёкшие возможности offline. Неподдерживаемая версия блокирует dispatch.|
|Request / claim|request ID, attempt generation, lease, source/edition, inventory digest, ordered chapter keys and source hashes, profile/version, language, intent nonce|Один действующий claim. Потерянный ответ сначала сверить. Никакой подстановки другого профиля.|
|Fetch|assigned revision + key, bytes, digest, length, local ordinal map|Проверить raw bytes, UTF-8, полноту. Недоступный snapshot → typed error. Не использовать latest.|
|Start / observe|request + generation ↔ run, seq, state, per-key complete/partial/error, safe reason, retryAfter, capabilities|Монотонный seq. Просроченный lease не означает завершение старого запуска. Переоткрыть mapping до retry. Pause requested отличается от paused. Cancel только при поддержке, иначе withdraw.|
|Submit / receipt|request, generation, run, key, bound hash, output length + digest + bytes, layer, quality, profile/version, context ref optional, adapter version|Один digest на ключ попытки. Повтор даёт ту же квитанцию. Несовпадение → conflict. Отклонить лишнее, повреждённое, пустое, без provenance. Никакой публикации по факту приёма.|
|Review / select|version, key set, expected selection and revision, actor, quality override reason|Только MC. Замечания требуют явной проверки, blocked и partial не публикуются. Сохранить прежний выбор. Старый finalize по-прежнему требует весь источник.|

Ошибки различают invalid input, unauthorized/forbidden, not found, stale/conflict, unsupported, busy/offline и internal. Сохранять текущую оболочку соответствующего API. Retry с ограничением только для явно временных ошибок. Replay тесты — 1,3,7 со сменой порядка, wrong hash, incomplete, unassigned, unknown profile, revoked scope, expired lease, lost receipt, double finish, stale source, missing quality, manual final, interruption и старый клиент.

В каждой линии выпускать сначала чтение и capability negotiation, затем совместимый producer, затем consumer за отключённым флагом. Для нового major поддерживать предыдущий минимум в течение перехода обоих концов и одного проверенного отката. Существующая v1 остаётся. При неизвестном required поле согласования отказ, необязательные расширения только по согласованному DTO. Строгим декодерам не присылать новые поля до переговоров. Сначала резервная копия, миграция владельца, consumer dry run, только затем запись. При откате заморозить новые операции, сохранить неразобранные receipts и возвратить совместимую пару data+binary.

Восстановление меняет внешнюю эпоху за пределами копируемой БД. Ротировать worker credentials, привязывать claim, статус, result и receipt к этой эпохе. До сверки журнала TA старые claims не выдавать заново. Проверить поздний пакет с тем же поколением и другим epoch. Для whole-book при обязательной пробе TA владеет waiting_sample, reject и approval, привязанными к snapshot и profile digest. Отозванное, просроченное либо изменившееся согласование не разрешает продолжение. Скрыть недоступный режим. Для RW при усечённом list_watches искать по подтверждённому ID через get_watch. Отсутствие в первых 200 не доказывает свободу ключа.
