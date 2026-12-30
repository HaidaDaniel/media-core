# Paired recovery rehearsal

## Offline evidence

Run `go test -count=1 -v -run '^TestPairedSchedule' ./tests/acceptance` on
Linux with Go and Python 3.12. Require both `=== RUN   TestPairedSchedule`
and its PASS. A zero-test run previously returned success.

The first focused run on 2026-12-30 took 0.071 s for the window including
capture and restart, 0.154 s from preflight through verification. These are
small local fixtures with synthetic unit transitions and disk topology.
The real CLI created a v3 pair and performed offline staging. The fixture
used two sources, three revisions, one translation with an edit and one
selected cover. With both originals inaccessible, the staged catalog
matched the expected rows and both Japanese revisions, the second English
source, edited Russian chapter and selected artwork bytes were readable.
A stale mount identity was refused.

A signal, failed listener check and missing archive volume preserved the
verified set. Recovery replayed the journal under a fresh coordinator.
Corrupt bytes, a mismatched library pointer with an updated manifest hash,
a v2 catalog and an occupied destination failed without replacing anything.

## Operator checklist

1. Keep the timer disabled. Review the [coordinator](deployment.md) and
   [v3 helper](backup-restore.md). Inventory running units, installed build,
   schema and current service configuration. Account for independent MCP
   and manual transfer processes. Retain a separate known-good pair.
2. Confirm trusted identities, service account ownership, independent
   physical storage and space for capture, staging and reserve. Recheck
   access, fixed service names, local listener health and transfer lock
   participation. Run the helper and coordinator preflight with scheduling
   off. A successful preflight does not establish recovery.
3. While the original state and library are still mounted, run the
   paired helper's `verify NAME` with retention preview only. It rechecks
   the original mount identities and creates a disposable staged pair.
   Preserve the matching verification record and manifest digest.

   After loss of either original volume, skip that helper. Do not
   recreate an original path or relax the identity checks. Locate an
   already verified set on the independent archive volume. Check its
   receipt and manifest digest against the retained record. On an
   isolated recovery host with dispatch disabled, run the matching CLI
   directly with `media-core restore <set>/snapshot --stage-pair <absent-directory>`.
   Keep the archive intact. This validates and stages a new private pair
   without opening the original state or library.
4. Confirm the staged receipt has dispatch disabled. Compare schema, rows,
   revision hashes, translated chapter and artwork against known values.
   Check both roots and their permissions. Never reuse mount identity
   from the failed disk. Provision a separately authorized target and a
   trusted fresh identity before any cutover. Keep secrets outside archives.
5. For an interrupted window check the persistent journal and coordinator
   status. Recover only the prior active set, confirm anonymous readiness
   and compare all timer states. A failed check leaves the previous
   verified set as the recovery point. Investigate before retrying.
6. Obtain separate operator authorization for installation, promotion,
   timer activation or actual recovery. Keep the former executable, matching
   state, complete library and configuration available together. If smoke
   checks fail, pause affected writers in the approved window and restore
   that matching set before resuming its previously active units. Keep
   external jobs and new scheduling off until independently verified.
   Do not open a migrated catalog with an older executable.

No live service, physical storage failover, retention deletion or
deployment was part of this rehearsal.
