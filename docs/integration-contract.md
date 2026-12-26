# Integration contract

Status: the version 1.0 import is implemented (task 0042): Media Core stages file/stdin envelopes as immutable pending records, idempotently by `event_id`, with per-item results and no producer database access. Explicit binding of a pending record to an edition is a later task (0043). The Release Watcher contract is authoritative: https://github.com/HaidaDaniel/release-watcher/blob/main/docs/integration-contract.md.

## Principles

- Separate repositories and separate SQLite databases. Media Core never opens Release Watcher's database file.
- The interface is immutable, versioned JSON events, not shared tables.
- Import is idempotent by `event_id`; repeated reads/imports are no-ops.
- Release Watcher events describe publication lines (WN, LN, translation, mirror), not a merged title. Media Core must not merge editions while importing.
- Media Core may run without Release Watcher; missing events do not block the library.

## Release Watcher event input

Release Watcher exposes events as:

```json
{"schema_version":"1.0","ok":true,"data":{"next_cursor":"evt_...","events":[{"schema_version":"1.0","event_id":"evt_...","event_type":"release.added"}]}}
```

Media Core import rules for every event:

1. Require `schema_version` major `1`. An unsupported major stops the import with a clear error; it is not guessed.
2. Deduplicate by `event_id` before applying anything. A repeated event is a no-op.
3. A replay with the same event_id but a semantically different JSON payload is an identity conflict, not an overwrite (compare canonical JSON, ignoring object-key order and whitespace). Store the raw payload plus the typed fields needed for queries: event type, publication id, external work reference, release ids/numbers/titles/URLs, counts, source/detection times, work/edition hints.
4. Attach to an Edition explicitly. Import does not create a new Edition by fuzzy title match. If no edition is linked, keep the event as a pending `ImportRecord` without an active binding; the user/agent selects the edition. Binding/correction records are separate from the immutable event payload. A `ReleaseRecord` is projected only after linking.
5. Never sum release counts across editions. `release.added` count-only events keep `current_count`/`count_delta` and no invented numbers.
6. An event is not updated in place. Corrections arrive as new events or user annotations.
7. Deleting/pausing a Release Watcher watch never deletes Media Core history.

## Event types

| Release Watcher event | Media Core effect |
| --- | --- |
| `release.added` | Append release records; update known last release. |
| `release.updated` | Append a revision/observation; do not delete the old release. |
| `release.removed` | Mark the linked release removed only with authoritative evidence; keep history. |
| `publication.metadata_changed` | Record title/metadata provenance; do not silently rename a user edition. |
| `publication.status_changed` | Store source publication status; never overwrite the user's consumption status. |
| `release.count_changed` | Store count change; no invented chapter numbers. |

RSS/Atom events use opaque entry ids; they are scoped to a publication. Media Core must not assume numbering is contiguous or globally unique.

## Modern v1.0 event shape and acquisition reconciliation

The current producer emits both nested and legacy flat fields. Media Core
accepts both additively: `external_work_ref` or `external_work_reference`,
`release_id`/`release_number` or `releases[]`, and `detection_time` or
`detected_at`. Unknown fields remain in the raw payload. A modern event looks
like:

```json
{"schema_version":"1.0","event_id":"evt_...","event_type":"release.added",
 "external_work_reference":"ncode:N2166FE",
 "publication":{"source_type":"naro","original_url":"https://ncode.syosetu.com/n2166fe/"},
 "release_ids":["N2166FE/211","N2166FE/212"],
 "releases":[{"external_id":"N2166FE/211","kind":"chapter","number":"211"}],
 "current_count":null,"count_delta":null,"detected_at":"..."}
```

Acquisition maps `ncode:<id>` and producer `naro` to the canonical
`narou/<lowercase-id>` source; it never uses the producer's internal
`source_id`, `publication_id` or a title to guess identity. Only an already
bound `content_sources` row is eligible; otherwise the event is recorded
`unbound` and can be retried after explicit binding.

`release.added`, `release.updated` and `release.removed` update a persistent
remote chapter inventory. Reconciliation creates one deduplicated job with
missing chapters, refreshed chapters (producer update) and removed chapters.
Count-only events and metadata/status events are recorded but never invent
numbers. A Release Watcher baseline is silent (there is no baseline event);
whole-work initial acquisition is the explicit `media-core acquire baseline`
request over a known Narou count. Events are still deduplicated by `event_id`;
the remote inventory is ordered by the producer detection time so a replay or
out-of-order delivery cannot regress a newer observation.

## Import interface

Implemented local commands:

```sh
media-core import releases --from <release-watcher-json-or-export>
media-core import releases --from -            # stdin
media-core pending-imports [--limit N] [--cursor C]
```

