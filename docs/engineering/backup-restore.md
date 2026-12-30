# Backup and restore

This document freezes the snapshot archive contract: task 0022 implements
the backup side and task 0023 the restore side, both against this
contract.

## Archive layout

An archive is one directory, published atomically:

```
<name>/
  media-core.db        the consistent snapshot database (mode 0600)
  manifest.json        the integrity metadata (mode 0600)
  artwork-cache/       selected cover bytes referenced by active rows (mode 0700)
```

The `artwork-cache/` directory is optional: it is present only when at least
one active selection has cached bytes. Archives written before task 0080
(`media-core-snapshot-v1`) contain only the two files and remain restorable.

The directory itself uses mode 0700. The name is a single path element;
without an explicit name the command supplies
`media-core-snapshot-<UTC timestamp>`.

## Manifest

The manifest is JSON with the marker `format: media-core-snapshot-v2` and
the fields:

| Field | Meaning |
| --- | --- |
| `created_at` | When the archive was published (UTC). |
| `app` | Build identity (version, commit, build time, Go version) of the binary that created the archive. |
| `schema` | Schema ledger version of the snapshot. |
| `db.name` | Fixed `media-core.db`. |
| `db.size` | Snapshot file size in bytes. |
| `db.sha256` | SHA-256 of the snapshot file. |
| `artwork.files` | Selected cover files with `name`, `size` and `sha256`. |
| `artwork.missing` | Referenced cache names that were already absent at backup time; recorded, never invented. |

## Snapshot semantics

- Concurrent publishers of the same archive name serialize on a `.media-core-archive.lock` file in the destination directory; it is an operational lock, not an archive.
- The snapshot is taken with `VACUUM INTO` while holding the **shared**
  maintenance lock, so normal writers may keep running. The snapshot
  contains every commit made before the `VACUUM INTO` finished, including
  commits that are still in the WAL; it is a consistent committed state,
  never a bare copy of the live database file.
- The snapshot boundary is the finish of the `VACUUM INTO`. The manifest
  never claims anything about commits made after that boundary; a later
  writer's work is simply not in the archive.
- The source database is opened read-only for the backup and is never
  modified by it. A source at a missing, pending or newer schema is
  rejected with the schema boundary errors; a missing source database, a
  symlinked source file, or a state directory locked by an exclusive
  holder (init/migrate/restore) fails before any archive work starts.

## Publishing and overwrite

- The destination must not be the state directory or below it: an archive
  is never published into the directory it backs up, so an overwrite can
  never reach a state file. The destination is resolved through symlinks
  before the check, so a link cannot redirect the publish into the state
  directory.
- The archive is staged in a hidden temporary directory inside the
  destination and published with a single rename: the archive appears as a
  complete directory or not at all. Every failure path removes the staging
  directory and restores any set-aside archive, so no apparently complete
  corrupt archive and no staging debris remain, and the source is
  untouched.
- An existing target archive is never replaced unless the caller passes an
  explicit overwrite; the refusal is reported as a conflict and leaves the
  existing archive byte-identical. Overwrite sets the replaced archive
  aside under a sibling `<name>.replaced-<timestamp>` name before
  publishing the new one, and the set-aside copy is removed only after the
  new archive is fully in place, so a crash at any point loses neither
  archive; a stale set-aside name, if ever left behind, is a complete
  prior archive.
  A publish that loses the race to a concurrent publisher is reported as a
  conflict.

## What is included and excluded

The archive packages the snapshot database, the manifest and only the
`artwork-cache/` files referenced by active `work_artwork` rows. Orphaned
previews, owner secrets, session material and TLS keys never enter the
archive. The selected cover bytes are user-visible state, not disposable
temporary data, so they travel with the snapshot. New cache writes are
bounded by the hard 64 MiB cap, which normally bounds archive growth; a
legacy cache left over the cap by an earlier build is archived as-is rather
than silently dropping a selection. If a referenced cache file is already missing at
backup time, the manifest records it under `artwork.missing` and the
database row still travels; the library shows a neutral placeholder after
restore until the user explicitly selects a cover again.

## Restore contract

