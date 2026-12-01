# Filesystem contract — configurable library root

Status: PROPOSED. Phase 1 target is a scratch directory on DEV. The same layout is intended for
a NAS library root later, but no NAS path is assumed, created or verified here.

## Configuration

Two independent locations:

| Setting | Holds | Constraint |
| --- | --- | --- |
| `MEDIA_CORE_STATE_DIR` | `media-core.db` (+wal/shm), `owner-secret`, `maintenance.lock`, `artwork-cache/` | Local disk of the media-core host ONLY. Never a network filesystem. |
| `MEDIA_CORE_LIBRARY_ROOT` (new) | Immutable content + staging + inbox + quarantine | A single root; may be a NAS mount when media-core runs on the NAS, or a scratch dir on DEV. |

Rules:
- The DB and the library root may be different filesystems. All atomic operations happen inside the library root: `staging/` MUST be on the same filesystem as the final destination so `rename` is atomic.
- If the library root is a network mount, media-core must still keep its DB local; content writes go through stdout-then-rename on that mount.
- Symlinked library root or symlinked parents are rejected, matching current backup/artwork safety style.

## Directory layout

```
<library-root>/
  sources/
    <provider>/<source-id>/                     # e.g. sources/narou/n2166fe/
      source.json                               # stable identity, edition binding, language, title
      current                                   # file containing the current revision id (atomic replace)
      revisions/
        <revision-id>/                          # revision-id = inventory_sha256 (content-addressed)
          inventory.json                        # version, chapters[], inventory_sha256
          provenance.json                       # request_sha256, downloader version, source url, fetched_at, event ids
          chapters/
            0001.txt                            # stable NNNN.txt; subtitle lives in inventory/header
            0002.txt
  translations/
    <edition-id>/<version-id>/
      translation.json                          # language, source revision id, run id, status
      chapters/<number>.txt
      exports/<title>.epub|.pdf|.txt
  artwork/
    <work-id>/<artwork-id>.img
  inbox/                                         # manual drop (SMB-friendly, optional)
  staging/                                       # in-progress; same filesystem as targets
  quarantine/                                    # failed validation, never auto-served
  snapshots/                                     # backup manifests and pointers
```

Design notes:
- `sources/<provider>/<source-id>/` is the canonical original store, organized by provider and (implicitly) language via `source.json`.
- `translations/<edition-id>/<version-id>/` holds multiple translation versions per edition/language. Originals and translations never share a directory.
- Artwork stays content-addressed like today's `artwork-cache`, but library artwork is per-work and backup-able (metadata + bytes). The existing regenerable cover cache remains separate.

## Stable identity

- Source: `provider` + `source_id` (e.g. `narou` + `n2166fe`). Lowercased canonical form. Explicit edition binding in the DB (`content_sources.edition_id`), never inferred from a title.
- Chapter: `(source_id, number)`. `number` is a positive integer taken from the producer external id. Filename is `%04d.txt` (extend width for `>9999`). The subtitle is metadata only; renaming never changes identity or filename.
- Revision: `inventory_sha256` = SHA-256 over canonical JSON `[{number, filename, source_sha256}]`, computed with the same canonical-JSON scheme already used by translator-agent `artifacts.canonical`.

## Manifest formats (PROPOSED v1)

`inventory.json`:
```json
{
  "version": 1,
  "source": {"provider": "narou", "id": "n2166fe"},
  "language": "ja",
  "chapters": [
    {"number": 211, "filename": "0211.txt", "source_sha256": "<64hex>", "title": "..."}
  ],
  "inventory_sha256": "<64hex>"
}
```

`provenance.json`:
```json
{
  "version": 1,
  "request_sha256": "<64hex>",
  "downloader": {"name": "narou-dl", "version": "..."},
  "source_url": "https://ncode.syosetu.com/n2166fe/",
  "fetched_at": "RFC3339",
  "release_event_ids": ["evt_..."],
  "published_at": "RFC3339",
  "publisher": "media-core"
}
```

`source.json`:
```json
{
  "version": 1,
  "source": {"provider": "narou", "id": "n2166fe"},
  "edition_id": "edt_...",
  "language": "ja",
  "title": "...",
  "created_at": "RFC3339"
}
```

## Atomic publication protocol

1. Validate the request and write all chapter bytes into `staging/<txn-id>/` (fresh, empty, same FS).
2. Compute per-chapter `source_sha256` and `inventory_sha256`; write `inventory.json` and `provenance.json` in staging.
3. `fsync` each file and the staging directory.
4. Re-validate staged inventory against the request.
5. Move `staging/<txn-id>` → `sources/<provider>/<source-id>/revisions/<revision-id>` with `rename` (fails if destination exists; identical content is idempotent).
6. Atomically replace `current` (write `current.tmp` + fsync + `rename`) to point at `<revision-id>`.
7. Only after the pointer moves, update the DB row (revision, current revision, chapter index) in a single transaction. If the DB update fails, the filesystem revision exists but is not `current`; reconcile by retry/idempotency.
8. On any failure before step 6, remove staging; the previous `current` remains intact. Never partially publish.

Revision directories are immutable once published. Rollback = repoint `current` to an older revision (and update DB), never delete history.

## Changed sources

- Compare new chapter hashes with the current revision. New chapters → new revision containing old + new.
- Changed chapters → new revision with new hashes; affected `translation_chapters` become `stale`.
- Removed chapters → recorded in the new revision's inventory as absent/tombstoned; history preserved. Never silently delete a user-visible chapter or translation.

## Manual inbox and quarantine

- `inbox/` accepts operator-dropped files/directories (optionally via SMB). media-core only ingests on explicit command/API call; it never scans/executes automatically.
- Input must be outside `sources/` and `translations/`. Path traversal (`..`, absolute escapes, symlinks) is rejected.
- Invalid input moves to `quarantine/<txn-id>/` with a reason file; nothing is served from quarantine.

## Backup and migration

- Content backup = copy of immutable `revisions/` plus `source.json`, `translations/`, `artwork/`, and `snapshots/` manifests. Immutable revisions make incremental copy safe (`rsync --link-dest` or plain copy).
- DB backup stays the existing `media-core` `VACUUM INTO` archive flow; the DB and library root are backed up as two coordinated artifacts with matching timestamps.
- Migration between roots = copy to new root, verify `inventory_sha256` per revision, then flip `MEDIA_CORE_LIBRARY_ROOT`. Never move the DB onto the network share.
- Export/import of the catalog stays the existing JSON export; content export is EPUB/PDF/TXT per translation version, built on demand.

## Interop with translator-agent

- translator-agent keeps its own disposable `original/` cache. It fetches a source revision from the Library API into a fresh local directory in the flat `NNNN.txt` format its importer already validates, records the source snapshot (`inventory_sha256`, `request_sha256`), translates locally, and publishes approved results back as a new `TranslationVersion`.
- MediaCore never reads translator-agent's DB; translator-agent never reads media-core's DB.
- A network failure must not destroy a local run or an approved translation: translator-agent persists locally first and retries publication idempotently later.