- `import releases` reads the version 1.0 envelope from a file or stdin, validates the envelope and major before any write, and stages each event as an immutable pending record in its own transaction. The result envelope reports per-item outcomes: `imported`, `replayed` (a canonical-equal no-op), or `conflict` (same `event_id`, different payload). A malformed envelope or unsupported major writes nothing and fails; a partial import (one or more conflicts) prints the result and exits `3`.
- `pending-imports` lists the pending queue: imported events with no active binding, oldest first, keyset-paginated.

The import is a local file/stdin operation. There is no mandatory network connection between the two projects. An optional remote fetch is a future adapter, not a core dependency. Binding a pending record to an edition (`bind_import`) is implemented by task 0043.

## Media Core CLI JSON envelope

Planned stable envelope, analogous to Release Watcher:

```json
{"schema_version":"1.0","ok":true,"data":{}}
{"schema_version":"1.0","ok":false,"error":{"code":"not_found","message":"..."}}
```

Field names and error codes are English; human text may be RU/EN. Exit codes: 0 success, 1 runtime failure, 2 usage/input, 3 partial import with per-item results, 4 lock held. Shared services, HTTP mappings and CLI behavior are defined in [application-contract.md](application-contract.md); the incremental milestones are in [roadmap.md](roadmap.md).

## Content concepts (future contract, not a network API)

`ContentReference`, `ContentAsset`, `ContentProvider`, `DeliveryTarget` and translation links are documented in [domain-model.md](domain-model.md). They are local records/providers, not a public protocol. Any future provider adapter must be explicit, optional, time-bounded and provenance-recording. No delivery endpoint is part of the MVP.

## Versioning

- Consumers must ignore unknown additive fields. Unknown event types are stored as pending ImportRecords but not projected into release/progress state; the importer reports them.
- Additive fields are allowed within a major event/CLI version.
- Removing/renaming a field or changing its meaning requires a new major version.
- Media Core records the original payload and schema version so a later migration can re-project events without asking Release Watcher to resend them.
- A consumer must stop on an unsupported major version rather than silently dropping data.

## Non-goals

- A shared database or a second source of truth for Release Watcher watches.
- Automatic title-based merging of WN/LN/translations.
- Treating Telegram or any notifier as the event source. Events are the source; notifications are presentation.


## Reviewed compatibility and application boundary (2026-11-10)