Restore (task 0023) accepts an archive only when, in order: the archive
path is a directory (not a symlink) holding `media-core.db`, `manifest.json`
and, for v2, an optional `artwork-cache/` directory of regular files; the
manifest parses, carries `media-core-snapshot-v1` or
`media-core-snapshot-v2`, names the database file, and holds a positive
schema; the packaged database and every listed artwork file match the
manifest's size and SHA-256; `PRAGMA integrity_check` on the database
returns ok; the schema ledger matches and sits exactly at the restoring
build's current schema — an older or newer backup is rejected with the
distinct schema boundary error. v2 rejects extra artwork entries, symlinks
and a manifest/list mismatch. All of this happens before the destination is
touched.

The replacement then runs under the **exclusive** lifetime maintenance
lock, so any active shared-lock holder — a running serve, MCP or CLI
handle — blocks it with the locked error. A destination that already
contains a database requires an explicit force; without it the restore
fails as a conflict and leaves the destination byte-identical. The
validated snapshot is staged in a temporary file inside the destination
state directory (same filesystem) and replaces the database file with one
atomic rename. Before the old database's WAL sidecars are removed, restore
checkpoints the destination under the exclusive maintenance lock so an
acknowledged transaction that a crashed writer left only in the WAL becomes
part of the main file; the staged file is synced before the rename, and the rename is followed by a directory sync. The
 destination state directory is never cleared: the database file, its
 sidecars and the validated referenced artwork files are written, so an
 owner secret or any other state file is retained. A failure before publication — validation, staging, locking,
 checkpoint or rename — leaves the previous database usable with a
 distinguishable error and no staging debris. A directory-sync failure is
 reported after publication, when the restored snapshot is already in place.

## Complete data coverage (task 0047)

Scenario F (`tests/acceptance/backup_test.go`) exercises the contract
against the complete M5 dataset, not a subset: works with aliases,
editions, consumption, intention, progress with an explicit correction,
notes with a superseded revision, ratings, references, a confirmed and a
proposed relation, a confirmed origin, and the import/binding history. It
verifies, in order:

- a consistent backup taken while a second process keeps committing
  (the snapshot provably contains post-fixture commits and the snapshot
  boundary is respected);
- the archive holds exactly the database and the manifest for a fixture
  without artwork — no owner secret, no state file; the separate artwork
  backup test proves selected cover bytes travel in v2 and restore exactly;
- each invalid archive — a symlinked (traversal) database entry, a
  corrupted hash, a size-mismatching manifest, and a newer schema — is
  rejected with the right error **before** the destination is touched,
  leaving the destination byte-identical;
- the restore into a fresh isolated state directory retains the
  destination's own owner secret byte-identically with its 0600 mode,
  the state directory at 0700 and the database at 0600;
- the restored state re-asserts the complete fixture through the shared
  service, including retained history rows and their correction labels;
- the Web API and MCP report the same normalized state (ids and instants
  stripped) for the works list, a work detail, an edition detail, an
  edition history, work relations, and the activity feed;
- an active handle blocks the replacement with the locked error, and a
  refused overwrite leaves the destination byte-identical.

The readable export carries the same complete dataset: the export
registry is required to cover every live table in the schema ledger, and
`internal/app` asserts that invariant (`TestExportRegistryCoversSchema`).

## Retention of automatic archives

The timer-created prefix `media-core-auto-` and a `.verified` marker identify archives eligible for retention. `scripts/backup_retention.py` keeps the newest 7 daily, 4 weekly and 3 monthly UTC buckets, preserves the newest verified archive, and never deletes manual or unknown archives or symlinks. It runs only after a successful backup-and-restore smoke, under a bounded lock, and supports `--dry-run`. Retention bounds local archive growth only; it does not replace an independent copy on another physical medium.

## Offline paired capture (0114)

The default command above continues to write v2, even when
`MEDIA_CORE_LIBRARY_ROOT` is set. For an initialized content library only,
request a **v3** archive explicitly. This is an offline operation.

1. Stop serve, MCP, acquisition timers and all other writers. Pause manual
   inbox transfers and keep filesystems mounted throughout. Check the state
   and library directories against your installation. Use a fresh private
   destination on an independent volume with room for the database, selected
   covers, the entire persistent library and the manifest. Keep the previous
   verified backup.
