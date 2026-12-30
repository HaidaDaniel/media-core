# Content library contract

Status: accepted architecture (ADR-0023); implementation is tracked by tasks 0084–0085 and is not
yet deployed. This document is the canonical, refined form of the approved proposal in
`docs/proposals/unified-media-library/`.

## Responsibility boundary

- media-core is the canonical catalog and the only writer of the library content store and of its
  own SQLite database.
- release-watcher detects publication updates and emits versioned events; it never writes content.
- narou-text-downloader acquires source bytes into a media-core-provided staging location; it does
  not write the canonical store.
- translator-agent fetches source revisions into its own disposable cache and publishes approved
  translation versions through the Library API; it never writes media-core's DB or canonical store.
- No SQLite file is opened over a network filesystem. The DB stays on the host's local disk.

## Configuration

| Setting | Holds | Constraint |
| --- | --- | --- |
| `MEDIA_CORE_STATE_DIR` | DB, owner secret, maintenance lock, artwork cache | Local disk only. |
| `MEDIA_CORE_LIBRARY_ROOT` | sources, translations, artwork, staging, inbox, quarantine, blobs | One root; may be a NAS mount when media-core runs on the NAS. |

`staging/`, `blobs/` and the final targets must be on the same filesystem so publication uses an
atomic `rename`. The library root and its parents must not be symlinks. Phase 1 uses an isolated
DEV scratch root; no NAS path is claimed.

## Identity

- Work and Edition are the existing catalog entities. `Source` is `provider` + `source_id`
  (canonical lowercase), bound explicitly to one Edition. No title-based binding.
- The v1 chapter alias is `(source_id, number)`, where `number` is a positive integer from the
  producer external id (e.g. `N2166FE/211` → 211). The canonical filename is `NNNN.txt`
  (zero-padded, width grows past 9999). The subtitle is metadata only and never changes identity
  or filename.
- Revision identity is `inventory_sha256` over canonical JSON of
  `[{number, filename, source_sha256}]`, using `json` with sorted keys and compact separators.

### Stable chapter keys and reading order (0120, ADR-0028)

Schema 22 assigns one opaque key per source and immutable numeric alias,
including every previously stored chapter. Identity is the internal source ID
and the key together. The external chapter reference starts unknown. A
confirmed binding is unique within a source and cannot be retargeted. Updating
a title or changing bytes at a known alias retains the key. A different
external identity at that alias or the same external identity at another
alias requires operator review. Stop the import of that mapping and retain
the last confirmed snapshot. Legacy publication has no external chapter
field and cannot independently detect source renumbering.

`Store.ChapterOrder(ctx, sourceID, revision, generation)` uses the internal
content source ID. Zero requests the latest generation. Use the returned
positive generation to pin subsequent reads. First publication and migration
project only actual members in numeric order. Insertion shares the content
transaction, so a failed publication cannot leave new aliases. A new revision
inherits previously observed labels for matching aliases, with numeric
ordering until a complete order is confirmed for that revision.

`Store.ConfirmChapterOrder` accepts the reviewed, complete sequence of
key/number pairs from the current source revision with its expected order
generation. It appends an immutable generation, preserving any earlier order
even if the inventory digest is unchanged. Replaying the same confirmation
is safe. A stale competing edit, unknown key, duplicate member, changed
binding or missing member aborts the entire operation. A fractional label
such as `1.5`, a volume, extra, prologue or epilogue can describe an existing
alias. Labels cannot mint a new member. `ChapterPlacement.NarouNumber`
returns an alias only for an exact numbered Narou chapter reference.
This projection issues no downloads and grants no provider permission.
The v1 inventory, machine reads and numeric reader links retain their existing
shape and ordering. The new order service has no browser editor.

On Linux amd64 with Go 1.27.1 the pre-change upgrade test failed because
the runner ignored a conflicting order table. With 0022,
`go test -count=1 -v -run TestChapterKey ./internal/library ./tests/contracts ./internal/app ./tests/migrations`
passed all five tests. Observed rollback to a populated schema 21, two
successful upgrades/reopens, stable keys through disappearance and return,
unchanged inventory and integer reads, independent order generations for
1.5 and extra, replay without duplication, atomic rejection of both identity
conflicts, rejection of unsupported fetches and export of keys and both
generations. Disposable state only. Restore the paired pre-upgrade snapshot
with the previous binary for rollback.

