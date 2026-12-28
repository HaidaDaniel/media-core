# Синхронизировать Media Core с Translator Agent после его установки на NAS

Backlog-Id: dd09c9d6-f6dc-46ed-9a68-84ec6155864a
Status: deferred

## Motivation

Сейчас готовые переводы приходится переносить вручную. После появления Translator Agent на NAS нужно связать оригиналы и переводы в существующих карточках библиотеки и видеть состояние обмена.

## Why not now

Вернуться к идее после установки и проверки запуска Translator Agent на NAS. При планировании сверить готовность обмена по задачам 0136–0151.

## Promotion criteria

- criterion-1: Translator Agent развёрнут на NAS и подтверждён его запуск

## Proposed outcome

Агент получает выбранные главы и их ревизии через API Media Core. Готовые переводы возвращаются к соответствующему произведению с указанием версии и языка. В интерфейсе видны состояние синхронизации и ошибки. Проверить на одной книге с уже импортированным переводом добавление новой главы и повтор обмена после перезапуска. Дубликаты не появляются, прежние переводы и прогресс чтения сохраняются.

## References

- docs/engineering/content-library.md
- docs/unified-media-library/architecture/integration-contracts.md
- .tasks/0150-require-the-real-translator-adapter-with-loopback-inference.md
- .tasks/0151-qualify-one-authorized-real-translation-and-publication.md