2. Run the following command with absolute paths. The explicit library path
   overrides `MEDIA_CORE_LIBRARY_ROOT`. A missing root is an error.

   ```sh
   media-core backup create --with-library --state-dir "$STATE" \
     --library-root "$LIBRARY" --dest "$BACKUPS" --name "$NEW_NAME"
   ```

3. Accept only a successful response for the final archive with
   `format` equal to `media-core-snapshot-v3`. Never use hidden staging
   directories as backups. A busy state returns `locked`. Correct the source
   inconsistency or free space before retrying. If directory sync fails after
   rename, inspect the published directory and retain any set-aside copy.
4. Protect credentials, owner secret, environment files, TLS material,
   service overrides and mount configuration in a separate restricted backup.
   Keep secrets out of the library, including inbox and quarantine. The
   archive contains personal content and database records and needs private
   storage. It provides no encryption.
5. Continue existing verified v2 backups. Catalog restore rejects v3. Use
   the separate staging procedure below. Cutover needs a qualified rollback
   and explicit approval. Do not feed v3 into the existing rotation job.

The maintenance lock is exclusive from planning the file copy through
publication. The v2 DB and artwork fields remain. The same manifest now pins
`library.rows` for content sources, revisions, chapters, translation versions
and translation chapters, `library.directories` including empty folders,
and `library.files[]` with relative `name`, byte
`size` and `sha256`. The archived DB hash binds the actual rows, including
historical references and user changes. The sibling `library/` includes
blobs, sources, translations, artwork, snapshots, inbox and quarantine.
Staging and unrelated top-level files are excluded. Reject missing fixed
directories, symlinks, hard-linked files and special entries in the copied
trees. Keep library, state and archive separate.

The block estimate is a preflight check. Later write failures still abort.
The copy validates the staged revision inventory, provenance and translation
bindings, compares the source tree, bytes and SQLite file identity and data version again,
and checks staged files before publication. Bound sources without revisions
and unreferenced blobs left by draft edits are retained. This check cannot
coordinate an external writer ignoring the maintenance window. A hard kill
may leave hidden staging files. Never activate an archive based on their
presence.

### Local evidence for 0114

Go 1.27.1 on Linux, schema 20, disposable synthetic data. The initial
`TestBackupPairedLibrary` failed at the unrecognized flag (exit 2).
`go test -count=1 ./internal/backup ./internal/cli -run 'Test(Paired|BackupPaired)'`
then passed. Two revisions, a rewritten draft chapter and the inbox matched
the packaged bytes and database. Removing either a historical source blob
or the corrected translation blocked publication. Reinstating both allowed
the same name to succeed. Cancellation, truncated staging, concurrent DB
write, same-size inbox change with preserved mtime, added file and replaced
root all kept the prior archive. An open handle refused the exclusive lock.

Manual check with a freshly built CLI, disposable `init` and
`library reconcile --dry-run`, one six-byte inbox file and a separate private
state file. The ordinary archive held only DB and manifest. The paired
archive added library, matched the independently computed DB and inbox
digests and excluded the private state file. A symlink in inbox produced
`invalid_argument` without a final archive. No real NAS, model or restore
was exercised.

The initial aggregate check caught losing same-name requests reaching
pre-publication validation. Rechecking the target under the destination lock
before staging fixed the regression. The existing eight-publisher test passed
three consecutive focused runs without changing its assertions.

Independent review reproduced two additional cases on the first corrected
candidate. A replacement database at the same path left the old connection
valid, and an empty staged directory could disappear undetected. Rechecking
the database file identity and the complete directory inventory now rejects
both. Focused retry tests also covered a valid unaligned imported translation
and a missing translation manifest.

## Stage a paired v3 archive on an empty volume

Use an offline, trusted copy of the complete archive, including empty
directories. Hashes detect damage but do not authenticate its creator.
Keep the original installation, credentials and backups intact. Check the
mounted destination identity, free space for a complete copy, owner and
private permissions first. The command cannot identify the intended disk.
Use a private existing parent outside all state, content and backup trees,
with no concurrent writers or mount changes. Use clean absolute paths
without symlink components. The final name must be absent, even if empty.
Linux and a filesystem supporting atomic no-replace rename and directory
sync are required. Use a build matching the archived schema.