## Storage layout and de-duplication

```
<library-root>/
  blobs/<aa>/<sha256>            # immutable chapter bytes, content-addressed
  sources/<provider>/<source-id>/
    source.json                  # identity, edition binding, language, title
    current                      # file containing the current revision id (atomic replace)
    revisions/<inventory_sha256>/
      inventory.json             # version, chapters[{number,filename,source_sha256,title}], hash
      provenance.json            # request_sha256, downloader, source url, fetched_at, event ids
  translations/<edition-id>/<version-id>/{translation.json,chapters/,exports/}
  artwork/<work-id>/<artwork-id>.img
  staging/                        inbox/            quarantine/            snapshots/
```

Unchanged chapters are stored once as blobs and referenced by every revision that contains them,
so a new revision with three added chapters does not duplicate the previous chapters. Chapter
bytes are never edited in place; a changed chapter is a new blob. Revisions are immutable;
rollback repoints the DB and then `current` to an older revision without deleting history.
Deleted chapters are omitted/tombstoned in the new revision; their blobs and translations remain
historically addressable.

## Canonical writer and ownership

| Path | Writer | Notes |
| --- | --- | --- |
| `blobs/`, `sources/`, `translations/`, `artwork/`, `staging/`, `quarantine/`, `snapshots/` | media-core only | API/CLI-mediated; no external direct writes. |
| `inbox/` | operator (optionally via SMB) | media-core ingests only on explicit command/request. |
| media-core DB | media-core only | Authoritative for identity, bindings and current pointers. |
| release-watcher DB | release-watcher only | Not opened by media-core. |
| translator-agent cache/DB | translator-agent only | Source snapshots are disposable; translations publish via API. |

## Publication protocol

1. Validate request and write chapter bytes to `staging/<txn>/`.
2. Compute per-chapter and inventory hashes; write `inventory.json`/`provenance.json`; fsync.
3. Move chapter bytes into content-addressed `blobs/` (idempotent: existing blob with matching
   hash is reused).
4. Re-validate the staged inventory against the request.
5. `rename` `staging/<txn>` to `revisions/<inventory_sha256>` (fails if it exists; identical
   content is idempotent).
6. Commit the DB row in one transaction. The DB is authoritative.
7. Atomically replace the filesystem `current` pointer (temp + fsync + rename) only after the
   DB commit. A crash between 6 and 7 leaves the previous pointer in place; reconcile reports the
   mismatch and reads remain safe because they validate the revision manifest and blobs.
8. On any failure before 6, discard staging; the previous `current` and DB are untouched.

## Filesystem/DB reconciliation

- DB is authoritative for identity and the intended current revision; revision directories are
  immutable and self-describing.
- If the DB points at a revision whose directory or blobs are missing, the source is treated as
  needs-reconcile and reads fail closed until rollback or repair. Chapter reads validate the
  revision manifest and blob hashes on every access.
- The read-only reconcile pass checks both directions: every DB source and every historical
  revision, plus orphan source trees, orphan revision directories and unreferenced blobs. It
  never auto-adopts an untrusted directory or blob. `library reconcile --dry-run` reports them.
- A `current` pointer that disagrees with the DB is reported, never silently followed. The DB is
  authoritative; rollback repoints the DB first and then the pointer.

## Acquisition (M3)

MediaCore persists one acquisition policy per bound source (`manual` by
default, or `automatic`), a producer-observed remote chapter inventory, and
one exclusive acquisition run per source. A run holds a bounded lease so a
process that disappears is recovered as interrupted and its job is requeued
or failed within `max_attempts`; an expired lease is never left as a silent
overlap.

The local adapter is fixed: `node <configured script> episode` with the
downloader protocol v1 request/completion files under
`staging/acquisition/<job>/`. Request values cannot choose an executable,
argv or output path. The adapter validates the completion manifest v1
(version, request SHA-256, source identity, output directory, expected chapter
set, canonical filenames and per-file SHA-256, regular files only) before any
publication.

