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

The catalog has a single title search. **Filters** reveals the full set
of fields. The chips remove one condition at a time. A work tag replaces
the tag while retaining the title, medium, sort, page size and view.
Reset collapses the filters and focuses Search. A filtered miss offers
reset. An empty collection leads to Quick add. The phone grid fits two
covers per row. Unavailable covers use a local title initial.

Search and Tag apply together. Pausing between words keeps the space in
the input while the URL carries trimmed values. Changing a filter or sort
during **Load more** starts a fresh list and discards the old response.

Open a work or edition from the catalog and use browser Back to return to
the card. The current tab remembers the loaded range and card position for
up to 20 recent history entries. It requests fresh pages with the original
filters and page size. Focus returns to the original link or to the same
work if its edition disappeared. A full reload starts on the first page.

### Cards, tags and release checks

The listing already includes the consumption status and intention of each
edition. For example, an unread saved manga shows **Not started** and
**Saved** independently of a completed anime. Cards require no edition
detail requests. A missing status renders as **Unknown**.

The title link covers the work card in both grid and list views. Edition links,
source credit and tag filters are separate native links. Cards share a common
height across rows. Full titles, aliases and the complete set of tags remain
available on the work page. **Work tags** edits the work itself, including
works with no edition. **Tags** on an edition still applies to that edition.

Open **Content → Advanced tools and connections → Release Watcher** to see the web service configuration for
the Watcher connection, MCP event sync and Narou Downloader. The session-only
status endpoint returns three booleans (`watcher_configured`,
`watcher_sync_configured`, `narou_downloader_configured`). This view makes no
network calls to the producer and cannot determine a separate worker’s settings
or whether it is running. **Library → work → book edition → Sources and monitoring**
shows the remote subscription, last success and next check when available.
**Activity** shows imported events. Look up a source in **Content** to see the
current revision, chapter inventory and download progress.

### Cover searches and confirmations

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

The first action searches the catalog by title or alias. On phones this picker replaces the global search bar. Choose a book
edition and a copy by title, provider and language. A fresh edition check
confirms the source binding before displaying actions. Selecting a book or
source never starts a scan, download or translation. A staged book link
carries the confirmed edition. With no language in the file or edition,
enter the language explicitly. The advanced section retains direct lookups,
source binding, named inbox import and local connection flags. Switching
copies keeps unsaved translation text and requires explicit reattachment.

Every browser route requires a live session; unsafe methods additionally
require the exact Origin and the per-session CSRF token, and bodies are strict
decoded. The machine Library API remains bearer-key and TLS/loopback scoped:
no bearer credential is accepted from, stored in or exposed to the browser.
The reader opens verified original chapters. Remote translation execution
and arbitrary command or path input remain outside this screen.

**Import external translation** accepts chapter 1 only in the current
form. For the same edition, source, revision and language, an exact
repeat returns the existing version. Different text or chapter membership
returns a conflict. The form keeps the attempted correction. This path
cannot overwrite a previous import or publish a translation for reading.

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
- Reading progress is only displayed; no browser action mutates published
  content implicitly, and no bearer credential appears in any browser flow.
