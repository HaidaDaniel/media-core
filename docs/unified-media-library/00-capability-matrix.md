# Возможности, пробелы и покрытие

Каждая строка наследует ветку и SHA из [срезов](00-baselines.md), точные пути, символы, ограничения и тесты из [MC](audit/media-core.md), [UI](audit/media-core-ui.md), [RW](audit/release-watcher.md), [TA](audit/translator-agent.md), [межпроцессной проверки](audit/cross-repository-integration.md) и наблюдения из [матрицы](00-verification-matrix.md). Уверенность высокая для кода и прямых испытаний, средняя для не воспроизведённых гонок, низкая для текущего состава NAS. ID без префикса здесь принадлежат MC.

|Срез до W0|Класс|Рекомендация и доказательство после W0|
|---|---|---|
|MC works, editions, links, notes, progress history|IMPLEMENTED_AND_VERIFIED|KEEP_EXISTING 0010–21,0045. Не строить второй каталог. Regression 0164.|
|MC immutable revisions, blob reuse, rollback, event dedupe|IMPLEMENTED_AND_VERIFIED|KEEP_EXISTING 0084,0088,0098. Проверять согласованный restore в 0115.|
|RW CLI + MCP 8 tools|IMPLEMENTED_BUT_NOT_INTEGRATED|INTEGRATE_EXISTING 0123/24. Один ID поддерживает обе стороны.|
|RW baseline trust и первая полная выдача|CONFLICTING_IMPLEMENTATION|REFACTOR_REQUIRED RW 0036–38. Counterexample 210 false additions, 0040.|
|Управление загрузкой MC|PARTIALLY_IMPLEMENTED|EXTEND_EXISTING 0118/19,0126–30. Не дублировать tick.|
|API главы доступен машине, reader нет|IMPLEMENTED_BUT_NOT_EXPOSED|EXTEND_EXISTING 0160–63 после поправки.|
|Входные данные вручную|PARTIALLY_IMPLEMENTED|EXTEND_EXISTING 0132,0182. Сохранить TXT, EPUB, PDF и карантин.|
|TA lifecycle и human final|IMPLEMENTED_NOT_VERIFIED на работающем узле|VERIFY_EXISTING штатным сервисом, отдельный допуск.|
|Общий fetch и publish из старого proposal|DOCUMENTED_ONLY|IMPLEMENT_NEW только тонкий adapter. Не использовать старые номера 0553–55.|
|MC approval на весь source, частичная публикация|PARTIALLY_IMPLEMENTED|EXTEND_EXISTING 0137–39,0145,0147. Корректный выбор одной главы важнее счётчика.|
|Поручение, worker auth, receipt, статус|MISSING|IMPLEMENT_NEW 0136,0140–44,0149–50 и pending TA.|
|Автоматизация перевода и mobile continuation|MISSING|IMPLEMENT_NEW 0152–59,0164–66,0171. Не смешивать с history.|
|Архив DB v2 без полного root|PARTIALLY_IMPLEMENTED|EXTEND_EXISTING 0114–16,0174. Отдельные права на backup.|
|RW CA и Hermes acceptance|PLANNED_EXISTING_TASK, BLOCKED|KEEP_EXISTING RW 0026,0032. Не выдавать за условие локального MCP.|
|Реальный Narō HTML без разрешения|BLOCKED|REJECT до подтверждения допустимого пути в 0134.|
|Текущие версии на Safe|UNKNOWN|NEEDS_MORE_EVIDENCE 0111. Доверять факту работающего MC со слов владельца, не версии.|
|Старое ограничение «без UI» ADR-0002/03|DEPRECATED в части, заменённой ADR-0009|KEEP_EXISTING Web и MCP. Ограничение reader ADR-0023 пока отдельно действует.|
|Публичный SaaS, видео, движок перевода внутри MC|OUT_OF_SCOPE|REJECT. Режимы CLI/MCP и другие виды медиа сохраняются.|

## Прослеживаемость 22 сценариев

Критерии в [сценариях](product/user-journeys.md), форма доказательств в [карточках](execution/apk-task-index.md). Вспомогательные функции не блокируют основной результат.

|UJ|Приоритет|Новые карточки и проверка|
|---|---|---|
|01|P0|RW 0035, MC 0121–24,0128,0133|
|02|P1|0132,0182,0160–61|
|03|P0|0122,0124,0128,0182 для выбора без ID|
|04|P0|RW 0036–38, MC 0123,0124,0128|
|05|P1|RW 0039, MC 0125,0127,0131|
|06|P0|0126,0129,0130,0133,0135|
|07|P0|0118–19,0126–27,0129–30|
|08|P0|0136,0140–47,0149–51, TA ta-snapshot и ta-run|
|09|P1|0143–44,0146,0150, TA ta-run с допуском sample|
|10|P1|0152,0154–59,0175–78|
|11|P1|0120,0153–55,0159,0164,0178|
|12|P0|0143,0146, TA ta-state|
|13|P1|0119,0127,0148,0155,0176|
|14|P1|0126,0137–38,0156|
|15|P0 / P3|0162–63 переключение, 0170 сравнение|
|16|P0 / P1|0160–63,0166,0171,0173|
|17|P1|0164–65,0171,0178|
|18|P2|0168–69|
|19|P1|0152,0157–59|
|20|P0|0122,0124,0128,0127|
|21|P1|0139,0148|
|22|P1 / P2|0148,0156,0169|

Отдельно P2 закладки 0167. Проверки срока и ресурсов W5 включают разрешённые накопленные данные. Индекс приоритетов ниже уровня сценария в manifest.