Validated chapters are merged with the source's current revision, refreshed
chapters replace their bytes, removed chapters are omitted, and one immutable
revision is published with compare-and-swap against the revision read before
the download. A conflict leaves the concurrent revision in place and the job
retryable. Old revisions and translations are never deleted.

Remote clients that cannot hand media-core a local staging directory use the
bounded result path instead: put each chapter body at
`PUT /api/v1/library/download-jobs/{id}/chapters/{number}` with
`X-Content-SHA256`, then submit the bounded manifest at
`POST /api/v1/library/download-jobs/{id}/complete`. Uploaded files are held
under `staging/results/<job>/`, validated with the same manifest rules, and
published through the same merge/CAS path. A whole book is never sent as one
JSON body. If the source moved after staging, the staged completion fails the
job instead of rebasing stale bytes; re-creating the same request resets the
failed job and clears its staging so current chapters can be uploaded again.

## Release Watcher reconciliation

`media-core acquire sync --from <envelope|->` consumes the same v1.0 event
envelope as `import releases`. It records each event id in
`acquisition_event_state` (terminal outcomes replay as no-ops; `unbound` is
retryable), updates `acquisition_remote_chapters` from identity-bearing
`release.added`/`updated`/`removed` releases, and creates one deduplicated
download job for missing, refreshed and removed chapter numbers. Count-only,
metadata and status events never invent chapter numbers. An event for an
unbound source is left `unbound`; no edition or source is guessed from title,
producer publication id or the producer's internal source id.

Release Watcher's initial baseline is silent, so initial whole-work
acquisition is an explicit `media-core acquire baseline narou/<id> --count N
--yes` request; subsequent events fetch only new/changed/removed chapters.
The manual/automatic per-source policy decides whether a reconciled job waits
for an operator or executes immediately through the same acquisition engine.

## Backup and migration

- Back up the DB (existing `VACUUM INTO` flow) and the immutable content (`blobs/`, `sources/`,
  `translations/`, `artwork/`, `snapshots/`) as two coordinated artifacts with matching time.
- Restore validates every blob hash and inventory hash before repointing; never restore a DB
  against a mismatched content root.
- Migrating roots = copy, verify all hashes, then flip `MEDIA_CORE_LIBRARY_ROOT`. Never move the
  DB onto the network share.

## Library API to storage mapping

The machine namespace `/api/v1/library` is a thin transport over the same
`internal/library` store and `internal/app` service the CLI uses; it never
writes a file or row directly.

| API operation | Persistent state |
| --- | --- |
| Bind source | `content_sources` row only; `sources/<provider>/<source-id>/source.json` is written by the first revision publication. |
| Publish revision | `content_revisions`/`content_chapters` rows, blobs in `blobs/<aa>/<sha256>`, `revisions/<inventory_sha256>/{inventory.json,provenance.json}`, then the `current` pointer. The database compare-and-swap on `current_revision` is the single winner under concurrency; an identical inventory is an `already_present` no-op. |
| Read source chapter | Verified `inventory.json` and blob; the response carries `X-Content-SHA256`. Missing or corrupt files fail closed as needs-reconcile. |
| Create translation version | `translation_versions` row (draft) and `translations/<edition-id>/<version-id>/` with `translation.json`. A repeated identical create returns the same version. |
| PUT translated chapter | Translated bytes in the shared content-addressed blob store; `translation_chapters` row with the bound `source_sha256`. The write is rejected once the source's current revision moved past the version's bound revision or the supplied hash differs. |
| Finalize translation | One transaction flips the version and its chapters to approved; an incomplete version is `not_ready`, an already-approved finalize is idempotent. Only the finalizer that wins the draft-to-approved compare-and-swap writes `translation.json`; a losing or failed finalizer never rewrites an approved manifest, and a failed winner restores draft. |
| Download job create/result | `download_jobs` stores only `{provider, source_id, missing_chapters}` plus the validated result manifest (numbers, canonical filenames and hashes). Chapter text is hashed and discarded, never stored in SQLite. |

API credentials live in `api_keys` (hashed token, scopes, revocation) and each
request appends to `api_audit`. Both tables travel in the normal database
backup/export; the immutable content root continues to be the coordinated
content artifact described above. Restoring a database against the same
verified content root keeps sources, revisions and translations readable; a
missing or mismatched root fails closed until reconciled.

