# Передача W0 · 26 декабря 2026 UTC

## Вердикты

- **W0_AUDIT_COMPLETE** для опубликованных срезов и указанной дельты TA. Включает независимые аудиты UI, RW и TA, сопоставление с backend, историей, контрактами и локальными испытаниями.
- **ARCHITECTURE_READY_FOR_REVIEW**. Архитектурные замечания исправлены. Согласование продуктовых расширений и прав остаётся у владельца.
- **APK_BACKLOG_READY** в пределах безопасной регистрации MC и RW. 79 новых карточек опубликованы с состоянием todo и Owner none. 10 TA pending отделены, это не APK IDs. Для всей тройки нет обещания полностью зарегистрированного реестра.
- **READY_FOR_W1** для разрешённых локальных работ от planning-базы. **READY_FOR_PARALLEL_EXECUTION** для независимых наборов после выделения совместимых рабочих деревьев с соответствующим реестром и проверки коллизий. Нет автоматического права на исполнение в основной ветке.
- **TRANSLATOR_COORDINATION_REQUIRED**. Локальные 0727–29, активная 0729, master опережает origin/master. До синхронизации ID и решения владельца нет claims и запуска TA.
- **BLOCKED_WITH_EVIDENCE** для автоматического сбора Narō вне разрешённой границы, выдачи новых TA ID, live inference и реальных операторских этапов. См. [наблюдение](../audit/release-watcher.md), [параллельную разработку](../execution/translator-parallel-development.md) и [допуски](../handoff/operator.md).
- **PRODUCTION_NOT_ASSESSED**. Владелец сообщает о запущенном MC. На NAS не выполнялось даже чтение. Папка Safe, установленный downloader и текущая схема требуют будущего осмотра.

## Контроль перед передачей

|Проверка|Наблюдение|
|---|---|
|pnpm exec apk lint --json, doctor, tasks --all --json в трёх planning worktrees|exit 0. Уникальных карточек соответственно 182 MC, 41 RW, 657 TA с архивом на опубликованном срезе. Doctor fail 0. Предупреждений 4/4/2. Ограничена глубина discovery и полнота определения quality. У обоих Go-проектов замечания о license и .env.example. Их исправление не часть W0.|
|python3 scripts/check-planning.py|182 уникальных ID, 178 строк implementation-plan, 18 базовых требований и A–G, links и граф валидны. Новые требования Reader не становятся принятыми автоматически по факту прохождения этого legacy validator.|
|Сопоставление manifest с карточками|89 уникальных refs, из них 79 APK и 10 pending. Проверены path по реестру и заголовки карточек, owner, risk, lane, stage, приоритет, контексты, steps, критерии, required verification, local Depends on, наличие cross-repo references и исторических done. Топологическая сортировка 17 уровней. Проверены 22 UJ. Замыкание 0173 совпадает с P0, у 0135 нет зависимости от TA.|
|Содержимое|git diff --check и список путей от каждой базы. Только docs/ и .tasks/. Нет изменений application, fixtures, lockfiles или deployment units. Старая закрытая 0101 получила только исправление вида внешних исключений. У активных задач diff W0 отсутствует. Изменения локальных служебных данных и восстановление описаны [отдельно](findings-and-resolutions.md).|
|Ветки|Повторные ls-remote после аудита, перед регистрациями и перед передачей. Основные SHA совпадают с [исходными](../00-baselines.md). Подтверждены TA master +14, изменённые 0729, config.yaml и progress, owner claude-0729. RW supervised-0034 остаётся doing у opencode-supervised. Никакого merge, stash, reset, принудительного push или переключения рабочих веток.|
|Граница доказательств|[Запущенные проверки](../00-verification-matrix.md). Команды новых карточек являются условиями будущего выполнения. Зелёный task verify, review или done за W1–W5 не заявляется.|

## Как повторить проверку

Сравнить во всех трёх checkout `git ls-remote origin HEAD refs/heads/main refs/heads/master refs/heads/stage refs/heads/planning/unified-media-library-w0` с `git rev-parse HEAD` planning checkout и указанным upstream. Проверить git status -sb, git worktree list и diff --name-only от полного SHA baseline. При изменении просмотреть diff и новые claims до продолжения. Сверить все новые номера также с локальными ветками, не только с origin. Затем повторить команды таблицы. Для JSON проверить уникальность ключей и ссылок, разрешить каждую зависимость через APK либо секцию pending, отсортировать топологически и сравнить parallelGroup с 1 + максимумом уровней новых предшественников. Не считать pending зависимость выполненной по тексту плана.

История по отдельным коммитам сохранена в Git. Список до финального коммита в [результате W0](worker-result.json). Последний SHA основной planning-ветки разрешается по содержащему документ коммиту и передаётся оператору после push. Ссылки на ветки [MC](https://github.com/HaidaDaniel/media-core/tree/planning/unified-media-library-w0), [RW](https://github.com/HaidaDaniel/release-watcher/tree/planning/unified-media-library-w0), [TA](https://github.com/HaidaDaniel/translator-agent/tree/planning/unified-media-library-w0).
