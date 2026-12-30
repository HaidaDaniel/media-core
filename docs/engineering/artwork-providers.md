# Artwork providers

Media Core supports manual cover search and optional post-creation book
discovery (ADR-0029). **Find missing covers** remains a manual picker. No page
render opens an outbound connection. Saved libraries render from SQLite and
the local image cache, with a neutral placeholder when a cover is missing.

Research date: 2026-11-24. Each endpoint below was checked with a live,
anonymous, read-only request. Terms and limits can change; a provider that
starts failing is isolated and never blocks the primary task.

## Verified providers

| Provider | Formats | API and docs | Live check | Limits and conditions | Attribution |
| --- | --- | --- | --- | --- | --- |
| Kitsu | anime, manga | `https://kitsu.io/api/edge/anime` and `/manga`, JSON:API, [docs](https://hummingbird-me.github.io/api-docs/) | `filter[text]`, `page[limit]` returned titles and `posterImage.medium` at `media.kitsu.app` | No published fixed rate limit; public GET needs no token; 429 is possible. Client uses one request/second, no background polling. | Link to the Kitsu work URL stored as `source_url`; provider shown in the picker and selection. |
| Shikimori | anime, manga, books (novels) | GraphQL at `https://shikimori.io/api/graphql`, [docs](https://shikimori.io/api/doc) | Introspection, an `animes(search: …)` query and the `mangas(search: …)` field return ids, names, `kind`, URLs and poster URLs | 5 requests/second and 90/minute; descriptive `User-Agent` required, no browser mimic. New posters are only in GraphQL, so REST v1/v2 is not used. | `source_url` is the Shikimori work page; provider shown in the picker. |
| MangaDex | manga | `https://api.mangadex.org/manga?includes[]=cover_art`, [docs](https://api.mangadex.org/docs/) | Search returned manga ids and `cover_art` relationships with `fileName` | ~5 requests/second per IP; TLS and non-spoofed `User-Agent` required; mandatory credit, no ads/paid access, and image requests must be proxied rather than hotlinked. Media Core credits MangaDex and proxies every image through the server-side allowlist. | Work URL stored as `source_url`; MangaDex is named in the picker and in this document. |
| Open Library | books | `https://openlibrary.org/search.json`, [docs](https://openlibrary.org/developers/api), [covers](https://openlibrary.org/dev/docs/api/covers) | Search returned work keys and `cover_i` values | 1 request/second unidentified, 3 identified with `User-Agent` and contact; no HTML scraping, no crawling covers, no bulk backend use. Client identifies itself and caches selected images locally. | Courtesy link to the Open Library work page stored as `source_url` and shown in the picker. |

### Compatibility check on 2026-12-28

Kitsu returns a nested `posterImage.meta` object alongside URL strings.
Only `medium` and the `small` fallback are needed. Shikimori redirects the
old `.one` API to a different host. Send GraphQL requests directly to `.io`
using `PositiveInt!` for the limit. When the thumbnail is WebP, try the
original under the same format, size and host restrictions. GraphQL errors
without results count as a provider failure even on HTTP 200.

For existing works, **Find missing covers** returns `work.id`, `work.title`
and `work.kind` for each row. Picking a preview sends that ID and the local
preview token. Only a successful save updates the card and the missing count.

### Book discovery on 2026-12-29

For web novels, light novels and books query Shikimori's GraphQL `mangas`
collection. Filter out comic records when choosing the novel. Search up to
three queries, five results each, using saved titles and trimmed subtitles.
Keep Open Library for the manual picker. For a unique exact novel, save
available Japanese, romanized, Russian and English aliases and up to 16
catalog links. Follow only explicit adaptation edges in the response.
A linked manga with the same original title may supply missing translations
and anime adaptations with the same original title or both the same
Russian and English titles. A missing field stays unknown.

## Optional, not enabled

- **TMDB** (`https://api.themoviedb.org/3`, [terms](https://www.themoviedb.org/api-terms-of-use)) requires an API key, a visible attribution notice and logo, and forbids caching content longer than six months. It remains a documented extension for movie/TV works; it is not wired without an operator-provided key and an explicit decision.
- Other sources require a fresh terms/rate-limit review and a new ADR before an adapter is added.

## Explicitly excluded

- **AniList** is not used: its rules restrict use by competing trackers.
- The former public **Jikan** endpoint is not used; no unofficial wrapper around a site's HTML is acceptable.
- No HTML scraping, no Google Images, no generic web search and no inference of cover data from arbitrary URLs.
- The server never fetches a URL supplied by a user. Only provider responses can name an image host, and only the exact allowlisted hosts above are accepted over HTTPS with bounded redirects, timeouts, bytes, dimensions and MIME types.

## What is stored

Each selection records provider, external id, source URL, attribution URL,
media kind, explicit user-selection flag, provenance and a local cache
reference in `work_artwork` (migration 0014). Image bytes live in
`<state-dir>/artwork-cache/` with a hard 64 MiB total cap, including every
protected selection, and a 2 MiB per-image cap. Unreferenced files are
evicted first; when protected selections plus a new image would exceed the
cap, the selection fails with a stable `cache_full` error instead of
deleting another cover. Selected bytes travel in v2 backup archives (see
[backup and restore](backup-restore.md)). `DELETE /api/v1/artwork/cache/clear`
removes bytes without touching selections; a missing file renders the
neutral placeholder. Re-selecting a cover rebuilds the cache entry.

## Resources

One request per provider per second, at most five provider results, at most
three image previews per search, at most five works per explicit batch, and
no background workers. Provider searches and preview fetches run in bounded
request-scoped goroutines (at most three at once); find-missing works are
processed in keyset order and return partial results with a timeout status
when the per-request budget expires. The budget is below the server's 30
second WriteTimeout, and the browser cancels the in-flight request with an
AbortController. Only candidates with a local preview are returned, so every
listed candidate is selectable. There is no image resizing or re-encoding:
the server decodes only the image header for dimension and decompression-bomb
checks and writes the original bounded bytes. This stays within the existing
systemd CPU, memory and I/O limits.

## Selection retries

A successful selection consumes the write permission of its in-memory
preview token. A retry cannot replace a newer choice. A fresh search
allows re-selection, including after cache clearing. A failed write can
still be retried within the token lifetime. Previews remain displayable
until expiration or eviction. Catalog lookup can report partial success
when titles and adaptations were added but a poster was unavailable.

## Undoing a selection

Undoing a first selection retires that selection. Replacing or retiring
a previous cover leaves its immutable selection details available.
A correction reuses the matching cache file in a new row with the
original provenance and manual flag. The server verifies the owner,
current selection, revisions, size, declared image type, decoded image,
provider, source URL and content-derived reference. A missing, evicted,
legacy unverifiable, corrupt or over-budget file gives
`prior_image_unavailable` with `picker_path` for the work or edition.
Choose a new cover on that page. Undo performs no fetch.

Selection, discovery with artwork, explicit cache clearing and undo use a
nonblocking advisory lock on the state directory. This covers the window
from reading the protected selections through publishing the database
change, including separate HTTP and MCP processes. Contention can be
retried. The lock cannot protect against file changes by outside tools.
Backups continue to carry only active images. An otherwise valid restore
may therefore leave older selections unavailable for undo.