```sh
media-core restore "$ARCHIVE" --stage-pair "$RECOVERY_PARENT/trial-01"
```

1. Keep the archive immutable while staging. Never point services at the
   trial directory. This mode ignores live state and library environment
   settings. It rejects both `--state-dir` and `--force`.
2. The CLI copies into a private sibling, checks the exact v3 inventory,
   hashes, sizes, artwork, SQLite integrity and schema, then checks row
   counts, foreign keys, Reconcile, provenance and translation bindings.
   Valid unused blobs survive draft edits. An invalid content address
   stops both paired capture and restore. Retain any affected archive for
   investigation. Never discard the only copy of an edit.
3. On success require `ok=true`, `status=staged`, `dispatch_started=false`,
   the expected DB digest and both returned paths. One rename publishes
   `trial-01/state/` (database and selected covers), `trial-01/library/`
   and the original manifest as a receipt. This layout is for inspection.
   It is no longer an archive. Check historical and current chapters,
   notes and the latest edits before considering any service change.
4. On validation failure, stop and check the archive against a trusted
   independent copy. Retry only after correcting the cause. A hard stop
   may leave private hidden `.restore-pair-*` debris. Never activate it.
   If the final name exists after interruption or parent sync failure,
   preserve and inspect it. A repeat returns `conflict`. Use a new name
   for another trial. There is no automatic swap or cleanup of old roots.
5. Staging starts no workers and changes no service configuration. Archived
   policies, queue entries and API key records remain in the restored DB.
   Before a separately authorized cutover, keep timers and dispatch stopped,
   review pending jobs, restore protected settings separately and review
   credential rotation. Switch both paths together only after a verified
   rollback drill. Keep both previous paths available to revert together.
   NAS inventory, restore rehearsal and rollout are separate tasks 0111,
   0116 and 0117.

### Local evidence for 0115

Linux amd64, Go 1.27.1, schema 20, temporary directories and synthetic
data. Before implementation `TestRestoreStagePair` exited 2 on the unknown
flag. The following focused check passed after implementation.

```sh
go test -count=1 -run 'Test(StagePair|RestoreStagePair|BackupPairedLibrary)' ./internal/backup ./internal/cli ./tests/acceptance
```

With both original paths renamed away, the acceptance test read two
original revisions, the edited translation with its original binding,
current and superseded notes and progress history. Missing and same-size
damaged historical and edited blobs prevented publication. Even a wrong
current pointer with a matching new manifest hash failed reconciliation.
An inconsistent schema, bad DB digest, extra staging file, linked file
and missing empty directory also failed. Cancellation and truncation left
no final name. A competing empty directory survived publication refusal.
A retry into the absent name yielded exactly one pair. Selected artwork
survived, and capture refused a malformed orphan.

Manual CLI check with a fresh `go build -o "$BIN" ./cmd/media-core`,
`init`, `library reconcile --dry-run`, a six-byte inbox fixture, v2 and
v3 backups. Moved the original roots offline. Changing the archived fixture
from `manual` to `broken` produced `invalid_argument` and no destination.
Restoring the fixture and repeating the command yielded both roots, the
matching database SHA-256 and original inbox bytes with dispatch false.
The next attempt returned `conflict`. Separate v2 restore produced the
exact catalog bytes. Neither original path was recreated. No physical
disk failure, power cut, NAS, external source or inference was tested.

## Catalog v2 versus paired v3 scheduling boundary (0214)

`tests/acceptance/paired_window_test.go` freezes the scheduling boundary on
a disposable state with one selected cover, two source languages bound to
one edition, an updated chapter retaining its prior revision, an edited
translation and an empty library directory.

- The default `backup create` remains `media-core-snapshot-v2` even when
  `MEDIA_CORE_LIBRARY_ROOT` is configured. Its archive contains only the
  database snapshot, the manifest and the selected `artwork-cache/` files.
  It excludes every library tree (sources, revisions, content-addressed
  blobs, translation manifests and chapter bytes, inbox, quarantine,
  snapshots and empty directories). The database snapshot still carries any
  library rows that existed, so a v2 archive alone cannot reconstruct
  readable library content or satisfy `restore --stage-pair`. v2 takes the
  shared maintenance lock, so its capture succeeds while a serve or MCP
  handle is open.
