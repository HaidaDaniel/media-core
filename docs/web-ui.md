# Web UI design

First-class MVP interface: React + TypeScript + Vite, same-origin Go API, no production Node server. Lightweight feature components and typed fetch client, route state and local React state; no mandatory global state framework or large design system. Basic CSS, semantic HTML and accessible controls. API contract: [application-contract.md](application-contract.md).

## Screens and ownership

| Screen | Content and daily actions | Task |
| --- | --- | --- |
| Library | Responsive list/card toggle; title/alias search, medium, consumption, intention, tags, rating; sort and count; matching edition badges distinguish completed from saved (advanced intention/tag/rating filters added in 0035) | 0031, 0035 |
| Quick add | Title, optional medium/language/URL/provider ID; preview candidates; choose existing, new edition under work, or confirmed distinct; title-only manual fallback | 0032 |
| Work details / related media | Titles/aliases, editions with individual states, notes; explicit source/adaptation/translation rows with direction, provenance and confirmation state; navigate source; propose/confirm/revoke/origin forms | 0033 |
| Edition details | Kind/language/publication fact and source, title correction/archive, per-unit progress, consumption, historical observations/corrections | 0034 |
| Edition personal panels | Intention, tags, references, notes (including work-scoped note selection), rating history and corrections, add-source link | 0035 |
| Recent activity | Personal changes and imported publication events with distinct labels, observed/recorded time, pending import binding and release list | 0036, extended by 0043 |

Routes: `/`, `/add`, `/works/:id`, `/editions/:id`, `/activity`, `/login`. Related media is a readable list in work/edition details, not a separate graph application. Before advanced work-detail task 0033 lands, library cards navigate directly to edition details and quick add shows a compact work/edition result.

Library filter state lives in URL parameters for refresh/back; debounce search without changing semantics, cancel obsolete requests. Counts reflect current filters before pagination. Show missing metadata as “Unknown”/“No rating”, not fabricated covers or source facts. Covers come only from an explicit, user-confirmed provider selection; a missing, cleared or unreadable cover uses a neutral placeholder (an image load failure swaps to it). Only candidates with a locally previewed, selectable image are returned. The “one confident match” label requires a score of at least 0.9; a weaker single result is shown as a possible match. Cancel aborts the in-flight discovery request. Search matches aliases and labels the match.

### Search and return navigation

Search and Tag apply together. Pausing between words keeps the space in
the input while the URL carries trimmed values. Changing a filter or sort
during **Load more** starts a fresh list and discards the old response.

Open a work or edition from the catalog and use browser Back to return to
the card. The current tab remembers the loaded range and card position for
up to 20 recent history entries. It requests fresh pages with the original
filters and page size. A full reload starts on the first page.

### Cards, tags and release checks

The library and work header prefer Russian, then English, then romanized
names and other available translations. Only the display changes. Original
Japanese appears in smaller type and **+N** opens the full list of names.
An untranslated title without a usable alternative keeps the original
visible below a neutral label. Format badges reflect editions or catalog
evidence. Manual tags retain independent filter links.

Open **Release Watcher** in the sidebar or **Подписки и проверки** in
Content for a fresh list of subscriptions, including unlinked ones. A card
badge means a saved binding, which can also be paused. The badge links
to the work’s **Последняя глава и журнал** panel. Opening it requests
the live status, recent checks and the last confirmed numbered chapter.
Times use the browser's time zone. The chapter is from the source, so
local files or translations may end earlier. Refresh reads the existing
Watcher snapshot without initiating scans, downloads or progress changes.

The title link covers the work card in both grid and list views. Edition links,
source credit and tag filters are separate native links. Cards share a common
height across rows. Full titles, aliases and the complete set of tags remain
available on the work page. **Work tags** edits the work itself, including
works with no edition. **Tags** on an edition still applies to that edition.

Open **Content → Release Watcher** to see the web service configuration for
the Watcher connection, MCP event sync and Narou Downloader. The session-only
status endpoint returns three booleans (`watcher_configured`,
`watcher_sync_configured`, `narou_downloader_configured`). This view makes no
network calls to the producer and cannot determine a separate worker’s settings
or whether it is running. **Library → work → book edition → Sources and monitoring**
shows the remote subscription, last success and next check when available.
**Activity** shows imported events. Look up a source in **Content** to see the
current revision, chapter inventory and download progress.

### Cover searches and confirmations