## Compatibility with translator-agent

- translator-agent keeps its `original/` cache and existing `SourceImportRequest`/manifests.
- It fetches a media-core source revision over the Library API into a fresh local directory in the
  flat `NNNN.txt` format its importer validates, records the snapshot (`inventory_sha256`,
  `request_sha256`), translates locally, and publishes approved chapters as a new
  `TranslationVersion`.
- New chapters of an existing N-code become a new source revision instead of a conflict-only
  import. Changed chapters mark affected translations stale; nothing is silently overwritten.
- The downloader completion-manifest v1 contract is reused. Its chapter filename rule is refined
  to accept the canonical `NNNN.txt` (the current translator-agent validator expects `NNNN_`; the
  one-line relaxation is part of the translator-agent M4 task).

## Non-goals

LLM inference, translation pipelines, arbitrary command execution, built-in reader and remote
translation job queue are not part of media-core. They remain separate milestones.

## Manual inbox import (task 0095)

Operators may drop a named directory into `<library-root>/inbox/` and ingest it
explicitly; media-core never scans the inbox on startup or on a timer.

```sh
media-core library import --name <entry> --source <provider>/<id> \
  --language <bcp47> --title <title> --dry-run
media-core library import --name <entry> --source <provider>/<id> \
  --language <bcp47> --title <title> --apply
```

The `--name` is a single entry name: absolute paths, separators, `..`,
symlinks and nested directories are rejected. An entry must contain one or
more canonical `NNNN.txt` regular UTF-8 files and no other files. Validation
reuses the immutable staged revision path from task 0084, so an unchanged
replay is a no-op and unchanged chapter bytes are stored once in `blobs/`.
The source must already be explicitly bound; nothing is inferred from a title
or file name.

During CLI import, invalid entries are moved to `<library-root>/quarantine/<transaction-id>/`
with a bounded `reason.txt`. Nothing is served from quarantine and the
database is unchanged. No new migration was added: the revision manifest,
event state and existing audit surfaces already record the publication, and
adding a table would require editing `internal/app/export.go`, which is
outside task 0095's file ownership. A future task may add a dedicated import
audit table with its export registration.

0120 review regression, Go 1.27.1. After classifying an alias as extra
in B and rolling back to an older unconfirmed A, publication C must inherit
A's kind, label and external reference together. The separate global alias
reservation still prevents rebinding. A focused overlay reproduced an
incorrect fetch grant when the external reference came from B. After the
fix both the independent overlay and `go test -count=1 -v -run TestChapterKeys ./internal/library`
passed, including rejection of rebinding after rollback and rollback of
all chapter and alias inserts on a post-CAS failure.
### Session import confirmation (0132)

A signed-in browser posts `name` to `/api/v1/library-browser/import-preview`
for inspection. To publish, include `provider` and the external `source_id`
of a bound source in that preview. Check the returned destination edition,
current revision, title, language and duplicate candidates. Only a bound
preview contains `preview_id`. An older client can still inspect by name.
Refresh the client before writing.

POST to `/api/v1/library-browser/import` with the exact preview values for
`name`, `provider`, `source_id`, `edition_id`, `base_revision` (empty for
the first publication), `preview_id`, `language` and `title`. Set
`override_duplicates` only after reviewing the reported matches. A bound
`dry_run` validates without publication. The existing CLI commands keep
their own validation and quarantine behavior.

The digest covers the original TXT, EPUB or PDF bytes (up to 256 MiB), or
the ordered numbers and byte hashes of canonical directory chapters (up to
64 MiB total), the source row and metadata, revision and displayed duplicate
set. Title matching samples up to ten library results and up to 64 other
staged entries. This heuristic can miss matches. It never merges works.
The digest is a consistency check. Normal session write checks still apply.
Finish staging before inspection and keep the staging area private.

Confirmation re-reads the entry once and publishes the checked snapshot.
The source pointer, edition and library candidates are checked in the same
database transaction. A file arriving after this read needs a new preview.
A missing proof is rejected. On conflict, inspect the current source, then
review the entry again. Failed browser requests leave staged files in place.
If a response was lost, the same request against a still-current, verified
revision returns `already_present`. A newer revision is never replaced by a
historical retry. Use the existing recovery procedure for damaged revisions
or uncommitted staging after interruption.

