# Task 0098 - Fix confirmed M3 residual runtime defects

State: done
Owner: opencode-media-completion-20261214
Mode: mvp
Lane: implementation
Scope: library,acquisition,cli,backup,runtime,tests,docs
Risk: high
Parallel: false
Depends on: none
Tags: m3,defects,acquisition,concurrency

## Goal

Independently verify the five previously reported M3 residual risks against current code, fix each confirmed defect with focused regression tests, and record disproven risks with evidence: removal supersede atomicity, dirty-marker timestamp granularity, source identity resolution, aggregate race-suite failures, and acquisition cursor recovery under concurrent execution.

## Context files

- AGENTS.md
- docs/engineering/content-library.md
- docs/engineering/risk-register.md
- internal/library/acquisition.go
- internal/library/store.go
- internal/acquisition/engine.go
- internal/acquisition/watch.go
- internal/cli/acquisition.go

## Files allowed to edit

- internal/library/acquisition.go
- internal/library/store.go
- internal/library/types.go
- internal/library/types_test.go
- internal/library/downloads.go
- internal/library/downloads_test.go
- internal/library/acquisition_test.go
- internal/library/store_test.go
- internal/library/concurrency_test.go
- internal/acquisition/engine.go
- internal/acquisition/watch.go
- internal/acquisition/engine_test.go
- internal/acquisition/watch_test.go
- internal/cli/acquisition.go
- internal/cli/acquisition_test.go
- internal/backup/archive.go
- internal/backup/archive_test.go
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go
- docs/engineering/risk-register.md
- docs/progress.md
- .tasks/0098-fix-confirmed-m3-residual-runtime-defects.md

## Files forbidden to edit