When creating a book through Quick Add, inbox or a new Narou binding, a checked
option sends titles to Shikimori after creation. Clear it to skip lookup.
The signed-in shell reports additions, ambiguous results and failures.
**Find titles & adaptations** retries this lookup on a saved book. Links
open the catalog record. **Читать на русском** and **Читать на японском**
open the corresponding locally available text at its first stored chapter.

**Find a cover** starts with the preferred title. Pick a saved alias or edit
the search field, then press **Search for covers**. A work with multiple
edition kinds offers those kinds. A work without a medium lets you choose
anime, manga or book for that lookup. Changing the search clears old choices
and replacement consent. It leaves titles and editions in the catalog intact.
The batch panel links to each unsaved work for manual searches.

A successful selection shows **Cover saved** with the work title in the
signed-in shell for five seconds. The batch row also retains its saved
state. The shared notification area holds the latest three messages and
allows dismissal. Quick Add distinguishes a draft pick from a saved cover.
It reports the attachment result even after navigation. A failed attachment
does not undo the work and its error has no dismissal timer.

## Interactions

- Quick add is title-first; optional edition details are inline. A URL-only or ID-only entry asks for a manual title if no local identity exists, without pretending to fetch it. Duplicate candidates appear before committing. An exact reference opens the existing edition; conflicting fields require correction. Creation retries keep the request_id until a definitive result.
- HTTP LAN origins are not secure contexts: `crypto.randomUUID` can be absent. The API client builds UUID v4 request ids from `crypto.getRandomValues` with correct version/variant bits and no `Math.random` fallback, so quick add, retries and session handling work unchanged at `http://media.home.arpa:8787`.
- Status/position are separate controls on the edition page and compact card where useful. Updating chapter 42 to 48 appends history. No implicit completed transition. Saved/planned is visibly distinct from in-progress/dropped.
- All forms keep user input on failure, show field errors, and handle stale revisions with reload/compare; never silently overwrite. Buttons are disabled while a request is pending; idempotency remains necessary for lost responses.
- A history drawer shows observed time and recorded time, old/current/superseded states, and explicit “Correct mistake” versus “Record new update”. No raw observation deletion button.
- Relation forms identify both editions and direction (“Anime is adaptation of manga”). Suggestions show “Proposed”; source claims show evidence. Confirm/revoke are deliberate actions with a reason for corrections.
- Release history and personal progress are separate. Binding an import selects a concrete edition and previews source identity. A release never marks a chapter read.

## Shared quality requirements

Every screen provides loading, empty, not-found, unauthorized/session-expired, retryable storage-lock and conflict states. Keyboard navigation, labels/focus and error associations are required; mobile at 360px must not overflow; desktop supports efficient list scanning. No screen requires a remote provider or LLM. Render notes as plain text, safe external links only. Responsive and error states are acceptance criteria in each UI task rather than a late cosmetic cleanup.

Session login and logout are in task 0030. Keep secret and CSRF out of persisted browser storage and build files; see [architecture security](architecture.md). The API client is the sole fetch wrapper and translates common errors. It does not reimplement domain decisions.

Implementation anchors: task 0030 creates `web/src/api/client.ts`; task 0033 creates `web/src/work/WorkPage.tsx`; task 0034 creates `web/src/edition/EditionPage.tsx`; task 0036 creates `web/src/activity/ActivityPage.tsx`. Task 0043 may edit the named work/activity parents and API release module to mount pending-import/release controls, with parent rendering tests. These are future file contracts, not files already implemented.

## Content library screens (task 0096)

The authenticated shell gains a **Content library** route at `/content`. It
reuses the existing application services through narrow browser-session
adapters under `/api/v1/library-browser`: source summaries, revisions,
translation versions/progress and download-job status are read-only, while
explicit user actions bind a source, request a download update, set automatic
policy, create a translation draft and import a named inbox entry.

Every browser route requires a live session; unsafe methods additionally
require the exact Origin and the per-session CSRF token, and bodies are strict
decoded. The machine Library API remains bearer-key and TLS/loopback scoped:
no bearer credential is accepted from, stored in or exposed to the browser.
Open a verified original or a published translation in the built-in reader.
Plain scrolling remains available alongside opt-in pagination. Saved positions,
bookmarks and personal chapter progress are separate. Review omissions before
exporting EPUB or TXT. Translation execution stays outside the browser.