### Choosing a staged book from a phone (0182)

Open **Content → Choose a staged book**. From a book's Work or Edition,
**Attach a staged book** carries the work and edition. **Open content**
carries the exact external provider and source as well. A link is only a
hint. The session reloads the edition and verifies those relationships.

1. Finish copying an approved TXT, EPUB, PDF or chapter directory into
   the configured inbox. Choose its label. The first inspection is read-only.
2. Search book titles and select the exact edition, or check a new title
   against the catalog and explicitly create a book. Possible matches
   require a decision. After losing a create response use **Retry book
   creation** to resend that decision with the same key.
3. Select an existing local copy or explicitly create a separate local
   source. This never remaps a monitored provider. The binding and catalog
   entry are durable even if a later import is interrupted. Recover through
   the Work or Edition before creating another entry.
4. Preview for this edition, review duplicates and confirm. A changed
   selection invalidates approval. On missing or changed input refresh
   the inbox and repeat the preview. A successful import links to the
   verified current original and to the corresponding Content view.

Session-only `GET /api/v1/library-browser/inbox` accepts no parameters.
It examines at most 64 immediate entries (plus one truncation check),
sorts eligible results by name and sets `truncated` when the directory
exceeds this bound. Stage small batches. No directory descent or extraction
runs while listing. Hidden, non-printable, path-like and outer-whitespace
names, symlinks, unsupported files and oversized single files are omitted.
Directories still need validation. Picker previews withhold excluded staged
names in duplicate warnings. Consent still covers the complete reported set,
so renaming a withheld match invalidates an earlier approval.
A listing returns only a safe basename
label, format and opaque handle per item. It carries no credentials.

Use `entry_handle` in place of `name` for both session preview and import.
The server resolves it within the current bounded listing on each request.
Size, modification time, format and name identify the choice. The separate
0132 confirmation binds actual bytes and edition even if those attributes
do not change. Only this final action publishes text. Existing explicit
name clients, CLI and bearer routes are unchanged. No schema change.

## Reviewed chapter publications (schema 30)

SelectChapter takes the edition, internal source ID, exact original revision,
stable chapter key, language, version, both reviewed SHA-256 values and
previous selection sequence. Zero means no previous selection. The store
verifies the pinned inventory and both blobs, then checks alignment, current
source and the previous selection under the SQLite writer lock. The actor
comes from trusted command context. The layer records the version origin
(machine or imported). The approved subset has its own immutable history.
A chapter in that history cannot be overwritten, even after supersession.
The other chapters remain editable while the version is a draft.

ReadPublishedChapter reads the head for sequence zero or an explicit
historical choice scoped by edition, source, key and language. It verifies
both pinned contents. A caller must compare the returned revision to the
current source before presenting it as current. Re-selecting an earlier
verified version appends a choice. Approval of an entire version still
requires the full inventory and does not select any chapters implicitly.
No new browser or machine route is exposed by this store change.

New imports distinguish the ordered set of chapter numbers and translated
hashes, plus optional same-source parent lineage. Missing original alignment
prevents selection until the imported text has been verified against the
source. Legacy identities remain NULL and are compared by chapter set.
A changed draft cannot silently satisfy a retry of the old input. No
translator run is inferred. To downgrade, restore the matching prior
database and library pair in isolation with its previous binary.

Local focused tests on Go 1.27.5 linux/amd64 passed with the race detector.
TestPublicationSelection exposed exactly one of ten chapters, retained
three choices after rollback, and rejected stale and corrupt content.
TestPublicationConcurrentChoice gave one winner and one conflict.
TestChapterPublicationsUpgrade retained legacy and machine records across
a failed migration and two successful passes. TestPublicationImportSiblings
previously returned the same ID for different input. It now keeps both.
TestPublicationExportAndRestore verified both versions after paired restore,
including the parent reference in the export and exact selected bytes.
These checks used synthetic books and temporary roots only. The candidate
and full command results are recorded under 0138 in docs/progress.md.