Checked the upstream [version 1.0 contract](https://github.com/HaidaDaniel/release-watcher/blob/main/docs/integration-contract.md), blob `2ba629f7cb0a374cbd275fd2d9aab54b5fc3632c`. The producer may evolve; task 0042 must pin representative fixtures and recheck compatibility. No producer repository changes are needed here.

- Validate the entire envelope/major version before processing; validate each event before its transaction. A mixed valid/invalid batch reports per-item outcomes (exit 3); malformed envelope or unsupported major stops before writes. Bounds apply to file/stdin input too.
- Retain unknown additive fields and unknown event types. Unknown types remain pending/unprojected with a warning. Event IDs are dedupe keys; release IDs are scoped to publication. `dedupe_key` is producer provenance, not a replacement local identity rule.
- Import binding explicitly associates a producer namespace + publication_id with an edition. Once confirmed, later events for that exact source identity can bind deterministically. Conflicting maps stop that item; title/URL hints never create an authoritative map. The producer namespace is a configured stable name (default `release-watcher`), not an arbitrary network location.
- Rebinding revokes the previous binding/projections and creates replacements while preserving raw payloads and history. Two known publication lines can point to the same edition only after explicit confirmation; their counts remain labeled separately, never summed.
- Count-only and RSS sliding-window semantics stay as above. Publication status observations carry event provenance. Metadata changes remain sourced observations/proposals; they do not silently rename user titles or invent completion.
- Imported releases, publication counts and personal consumption/progress are independent. A release import never changes intention, rating or reading position. No source inactivity implies abandonment.
- HTTP/MCP accept bounded JSON batches through shared import services (task 0043); only OS-trusted CLI accepts a file path. Browsers/MCP cannot ask the server to open arbitrary paths or execute Release Watcher. Recent activity includes explicitly labeled imported events; the library still works if every external integration is unavailable.

## Translation and metadata boundaries

Translator Agent and future manga translators can be referenced using edition language, publication/content/translation_project references, tags and translation_of links. They own translation execution and assets; Media Core owns personal history. No OCR, image editing, acquisition, rendering or models are implemented. Optional metadata providers return provenance-bearing proposals, never silently accepted identities; manual entry remains reliable. See [domain-model.md](domain-model.md) and [application-contract.md](application-contract.md).

## Watcher consumer examples (0121)

The [first inventory page](../tests/contracts/release-watcher/v1/inventory-page1.json)
and [event page](../tests/contracts/release-watcher/v1/events-mcp.json)
are part of a synthetic example set.
Their [SHA256SUMS](../tests/contracts/release-watcher/v1/SHA256SUMS) file has
SHA-256 `3e5ead992dae313341e40b67f51b63e3edab65f55930c3ca6f20da97c66ff344`.
Review changes jointly before updating the checksums or copying examples.
No adjacent checkout, live connection or downloader is required.

### Existing event protocol

Producer reference is Release Watcher
[`f6c85a1`](https://github.com/HaidaDaniel/release-watcher/tree/f6c85a1f42b5939058a1f40b26d66a5bc7eac577),
`internal/app/dto.go` EventsResult and `internal/mcp/tools.go` listEvents,
toolResult and toolErrorCode. The CLI wraps the page in a 1.0 envelope.
The MCP result carries the page directly in `structuredContent`. The examples
omit JSON-RPC framing and the redundant text rendering. Require successful
tool completion before reading the result. The test adapter wraps the raw
page for the existing importer, preserving event JSON and unknown fields.

Use the configured producer and filter together with watch, publication
and source IDs. In this fixture `ncode:N1234A` selects the confirmed
`narou/n1234a` binding. A release ID such as `N1234A/212` is distinct from
all three local producer IDs. Reject mismatched binding, release or ncode
before projecting anything. The test adapter enforces the binding. The
existing generic import command may retain unbound events.

Check the effective decoded reference as well as the producer's spelling.
The legacy importer prefers `external_work_ref` over
`external_work_reference`. A conflicting short form can otherwise select a
different bound source. For this nested MCP example reject flat
`release_id`, `release_number`, `release_title` and `release_url` fields.
In particular, a flat number could turn a count-only event with empty
arrays into a chapter job. Retain separate compatibility for existing
file imports. These guards are part of the future consumer contract and
apply only to the test adapter today.

| Example | Expected observation |
| --- | --- |
| `events-cli.json`, `events-mcp.json` | Same ordered events at one detection time. The first is count-only. The second identifies chapter 212. |
| `events-empty.json` | Silent initial observation, or no new events. Retain the last acknowledged cursor. |
| `cursor-lost.json` | Unknown cursor. Stop side effects and reconcile inventory and bounded history before resuming. |
| `events-reappear.json` | A removal retains the identity. A later addition clears the tombstone. |

Read in producer order by detection time and event ID. Do not skip ties by
resuming from a timestamp alone. Acknowledge a page only after both consumers
have durable outcomes or recoverable pending work. Replaying divergent
payloads with one ID must stop at the import conflict before acquisition.
Current independent consumers do not supply a joint checkpoint. Durable
watch links and coordinated application are follow-up tasks 0122 and 0127.

### Proposed inventory v1 for Release Watcher 0038

This is a consumer contract candidate for `list_release_inventory`.
Production availability requires the producer, bilateral review and the
0040/0133 contract and process checks. Until then keep the existing event
import path and do not advertise inventory support.

Each example pairs request arguments with the relevant MCP result fields.
Use the existing snake_case convention. The first request supplies a
`watch_id` and limit of 1–100. Continue with the opaque `after` value and
the generation returned in the first page. Keep the binding, generation,
observation instant and total stable. Start over after a gap or generation
change. Inventory cursors are scoped separately from event cursors.

- `inventory-partial.json` has one observed release, a reported total of
  211 and `complete=false`. Such a scan cannot establish additions,
  removals or backfill. No identities can be inferred from the difference.
- `inventory-page1.json` through `inventory-page3.json` expose 100, 100 and
  11 entries in one authoritative generation. `complete=true` describes
  producer certainty. Publication also requires consuming through the empty
  final cursor and accounting for every identity. The total includes the
  returned tombstones. This first complete catalog is silent.
- Each item has a stable external ID, kind, label, order, removed state
  and optional update time. Only this numbered Narou fixture constrains
  the positive integer to the external ID suffix. Retain sparse order and
  tombstones. Other source formats require their own agreed mapping.

### Local evidence

Go 1.27.1 on Linux, disposable SQLite schema 20. The event-only probe
returned zero of 211 identities. With the separate test decoder,
`go test -count=1 -run '^TestWatcher' ./tests/contracts` passed. The
inventory round trips kept all 211 identities, and a partial, interrupted,
foreign or mixed-generation result exposed no baseline. An unsupported
major in the envelope or a later event left both stores and the queue empty.

The replay test stops after two metadata inserts and one count-only
acquisition receipt, then closes and reopens the database. Import reported
two replays. Acquisition replayed the first receipt and queued exactly
chapter 212 once. A second replay kept that job ID. Conflicting payloads
preserved the original. Removal and reappearance retained one remote row.
This verifies the existing import and acquisition services on fixtures.
The MCP decoder and cursor decision in these tests are examples only.

Verify the fixture bytes with
`(cd tests/contracts/release-watcher/v1 && sha256sum -c SHA256SUMS)`.