The screen preserves the dark-first design system and cover grid, and shows
an explicit unavailable state when `MEDIA_CORE_LIBRARY_ROOT` is unset rather
than inventing source or chapter data. The typed web client includes the
`revision_conflict`, `not_ready` and `unsafe_path` error codes. Coverage:
Vitest component tests (`web/src/content/content.test.tsx`), HTTP auth and
strict-decode tests (`internal/httpapi/browser_library_test.go`) and a
Playwright smoke (`web/e2e/content.spec.ts`).

### Audit fixes (task 0100)

The screen was verified against the real Go binary and a real store, which
exposed wire and semantics defects, now fixed:

- The wire client mirrors the Go serialization one-for-one: `source_id` is
  the internal `content_sources` row id and `source` carries the external
  `{provider, id}` identity; `revision_id` replaced the invented `id`.
  Mutations send the identity the server actually resolves (external for
  policy, download jobs and external-translation import; internal for the
  machine translation draft) instead of `undefined`.
- Published, downloaded, translated and read chapter counts render from four
  distinct fields — the current revision manifest, the current inventory, the
  translation progress aggregate and the personal reading-progress record —
  and are never conflated. An edition content card loads
  `GET /api/v1/library-browser/editions/{id}` and lists only real
  `translation_versions` rows with their origin, so the UI never implies a
  translation that has no row.
- Import notices distinguish a published revision from a dry-run validation;
  quarantine is rejected by the server with its reason text and the screen
  surfaces that error verbatim. Duplicate candidates from the preview stay
  visible and are never silently merged.
- A download job always names real chapters from the current inventory; the
  request button is disabled when no inventory is readable, because the
  server requires at least one chapter per job.
- Use history to preview a correction or group reversal and confirm it separately.
  A concurrent edit can require a new preview. Reading a chapter leaves published
  content unchanged. Browser actions use a session and never require a bearer key.

## Reader renderer boundary (task 0233)

The original reader route remains
`/read/:edition/:provider/:source/:revision/:chapter`. `Reader` validates the
pin, fetches the session chapter endpoint, rejects mismatched revisions,
chapter numbers and missing digests, and owns the loading, empty, unavailable
and session-expiry states. It also owns the paged table of contents,
previous/next links, ArrowLeft/ArrowRight navigation, heading focus and retry
at the exact pin. None of these concerns move into a renderer.

`web/src/reader/renderer.ts` defines the small replaceable contract.
`RendererProps` receives a `VerifiedSection` (pinned edition/provider/source/
revision, chapter number, source digest and decoded UTF-8 text), the
previous/next chapter numbers from that same revision, `ReaderSettings`, an
optional starting `ReaderLocation`, and `onLocationChange`. A renderer displays
only the section body, treats text as literal data, reports visible logical
location changes and releases its listeners or objects on unmount. It never
fetches, navigates, writes progress or retains handlers after a chapter switch.
`Reader` accepts an optional `renderer` prop (default `plainRenderer`), so a
test or future engine can replace the paragraph view without changing routes,
chapter requests or stored state. Stale callbacks from an unmounted renderer
are ignored.

`PlainRenderer` is the default safe fallback. It renders each newline-delimited
paragraph, including blank lines, with a stable `data-paragraph-index`; literal
ruby-like markup, scripts, emoji and long Japanese/Cyrillic lines stay
escaped text. It observes scroll/resize only to report visible-paragraph
changes after initial layout and removes both listeners on unmount. It never
writes position or progress.

Logical locations follow the task 0164 anchor shape `(paragraph, offset)`.
`paragraph` is the zero-based index after splitting on `/\r\n?|\n/`, counting
empty lines. `offset` is a zero-based Unicode code-point offset within that
paragraph, clamped to its length (`Array.from` in the web client, `[]rune` in
Go); it is neither a UTF-8 byte count nor a UTF-16 code-unit count. The
coordinate is independent of viewport width, font size or renderer engine.

Currently functioning reader preferences are the device-local theme, font
size, line spacing and text width presets in `ReaderFrame` under
`media-core.reader.appearance.v1`; they apply immediately and survive reload,
while storage failure keeps session controls usable.

### Продолжение чтения

Позиция оригинала хранится на сервере. «Продолжить» в карточке открывает
последнюю сохранённую главу и абзац. «С начала» открывает первую главу.
Прямая ссылка открывает указанную главу. Читалка возобновляет чтение
только при совпадении источника, редакции, ключа главы и хеша текста.
После изменения текста откройте новую редакцию и подтвердите начало главы.
Вход на другом устройстве завершает предыдущую сессию.

