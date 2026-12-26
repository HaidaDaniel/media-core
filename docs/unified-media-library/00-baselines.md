# Воспроизводимые срезы · 2026-12-26 UTC

Все пути в аудите относительны к строке таблицы. Проверены status -sb, branch -a, worktree list, log, ls-remote --symref origin HEAD и heads. Корень /home/nodecall/projects/personal. У всех трёх один AGENTS.md. Рабочая ветка в каждом .apk-workspaces/uml-w0 создана от remote HEAD, без tracking основной ветки. Название planning/unified-media-library-w0 до начала отсутствовало.

|Код|Репозиторий и remote baseline|Рабочее дерево владельца в 19:40 UTC|Деревьев до W0 / remote heads|
|---|---|---|---|
|MC|[media-core main](https://github.com/HaidaDaniel/media-core/tree/6b61457269170cbc9554dae737641f93b47eb4dc) 6b61457269170cbc9554dae737641f93b47eb4dc|чисто, 0110 todo, opencode/supervised-0109 завершён|9 / 1|
|RW|[release-watcher main](https://github.com/HaidaDaniel/release-watcher/tree/f6c85a1f42b5939058a1f40b26d66a5bc7eac577) f6c85a1f42b5939058a1f40b26d66a5bc7eac577|чисто, отдельный opencode/supervised-0034 изменил карточку 0034 на doing, opencode-supervised|3 / 1|
|TA|[translator-agent master](https://github.com/HaidaDaniel/translator-agent/tree/766b77e112f597b31429ff22467cf58e67250cb5) 766b77e112f597b31429ff22467cf58e67250cb5|локально b9326a1857d8b2e115a692c36515411ba27e0a08 +14, изменены .tasks/0729…, config.yaml, docs/progress.md, doing 0729|32 / 31|

TA local-only 0727–0729 не публикуются. Никаких переносов owner diff. У MC и RW срезы из main, без незавершённых supervised-изменений. apk 0.6.6 у всех, MC/RW pin 773b69a, TA tag v0.6.6. При подготовке зависимостей pnpm через временную ссылку переадресовал локальные служебные пути в игнорируемых node_modules MC/RW. Ссылки и пути возвращены к собственным каталогам, проверен запуск CLI в обоих checkout, для W0 используются отдельные копии. Это не меняет manifests и locks.

## Регистрация

В установленном dist/core/tasks/index.js функции nextTaskId и createTaskUnderTaskLock берут max(active, archive)+1 с дополнением до четырёх цифр. task create пишет локальный Markdown. В help нет распределённого резервирования или cross-repo depends. .tasks/.apk.lock сериализует локальную операцию. Отдельная ветка не синхронизирует новые карточки с main. Сверять все новые ID с рабочими деревьями и remote перед выдачей и перед интеграцией. Только один регистратор. При совпадении разных карточек остановить интеграцию, сохранить обе истории, запросить согласование. Не перенумеровывать. TA уже имеет расхождение, поэтому только pending. У RW изменение 0034 не выделяет следующий ID. Не присваивать supervised slot. Политика INTERACTIVE применима только к так помеченным карточкам.