- `backup create --with-library` writes `media-core-snapshot-v3` and holds
  the exclusive maintenance lock from planning through publication. An open
  serve, MCP or CLI handle makes it fail with `locked`, leaving no final
  archive, staging directory or `.verified` marker. A source missing a
  referenced blob also fails with no final archive or marker. A complete v3
  manifest records `library.directories` (including empty directories),
  `library.files` with relative names, sizes and SHA-256, `library.rows` for
  the five content and translation tables bound to the database digest, and
  `artwork` for the active cover bytes.
- After capture, `restore <v3> --stage-pair <absent-target>` validates the
  exact inventory, row counts, database digest, selected cover and content
  references before publishing `state/` and `library/` together. The staged
  pair opens offline with the original state and library paths absent,
  preserving the prior and current chapter revisions, both source languages,
  the edited translation, the empty directory and the selected cover. A
  corrupted blob in a scratch archive is rejected without publishing a
  target. An already-present destination is refused with `conflict`, and
  its contents, the original archive, the source state and a live MCP handle
  remain unchanged.
- The existing v2 timers, smoke verification and rotation must stay
  independent of paired capture. They use a shared lock that tolerates live
  writers, produce a catalog-only format and run without stopping services.
  A v2 success or its `.verified` marker proves only that catalog snapshot
  and must never authorize v3 rotation or stand in for a complete paired
  archive. A busy or failed v3 window must not suppress, replace or mark v2
  backups, and v3 archives must never be fed into the existing v2 retention
  job. Paired capture needs its own stopped-writer window, offline staging
  verification and separate verified-pair retention contract.

## Private v3 helper (0215)

Run `python3 scripts/paired_backup.py` with explicit absolute `--binary`,
`--state`, `--library` and `--dest` paths. Supply the expected `--state-id`
and `--dest-id` as decimal device:inode values and `--library-id` as
device:inode:marker, using the operator's trusted mount configuration.
Obtain these values once on known mounted storage. Never derive them again
from the visible paths during startup or a backup attempt. The destination
must exist, be owned by the caller and have mode 0700. Keep it exclusive
to cooperating local writers. No other writer may edit or remount these
trees during a run. Linux block devices must resolve through sysfs to
distinct backing disks for library and archive, including partition parents
and device mapper slaves. Unknown topology fails closed. Confirm physical
independence separately for virtual disks and storage arrays.

Append one of the following actions after the common options.

1. `preflight` checks roots, independent disks, fixed directories and free
   space for capture and verification with a reserve. It writes nothing.
2. `capture` repeats preflight. The coordinator must already have paused the
   required writers. The command uses the Go exclusive lock and creates
   a private `mc-pair-<UTC>-<nonce>/snapshot` without overwrite. Keep the
   returned set name. A failed or interrupted set is left for inspection.
   Writers can restart once capture finishes.
3. `verify NAME` checks the exact file inventory and SHA-256 digests,
   stages the pair using the Go CLI in a fresh private directory, checks
   both staged roots and their receipt and rechecks the archive. The Go
   CLI checks database integrity, table counts and library references.
   Missing covers prevent a verified result. The CLI recreates an empty
   `library/staging` outside the persistent manifest. Its contents must
   remain empty. A second verification repeats the trial. Each child has
   a one-hour deadline. The helper only reports status, reason codes,
   opaque set names and counts. A hard stop may leave private trial data.
4. Verification previews retention with three verified pairs kept by default.
   `verify NAME --keep N --apply-retention` repeats the full check and can
   expire only older matching pairs under the same advisory directory lock.
   N must be at least one. The just-verified pair is always kept.
   The separate capture and verification records bind the producer,
   volume, both source identities, set name, directory identities and
   manifest digest. Only exact canonical records match. Conflicts,
   partial sets, extra entries, links, damaged archives and v2 remain
   untouched. The records assume private storage and are not signatures.
   No helper action changes a service or timer.