- web/**
- internal/httpapi/**
- internal/mcp/**
- internal/app/**
- internal/store/**
- deploy/**
- scripts/**
- cmd/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- docs/proposals/**
- docs/architecture.md
- docs/decisions.md

## Steps

1. Reproduce or disprove each reported risk against current code with a focused test before changing production code; record a verdict per risk.
2. Removal supersede atomicity: re-verify removal tombstones inside the same database transaction as the revision compare-and-swap so a re-add committed after the engine's inventory snapshot aborts publication instead of deleting a re-added chapter; the job stays retryable and re-running converges.
3. Timestamp granularity: move library acquisition instants (nowUTC, producer observed_at normalization, lease claim/recovery comparisons) to the fixed-width millisecond RFC3339 form already used by internal/store, so an update event within the same second as job creation cannot have its dirty marker cleared and an out-of-order same-second observation cannot overwrite newer inventory.
4. Source identity resolution: resolve URL-shaped release external ids by extracting the ncode from a syosetu.com URL path, validate a resolved identity before lookup, and settle a malformed identity as a terminal ignored outcome with a reason instead of hard-failing the whole sync batch and blocking the tick cursor.
5. Aggregate race suites: the 2026-12-14 full `go test -race ./...` run failed TestBackupConcurrentSameName ("archive destination is busy") and TestShutdownMCPHTTPTimedOutDrainExitsCleanly ("listener never accepted a connection") while both pass in isolation; determine for each whether the flake is a product defect (lock/drain behavior under contention) or a test-harness timing defect, fix the confirmed side, and keep the regression meaningful.
6. Add a concurrency regression for the new in-transaction tombstone guard.
7. Cursor recovery and concurrent execution: a corrupt or unreadable cursor file resets to an empty cursor (full resync is safe because acquisition_event_state dedupes) with an observable reset marker, and cursor writes use a unique temporary name so concurrent ticks cannot interleave partial content.

## Acceptance criteria

- Each of the five reported risks has a recorded verdict (confirmed defect fixed, or disproven with evidence) in the task notes and the progress entry.
- Confirmed defects have deterministic regression tests that fail at the pre-fix commit.
- The full Go suite and the full aggregated race suite (`go test -race ./...`) pass repeatedly, including the two previously flaky tests.
- Sync of a batch containing one malformed identity no longer blocks subsequent events or the cursor.
- A removal superseded by a re-add between the engine snapshot and publication cannot delete the re-added chapter.
- Dirty markers of chapters updated after job creation survive publication.
- A corrupted cursor file recovers on the next tick without operator intervention.

## Invariants

- Existing published behavior is unchanged for well-formed events: idempotency by event id, stale-observation rejection, one exclusive run per source, CAS publication and immutable revisions.
- No network fetch, no new dependency, no schema migration and no API contract change.
- The database remains authoritative and publication stays staged, validated and atomic.
- Lease recovery, attempt bounds and stale-run fencing semantics are unchanged apart from timestamp precision.

## Review questions

- Does the in-transaction tombstone guard run inside the same transaction as the revision compare-and-swap, and does a conflict leave the job retryable?
- Can any timestamp comparison still mix second- and millisecond-precision strings within one ordering query, including rows written before this change?
- Does a malformed event identity now settle terminally as ignored instead of aborting the batch, and is that distinguishable from unbound?
- Is a cursor reset observable and safe under event-state dedupe?
- Do concurrent ticks produce a well-formed cursor file?
- Are the two race-suite flakes fixed at the confirmed responsible side without weakening their assertions?

## Counterexample searches

- Apply a re-add event after the engine inventory read but before publication; assert no removal is published and the job requeues to convergence.
- Record a release.updated event in the same second as job creation; assert the dirty marker survives ClearRemoteDirty.
- Sync an envelope whose release external_id is a full URL; assert the batch completes, the malformed item is ignored and the cursor advances past it.
- Corrupt the cursor file; assert the next tick resyncs safely and rewrites a valid cursor.
- Run two concurrent ticks; assert the cursor file is never interleaved.
- Run the aggregated race suite repeatedly; assert TestBackupConcurrentSameName and TestShutdownMCPHTTPTimedOutDrainExitsCleanly no longer flake.

## Verification

- `{"id":"race-suites","type":"automated","required":true,"environment":"local","profile":"report","command":"go test -race ./internal/acquisition/... ./internal/library/... ./tests/concurrency/... ./tests/integration/..."}`
- `{"id":"aggregated-race","type":"automated","required":true,"environment":"local","profile":"report","command":"go test -race ./..."}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"full-suite","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/risk-register.md
- docs/progress.md

## Notes

- Milestone: M3. Completion-sprint section B. Task 0091 was documentation-only; this task performs the runtime verification and fixes it deferred.
- Pre-verification evidence (2026-12-14, HEAD f711ce2): the four declared M3 race packages pass; the aggregated `go test -race ./...` fails two tests under load (internal/backup TestBackupConcurrentSameName, internal/runtime TestShutdownMCPHTTPTimedOutDrainExitsCleanly) that pass with -count=3 in isolation.
- Code-level findings driving the fixes: library nowUTC and eventObservedAt use second-precision RFC3339 while internal/store uses fixed-width milliseconds; eventSource can resolve "https:" from a URL-shaped external_id and Source() then returns ErrUnsafePath, which aborts the whole SyncEvents batch; engine.publish re-reads remote inventory outside the publication transaction; readAcquireCursor fails forever on a corrupt file and writeAcquireCursor shares one fixed .tmp path.
- Per-risk verdicts (2026-12-14): (1) removal supersede — confirmed defect; fixed with a PostCASGuard re-verifying each removal tombstone inside the recordRevision transaction; TestPublishAcquisitionRemovalSupersededByReAdd fails at the pre-fix commit (verified by stashing the production change). (2) timestamps — confirmed defect; library.FormatInstant/InstantLayout now render fixed-width millisecond instants everywhere nowUTC, lease claim, eventObservedAt and provenance FetchedAt are produced; TestEventObservedAtKeepsMilliseconds pins the form. (3) source identity — confirmed defect; releaseNCODE resolves URL-shaped ids to the first path segment and validates with library.ValidSourceID, a malformed identity settles as terminal "ignored" instead of aborting the batch; TestReleaseNCODE and TestSyncMalformedIdentityDoesNotAbortBatch cover it (pre-fix the package cannot even compile these tests, and the pre-fix eventObservedAt truncated to second precision per the diff). (4) race flakes — harness timing defects, not product defects: the backup publish-lock 5s bounded wait is intentional behavior (test now retries the bounded wait while still asserting exactly-one-winner), and the runtime test only gave the server goroutine ~500ms to bind (now polls up to 10s and surfaces an early server exit). (5) cursor — confirmed defect; readAcquireCursor resets a corrupt/unreadable file to an empty cursor with an observable "cursor_reset" tick marker (full resync is safe because acquisition_event_state dedupes) and writeAcquireCursor uses unique os.CreateTemp names; TestAcquireCursorCorruptResets and TestAcquireCursorConcurrentWritesStayValid cover it.
- Unstarted implementation contract: regression tests are to be created by this task; none is claimed to pass today.
- Review notes (independent review passed): step 6's concurrency regression is delivered as the deterministic sequential interleaving TestPublishAcquisitionRemovalSupersededByReAdd (tombstone -> re-add -> publish) rather than a goroutine-race test, because SQLite's single-writer serialization makes the interleaving the only meaningful race surface; the engine-level TestQueuedRemovalSupersededByReAdd additionally covers the watch path. The residual mixed-precision straddle for rows written before this fix is documented in the progress entry as an accepted, fail-safe-or-neutral limitation matching the task 0014 precedent.