Читалка ждёт паузу в прокрутке 450 мс и отправляет позицию с ожидаемой
версией. При переходе, скрытии или закрытии страницы она пытается отправить
остаток очереди. Закрытие браузера может прервать запрос. Сообщение
«Позиция сохранена» появляется после ответа сервера. При потере ответа
кнопка повтора использует тот же идентификатор. При конфликте запись
приостанавливается. Можно перезагрузить сохранённую позицию. Прокрутка
не отмечает главу прочитанной. В настройках устройства остаются только
параметры отображения.

### История изменений

Страница `/history` открывается из меню. Ссылки в карточке произведения и
списке изданий ограничивают журнал одним объектом. В адресе сохраняются
фильтры, включая группу и задание. Даты вводятся по местному времени,
правая граница интервала исключается. Страницы загружаются по запросу.
При смене фильтра незавершённые запросы отменяются. После повторного входа
по текущему адресу восстанавливается тот же набор фильтров.

В строке видны автор, канал, результат и доступные значения до и после
изменения. Кнопка подробностей показывает сохранённые названия, метаданные
задания и ограничения отмены. Неопределённый ответ Watcher остаётся
помеченным в хронологии. Просмотр и раскрытие строк ничего не записывают.
Лента `/activity` и журнал проверок `#watch` остаются отдельными экранами.

### Книга для внешней читалки

В открытой главе нажмите «Скачать книгу». Выберите оригинал или одну из
показанных публикаций этой главы, формат EPUB или TXT и диапазон до 128
позиций. «Проверить состав» показывает доступные главы и пропуски.
Чтобы оставить часть глав, снимите лишние отметки и снова проверьте состав.
Оригинал и другие переводы не добавляются взамен отсутствующих глав.

После проверки есть пять минут на подтверждение права выгрузки и согласия
с пропусками. При смене редакции или окончании сеанса повторите проверку.
Предел размера составляет 8 МиБ, включая разметку EPUB до сжатия. При
превышении выберите меньший диапазон. Файл передаётся браузеру, который
управляет сохранением. Выгрузка не меняет позицию чтения и не содержит
базу каталога, черновики, заметки или закладки.

### Страницы и прокрутка

По умолчанию глава открывается с обычной прокруткой. «Страницы» включает
постраничный режим. Нажимайте стрелки рядом с номером страницы или клавиши
←, →, Page Up и Page Down. При выделении текста перелистывание отключено.
Ссылки на соседние главы и оглавление остаются доступны. «Прокрутка»
возвращает обычный вид. Выбор запоминается на устройстве, если браузер
разрешает локальное хранение. При сбое загрузки режима остаётся доступен
текст главы.

### Отмена и две правки на одном издании

На странице издания раскройте «Глава и оценка вместе». Введите два новых
значения. Кнопка «Проверить изменения» показывает оба перехода. До
подтверждения данные остаются прежними. Если одно из значений уже записано,
используйте отдельную форму для второго. После сохранения страница обновляет
издание, историю и сведения о произведении. Ссылка открывает группу записей.

В истории у отдельной записи и у группы разные кнопки. Для групповой отмены
откройте группу по ссылке, если фильтр показывает лишь часть правок. Вместе
можно вернуть только явно сохранённый пакет главы или другого прогресса и
оценки. Окно показывает обратный порядок действий. Внешние действия нельзя
отменить автоматически. При конфликте проверьте данные заново.

Если ответ потерян, повтор в открытом окне отправит прежний запрос. После
закрытия окна проверьте историю перед повторным вводом. Исходные записи и
исправления ссылаются друг на друга. Фильтр сохраняется при обновлении.

### MCP access in history and work details

Open MCP on the history page to review a global write pause or assign
a profile to an active client by ID. Open MCP on a work to protect or
unlock that work. The panel shows recent access events separately from
library edits. Each decision has a confirmation dialog. Review the scope
again after a conflict. A failed status read is shown as unknown.
Web owners can resume writes and lift individual locks during a pause.
New installations allow full access. Existing jobs continue running.

### Review proposed progress and ratings

On the edition page preview a chapter and rating together. Choose
«Сохранить обе правки» to commit directly or «Предложить без сохранения»
to send a proposal. A lost response can be retried with the same ID.
Open «Предложения правок» in history to filter by status. Review the
original snapshot, proposer and expiration before accepting or declining.
Escape cancels a dialog before submission. A stale proposal cannot overwrite
a later manual edit. Applied proposals link to the saved history group
and its undo preview.
