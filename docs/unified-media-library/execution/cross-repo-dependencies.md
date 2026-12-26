# Producer, consumer и контрактные проверки

Семантика и обязательные примеры в [проекте протокола](../architecture/integration-contracts.md). Конкретные обязательные рёбра перечислены в [manifest](campaign-manifest.json). В каждой строке слева владелец wire и поставщик. Новая функция активируется после двустороннего теста. Работа по временной копии согласованных fixtures допустима раньше. Номера MC и RW в этом документе относятся к media-core и release-watcher соответственно.

|Шов и версии|Producer → consumer|Проверка и активация|Переход и откат|
|---|---|---|---|
|RW CLI/MCP events v1.0 → неизменно|RW существующие + 0035–37 → MC 0121,0123,0127|RW 0040, MC 0133,0135. Потеря cursor, пустая страница, replay и два consumers|Старые file/CLI сохраняются. Сначала RW backup и схема, прежний consumer до согласования. При restore новая сверка.|
|RW MCP control и новый inventory v1|RW 0038/39 → MC 0123–26,0128|RW 0040, MC 0133. Ранний consumer на stub. RW 0041 до MC 0135.|Договориться на 0121. Новые tools optional, запрет записи даёт read-only. Смешанное поколение не коммитить.|
|Downloader v1|Внешний закреплённый fork → MC 0087,0093,0118,0129|MC 0133 на protocol candidate, 0134 и 0135 отдельно для разрешённого пакета.|Нет нового кода или APK в fork. Сохранять предыдущую пару Node и verified package. При отказе только inbox.|
|MC machine v1 + exchange v1 (раньше отсутствовал)|MC 0136,0140,0141 → TA ta-fixtures, ta-snapshot, ta-run|MC 0149 fixture, TA ta-conformance, MC 0150 реальный adapter только с mock, 0180 disabled|Подготовить schema после approval. Сначала scope, deny by default, затем адаптер и согласование. При откате отозвать право и сменить epoch.|
|Результат v1, MC владелец wire|TA ta-profile, ta-state, ta-publish → MC 0141–43,0145–47|ta-admit и MC 0151 с отдельным бюджетом, MC 0173 читает. Negative — stale, returned hash, reissue, withheld sample.|Обе стороны знают fixture SHA. Сначала выключенный receiver, потом sender. Прежний Library API работает без worker, outbox сохраняется до reconciliation.|

Gate для pending всегда закрыт, пока владелец не выделил настоящий ID и не приняты его результаты. Поле status — срез регистрации. По ходу исполнения состояние читать из APK. Все версии пока ограничены контрактами текущего среза, совместимость следующего major — [отдельное правило](../architecture/integration-contracts.md).
