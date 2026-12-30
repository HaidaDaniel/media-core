# Shared application and adapter contracts

Target v1. DTO names below freeze behavior for parallel implementation. Task 0007 freezes the Go types and fixtures: `internal/app/contracts.go`, `internal/domain/values.go` and byte-canonical files in `tests/contracts/fixtures/`; the two envelope examples below are pinned to those fixtures byte for byte, and the stable code-to-HTTP-status/CLI-exit mapping is frozen in `internal/app/contracts.go`. Domain invariants are authoritative in [domain-model.md](domain-model.md).

## Common DTOs and errors

IDs are opaque random UUID strings. Instants are UTC RFC3339; unknown values are JSON null, never zero/empty strings invented as facts. `WorkView` contains work ID/revision, active titles, work tags and edition summaries. Both it and the library work cards return `tags` as an array of active normalized work tags. Edition tags stay on their editions. A tag alone can find a work without editions. Edition filters still require a matching edition. `EditionView` includes kind/language/revision, titles, consumption/intention/publication with source, progress-by-unit, rating, tags, references and notes; unavailable collections are empty, unknown scalar facts null. Relationships and history are paginated separately. Work cards preserve which edition matched; no mixed-edition filter matches or aggregated ratings.

```json
{"schema_version":"1.0","ok":true,"data":{"items":[],"next_cursor":null,"total":0}}
```

```json
{"schema_version":"1.0","ok":false,"error":{"code":"conflict","message":"Record changed; reload before retrying.","details":{"current_revision":8},"retryable":false}}
```

Errors: `invalid_argument` (400), `not_found` (404), `conflict`, `identity_conflict`, `duplicate_candidate`, `cycle_detected`, `revision_conflict`, `not_ready` (409), `unauthorized` (401), `forbidden` (403), `rate_limited` (429), `locked` (503/retryable), `schema_mismatch`, `storage_error`, `config_error`, `internal_error` (500), and `unsafe_path` (400). The three Library API additions are frozen here: `revision_conflict` is a failed source compare-and-swap or a translation bound to a superseded source revision, `not_ready` is an incomplete source revision or translation version, and `unsafe_path` is a rejected traversal, absolute path, control character or symlink escape. CLI uses exits 0 success, 1 runtime/config/storage, 2 invalid input or conflict, 3 partial import, 4 locked. Logs go to stderr; stdout contains one JSON document or MCP protocol messages only. Expected domain failures in MCP are typed structured tool results marked isError, not disguised successful results; malformed MCP messages use protocol errors.

Lists use opaque seek cursors tied to query/sort, default 30/max 100, stable ID tie-breaker, total counts before pagination. Reject cursor/query mismatch. Filters: query, kinds, consumption (including unknown), intention, tags, minimum rating and publication. AND between filter dimensions, OR within supplied values; edition-related predicates must match the same edition. Work tags OR that edition's tags can satisfy the tag predicate. Sort: title, updated_at, rating, created_at; missing ratings last. Activity is ordered recorded_at descending then ID, displaying observed_at separately. Initial filters use normalized text, no provider calls.

## Mutations and transactions

Every app mutation accepts `{request_id, actor, expected_revision?, ...payload}`. Required random request_id is an idempotency key scoped to operation; store canonical request hash and result in the **same** transaction as changes. The V1 actor keeps the original principal and asserted origin for display and replay. The web handler supplies its local actor. MCP actor fields are client claims. Exact replay returns the stored result, including after a timeout/restart. Same key with different payload returns conflict. Failed validation does not reserve a key. Results and keys are retained in backups for MVP (no premature expiration).

### Transaction attribution

Authenticated browser sessions and MCP HTTP share the owner identity. Local
MCP stdio has the owner's local access. Each reports `shared_owner` and its
own channel (`web`, `mcp_http`, `mcp_stdio`). The scoped machine API uses
the verified key's non-secret ID. CLI handlers without a parent context call
`commandContext()` once on the selected command path and pass that context
to the service. They represent a local process. Startup recovery runs as
the system. An unmarked entry reports unknown. Model name, clientInfo,
claimed principal, request headers and group labels never grant rights.

`domain.ChangeFrom(ctx)` returns a copy. One command or explicit batch
shares a random 26-character attempt ID and a separate 26-character group
ID. Imports retain the transport and mark import origin. Scheduled automation
keeps its automation origin when importing. The values travel with the
request through service and store calls. They stay outside V1 JSON and
payload hashes. A new call receives fresh IDs even for a retry. A journal
hit returns the original result and must add no group or event. Unrelated
commands never share a group by proximity or client label. Task 0198 owns
durable event recording.

Existing-entity mutations require expected_revision; a same-value no-op succeeds without increment. All child changes bump owning edition/work revisions as applicable. One use case commits once: create work+initial title+optional edition+references; progress/status observation+audit+revision; confirm/revoke relation+cycle check; import event+binding/projection; mutation response/idempotency. Batch import uses one event per transaction and per-item results. Errors roll back the event, never leave a half-created work. Retry prompts must reload revision; a frontend must not silently replay changed intent.

`ResolveAddition` returns one of `ready`, `existing`, `candidates`. Title-only manual creation is always possible. For candidates it returns candidate IDs, evidence, request fingerprint and expiring token. `CreateLibraryEntry` requires choice `use_existing`, `add_edition` or `create_distinct` when candidates were found. Recompute candidates in the write transaction; token/request/candidate changes return conflict. No metadata enrichment is required. An exact identity match with contradictory kind/language/work is an identity_conflict, never an ignored field. New references for a known edition use AddReference.

Suggestions (titles, metadata, origin/relation proposals) include provenance and `state:proposed`; confirmation is explicit in all adapters. A provider-neutral future proposal is `{target?, titles:[], edition_hints:{}, references:[], relations:[], provenance, warnings:[]}`. It cannot write confirmed facts by itself. MVP accepts manual data and relation proposals; it does not implement provider fetching or a proposal workflow engine.

## HTTP route ownership

All paths below are relative to `/api/v1`. JSON-only request bodies, unknown mutation fields rejected, bounded values; same service validation applies after decoding. Authentication applies to every library endpoint.

| Task | Endpoints | App services |
| --- | --- | --- |
| 0024 | POST/GET/DELETE `/session` | Owner login/session/logout; transport only |
| 0025 | GET `/works`, `/works/{id}`, `/editions/{id}` | SearchLibrary, GetWork, GetEdition |
| 0193 | GET `/library-browser/watch/overview` | Owner session. Items, total, truncated, optional issue. A local link requires the current binding, subscription ID, publication and canonical Narou code. |
| 0193 | GET `/library-browser/editions/{id}/watch/{sourceId}/history` | Owner session. Revalidated work, subscription and source IDs, current schedule, last result, up to ten recent checks and optional latest active chapter with observation time. No raw diagnostics. |
| 0192 | POST `/artwork/discover-book` | Session and CSRF. Takes `work_id` and optional `skip_cover` for a saved active book. Returns `status` (matched, not_found or ambiguous), `titles_added`, `links_added` and `cover_saved`. GetWork includes optional `catalog_links` with kind, external_id, title, url and anchor. Stale revision or conflicting anchor returns 409. |
| 0026 | POST `/additions/resolve`, `/works`, `/works/{id}/editions`; PATCH `/works/{id}/titles`, `/editions/{id}` | ResolveAddition, CreateLibraryEntry, AddEdition, CorrectTitles, UpdateEdition metadata |
| 0027 | POST `/editions/{id}/progress`, `/editions/{id}/consumption`; GET `/editions/{id}/history` | RecordProgress, SetConsumption, GetHistory (history evolves as dimensions land) |
| 0028 | POST `/editions/{id}/intention`, `/editions/{id}/ratings`, `/editions/{id}/references`; POST/PATCH `/notes[/{id}]`; POST/DELETE `/tags/assignments` | SetIntention, RecordRating, Add/RetireReference, Add/ReviseNote, SetTag |
| 0029 | GET `/works/{id}/relations`, `/editions/{id}/relations`, `/activity`; POST `/relations`, `/relations/{id}/confirm`, `/relations/{id}/revoke`, `/origins` | ListRelated, Propose/Confirm/RevokeRelation, RecordOrigin, ListActivity |
| 0043 | POST `/imports/releases`, `/imports/{event_id}/bindings`; GET `/imports`, `/editions/{id}/releases` | ImportReleases, SetImportBinding, ListPending, ListReleases |

Reference retirement is POST to `/editions/{id}/references/{reference_id}/retire` in 0028. Observation correction uses the same creation route with supersedes_id; retraction uses POST `/editions/{id}/history/{record_id}/retract` in 0027/0028 as each dimension lands. Titles include retirement/replacement; edition metadata includes explicit archive with reason/replacement reference, never purge. GET work/edition includes work-scoped notes/tags without leaking data from another edition.

## Library API (machine namespace)

The machine-facing Library API is additive under `/api/v1/library`. It is
separate from the browser session/CSRF flow and every route requires an
`Authorization: Bearer <api-key>` credential. Keys are stored only as a
lower-case hex SHA-256; a key is displayed once at creation. Each key carries
an explicit scope set, checked per route: `library:read` for reads,
`library:write` for source binding, revision publication and translation
lifecycle writes, and `downloader:write` for typed download jobs. A missing,
unknown or revoked key is `unauthorized`; a live key without the route's scope
is `forbidden`. Every request appends one audit row (key, scope, method, path,
status, outcome, request id) and never stores chapter bytes. Off loopback,
bearer authentication is accepted only over TLS or behind the configured
HTTPS public origin; plaintext LAN mode rejects it.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/library/sources` | Bind `{provider, source_id, edition_id, language, title}` explicitly. |
| GET | `/library/works/{workId}` | Work, editions, bound sources, current inventory and translations. |
| GET | `/library/editions/{editionId}` | Edition, bound sources, revisions and translation progress. |
| GET | `/library/sources/{provider}/{sourceId}` | Source, current inventory and revision summaries. |
| GET | `/library/sources/{provider}/{sourceId}/revisions` | Revision ids and inventory hashes. |
| GET | `/library/sources/{provider}/{sourceId}/revisions/{revisionId}/chapters/{number}` | Verified chapter bytes with `X-Content-SHA256`. |
| POST | `/library/sources/{provider}/{sourceId}/revisions` | Publish an immutable revision; idempotent by inventory hash, compare-and-swap against `expected_current_revision` or the revision observed at request start. |
| GET | `/library/editions/{editionId}/translations` | Translation versions. |
| POST | `/library/editions/{editionId}/translations` | Create a draft translation version. |
| GET | `/library/editions/{editionId}/translations/{versionId}` | Version manifest, chapters and progress. |
| GET | `/library/editions/{editionId}/translations/{versionId}/chapters/{number}` | Verified translated bytes. |
| PUT | `/library/editions/{editionId}/translations/{versionId}/chapters/{number}` | Publish one translated chapter; rejected when the bound source hash changed or the source advanced. |
| POST | `/library/editions/{editionId}/translations/{versionId}/finalize` | Atomically approve a complete version; idempotent. |
| GET | `/library/editions/{editionId}/translation-progress` | Aggregate `{total, translated, missing, stale, approved}`. |
| POST | `/library/download-jobs` | Create `{provider, source_id, missing_chapters[]}`; idempotent per canonical request. |
| GET | `/library/download-jobs/{jobId}` | Job status and validated result. |
| POST | `/library/download-jobs/{jobId}/result` | Submit a validated completion/failure manifest; duplicate identical results replay. Legacy inline chapter bodies keep the 1 MiB request bound; use the bounded upload path for larger chapters. |
| PUT | `/library/download-jobs/{jobId}/chapters/{number}` | Upload one chapter body (raw text, `X-Content-SHA256`) to bounded staging; repeated identical bytes are idempotent. |
| POST | `/library/download-jobs/{jobId}/complete` | Submit the bounded completion manifest for previously uploaded chapters; validates and publishes through the acquisition engine. |
| POST | `/library/download-jobs/{jobId}/run` | Execute one queued job through the configured fixed local adapter. |
| POST | `/library/acquisition/policies` | Set `{provider, source_id, mode: manual|automatic, enabled?}` for one bound source. |
| GET | `/library/acquisition/policies/{provider}/{sourceId}` | Read the explicit policy or the default manual policy. |
| POST | `/library/acquisition/recover` | Recover expired acquisition runs and requeue/fail their jobs. |

Library API writes are strict JSON: unknown fields are rejected, so no
caller-supplied command, argv, executable or path field exists. Revision
publication bodies, translation-chapter PUT and downloader-chapter uploads
use the explicit 32 MiB chapter bound; every other request keeps 1 MiB.
Chapter responses are `text/plain`, `no-store`, `nosniff` and carry the
verified content hash.

Download-job responses additively expose `refresh_chapters`,
`remove_chapters`, `trigger`, `attempts`, `max_attempts`, `lease_until`,
`last_error`, `published_revision` and the active run. `missing_chapters`
still means the chapters the downloader must fetch; `refresh_chapters` means
fetch again because the producer reported a change; `remove_chapters` means
omit from the next revision. The legacy create/result shape remains valid. Re-creating a failed job's
canonical request resets that job to `queued` with cleared staging, attempts
and result fields so a stale bounded upload can be retried safely.

## Acquisition CLI boundary

`media-core acquire sync --from <release-watcher-envelope|->` consumes the
same v1.0 event envelope as the release importer and reconciles identity-
bearing Narou chapters into deduplicated typed download jobs. Terminal
events are idempotent by `event_id`; unbound sources stay retryable and are
never guessed from a title or producer-internal id. Count-only and
metadata/status events never invent chapter numbers. The silent Release
Watcher baseline is acquired explicitly with `acquire baseline
narou/<id> --count N --yes`, not synthesized from an event. Manual policy
leaves jobs queued for `acquire run`; automatic policy executes through the
same engine. No CLI/HTTP form accepts a command, argv, executable path or
arbitrary filesystem path.

## CLI and MCP parity

CLI subcommands are registered by capability files: add/list/show/title/edition, progress/status, intention/tag, note/rate/reference, link/origin/related/activity, import/releases, backup/restore/export/doctor/version/init/migrate. CLI is an OS-trusted local interface; machine JSON uses the common envelope. Human messages may use RU/EN but keys never localize; initial English UI labels do not limit Unicode data.

MCP tool groups are specified in [hermes.md](hermes.md). Web and MCP must expose the same resolved identity, revisions, effective progress and historical observations. Transport tests compare those DTOs and error codes, not just successful status codes. Operational restore/backup remains CLI-only. No SQL, shell execution or arbitrary file tool is exposed.

## Durable change history (schema 26)

The change_log table is ordered by seq. Each v1 row has the server channel,
actor, origin, UTC instant, request and group IDs, a one-based part,
operation, work and optional edition, revisions, outcome and undo status.
A row with before_known=0 cannot supply a prior value. With before_known=1
a null before_id means absence of an earlier observation. A creation has
no previous revision. Observation references name immutable rows. The
correction link reverses_seq is unique. No undo action is enabled by this
schema alone. The first covered path is AttemptEntry, including a combined
work and edition creation or adding an edition to an existing work. Its
revisions are work revisions. Matching an identity, previewing candidates,
an exact retry or an aborted write adds no event.

Reading the portable export includes change_log in ascending sequence.
It retains user values but omits credential hashes, private replay keys
and results, raw import and inbox envelopes, API request details,
download tokens, failure details and diagnostic manifests. Existing
observations remain available on upgrade. Only actions with an actual
event have trusted new attribution. The readable export is personal data
and is unsuitable for restoring the database.

## Catalog history (schema 27)

Entry creation with its optional first edition is a single event with
parent work revisions. A subsequent edition has an edition_added event.
Catalog corrections use the target's own revision. A matching external
identity, an unresolved choice, an unchanged archive flag, a stale
revision or a replay creates no event.

Archive timestamps, edition kind, language and other label are retained
as typed values. Changed title IDs distinguish work and edition, with
transitions between absent, active, preferred and retired. The original
text stays in its title row. A retired title has no active preference.
No older snapshot is inferred for rows without catalog details.
These records do not authorize deleting a work or starting a remote job.

## Relationship and release history (schema 28)

A reference, edge, origin or binding change points to retained records.
The detail holds the old and new state, a reason automatic undo is
unavailable, and any supported correction. Rebinding records one event
with the new edition as primary and the previous edition as secondary.
A publication observation remains distinct from reading progress.
Filtering uses EXISTS on change_targets for either endpoint.

Each accepted producer row is one part of the bounded import command.
Its record_id resolves the immutable event ID. Accepted events without
a binding have a null work and edition. Replays and conflicts stay in
the per-delivery import result and do not create successful edits.
A later binding does not rewrite an earlier pending event. Changes to a
local projection never claim to remove the producer's original release.

### Cover changes and discovery (schema 29)

Manual selection and retirement record the exact work or edition and
previous and next artwork IDs. Discovery records only inserted titles,
links and an optional new cover ID. If a requested cover is unavailable,
a manual selection wins during the lookup or the link cap prevents an
addition, a matched response may include `partial: true`. A committed
subset has outcome `partial`. A lookup that adds nothing has no event.
The find-missing list is read-only. Choices from it are independent commands.
No image, token or provider response is copied into history. No cover
reversal is offered without rechecking the prior file.

### Content history

A source change records its internal ID, edition and work. A revision event
tracks the SQLite pointer, previous and current inventory digests and size.
Named imports produce a single summary per committed revision or draft.
Approval and selection are separate transitions. Only selection identifies
a chapter publication. Reading still verifies the bytes and source hashes.

Download details carry the requested item count, job and optional run ID,
attempt and resulting job status. A failed or interrupted attempt may return
to the queue. A reported result, verified reconciliation and a new local
revision are distinct outcomes. The revision in a job detail is present only
for a matching local inventory. No request tokens, external identifiers,
inbox names, chapter text, paths or diagnostic messages are copied into the
detail. Language is optional and restricted to short language tags.
History begins at upgrade and retains committed events across retries.

### Watch intent and results

History groups confirmation, pause, resume, interval and explicit scan
requests with their acknowledged, rejected or uncertain outcomes. Watch
identity and local link revision are kept separately from edition revision.
A rejection is a partial operation because local intent has committed.
Disconnect and reconnect are local actions. Status and history reads leave
the journal alone. A matching observation during replay or a repeated
command with current revision can reconcile an uncertain state or interval.
A stale revision still conflicts. When an explicit readback verifies the same
binding but a conflicting state or interval, the operation stays unverified.
The returned revision permits a new explicit decision. A mismatched source
can never authorize a retry. Lost confirmation requires a matching
lookup and never grants remote ownership on recovery.

A lost scan reply stays uncertain even when the producer later shows a
successful check. The next explicit scan request with refreshed revision
only reads back, returns watcher_scan_unknown and consumes that revision.
A new explicit request with the resulting revision may start a new scan.
No polling operation starts a scan. External commands cannot be undone
by the local history mechanism.

### Change chronology

Authenticated GET /api/v1/changes and list_changes share one projection.
Optional filters are work_id, edition_id, job_id, channel, actor, type
(operation), group_id, from and until. UTC RFC3339 timestamps use Z with
millisecond precision. The lower bound is inclusive, the upper exclusive.
Both entity filters must match the same endpoint of a relationship.
Limit defaults to 25 with maximum 50. Opaque next_cursor binds all filters,
page size, initial high_water and the last sequence. The binding detects
query mismatch and is never an authorization token. Later commits appear
on a new listing. Current archive status may change on refresh.

GET /api/v1/changes/{seq} and get_change return the selected event under
change, up to 32 title deltas of 256 characters each, truncation indicators
and bounded content or Watcher metadata. A cover ID alone gives no guarantee
of cache availability. Change details never expose note text, translation
bodies, URLs, request payloads or local paths. Reads require the existing
session or MCP connection and create no events.

Coverage since migration 0032 is reported in coverage_since. Earlier
entries can exist from 0026 onward. Legacy activity and its per-target
history remain available with incomplete, non-reversible coverage.
legacy_complete is false.

### Single change correction

PreviewUndo resolves an immutable event and its current revision. ApplyUndo
requires confirmation, the same sequence, work, edition and revision, a
request ID and an actor. The server derives every prior value. A new
observation, its linked event and a replay receipt commit together. Reusing
a key with the same authenticated owner and payload returns the original
receipt, even after another edit. The receipt carries seq, reverses_seq
and the resulting revision. Conflict reasons include stale, already_reversed,
unsupported and request_conflict.

Reading previews include the original observation times. Progress includes
optional total and progress_label, preserving an empty label. A label over
1024 bytes makes automatic correction unavailable.
For progress, a normal append is retracted in its own unit. A correction
or retraction of the previous effective observation is compensated by
copying its retained position, label, total and observation time.
Consumption and intention use their explicit absence values when needed.
A backdated insert without effective change, a correction of a noncurrent
row, an inverse of an inverse or an external effect has no supported
correction. The entire edition revision guards reading changes.
These service methods do not yet expose a confirmation transport.

### Undoing personal annotations

A tag preview identifies the normalized name and target. The current
assignment and work or edition revision must match. Undoing detach creates
a fresh assignment. Rating previews distinguish a numeric value from
cleared and report comment_changed without the comment. The correction
copies the earlier number and comment or inserts an explicit clear.
A note preview uses its own revision and visibility. The server restores
the precise text, spoiler flag, quote and location as a new linked revision.
Undoing creation retracts the note. Neither previews nor receipts include
text or quotations. A newer revision conflicts even for identical text.

### Undoing catalog corrections

A preview of manual titles includes the inverse title transitions with
target, ID and text. If an edition inherits a display title on either side,
the preview shows the work title and binds parent_revision to confirmation.
An unaffected alias stays active. Restoring a retired
title creates a fresh row from retained evidence. Older rows remain retired.
Ambiguous names, provider evidence, discoveries, unsupported relationships
and combined edition creation require manual correction. Reasons include
duplicate_title, manual_provider, manual_discovery, manual_relationship,
manual_identity, manual_titles, edition_kept and work_in_use.

A confirmed correction of a new isolated manual work archives it. Existing
work and edition archive changes reverse the archive flag without cascading
into notes, tags or titles. Edition metadata can be restored when its prior
combination is valid and no active external identity, source, binding,
origin or relation needs reconciliation. Confirmation rechecks the revision
and later links in the same transaction as the catalog details and receipt.

### Explicit personal edits and group reversal

PreviewEdits accepts exactly one selector. Use a positive event sequence for
an individual correction, a server group ID to reverse an explicit batch,
or an ordered list of 1–16 personal edits. Each edit names an edition and
its revision before the batch. Repeat that original revision for repeated
targets. Progress records a position and unit with no optional total or
label. A rating sets an integer 1–10 without a comment. The preview indicates
a changed comment without returning its text. No-op members, historical
observations that would not become current and unsupported actions fail
the whole batch. Only the first two personal edit types are supported here.

Each member shows current and proposed values (restore), operation and the
revision before that step. A reverse plan follows the original receipt in
reverse order. Mixed external groups have no confirmation token. Their
blocked members include reasons, and independent sequences require their
own fresh previews. No scan or other external action is started.

ConfirmEdits requires the exact intent, explicit confirmation, a new request
ID and the service-issued five-minute preview token. It binds the trusted
actor, purpose, order, targets, revisions and values. No client before-image
is accepted. A single immediate transaction rechecks the plan and persists
the member links and receipt. A preview rolls back its transaction. A
restart invalidates outstanding previews. An exact retry of a committed
request recovers the original receipt even after expiry or restart.

### Edit routes

POST `/api/v1/changes/preview` and `/api/v1/changes/confirm` both require a
session and CSRF. Send one JSON object within 32 KiB. The equivalent MCP
tools are `preview_edits` and `confirm_edits`. Use one server for a preview
and its confirmation. The authenticated shared owner is the same across
full clients. A caller cannot supply an actor or a previous value.

The preview accepts an intent. To reverse a single event send `{"seq":21}`.
To reverse a batch use its `group_id` alone. To set chapter 142 and score 8
from revision 1, use the following intent with the actual edition ID.

```json
{"edits":[
  {"edition_id":"018fe000-0000-7000-8000-000000000001","base_revision":1,"operation":"progress_recorded","unit":"chapter","position":"142"},
  {"edition_id":"018fe000-0000-7000-8000-000000000001","base_revision":1,"operation":"rating_set","rating":8}
]}
```

Show current and proposed values. Confirm with that same object in `intent`,
the returned `token`, `confirm: true` and `request_id: "batch-1"`. Repeat the
identical request with `batch-1` if the response was lost. A success includes
members in execution order, the resulting committed values in `changes`
(newest first) and `history_path`. These are the original committed values on
a retry. Read the edition for subsequent changes. If the follow-up read
failed, `refresh_required` marks an already committed receipt.

For an undo, preview the group, show chapter 42 and the previous score,
then confirm with a fresh ID such as `undo-1`. Reuse `undo-1` for ambiguous
delivery. If another client wrote chapter 143 before confirmation, conflict
with reason `stale` leaves 143 and 8. Re-read and preview a new intent.
Expiry, prior reversal, missing retained image and unavailable operations
have distinct reasons. A busy lock is retryable. Blocked mixed groups have
no token. Review eligible individual sequences separately.

### Optional proposals

A full owner, editor or explicitly assigned assistant may propose 1–16
progress or rating edits with base revisions. Reusing an actor's request
ID requires the same edits. The intent and diff are limited to 8 KiB
and 64 KiB. No remote jobs or group reversals are eligible.
Proposals expire after 24 hours. List ten at a time using the exclusive
before cursor and optional status. Restricted profiles see only their
own submissions.

Only full or admin may decide with explicit confirmation of the sequence,
action and immutable version. A restricted submitter cannot decide their
own proposal. A pause or affected lock blocks submission and approval,
including web approval. The web owner can still reject. A manual edit
or changed proposer grant makes approval stale. An applied receipt links
the reviewer's ordinary timeline group and supports grouped undo.
A repeated decision returns the same outcome even after undo. Opposite
decisions conflict. Readable export omits the request hash, internal grant
revision and duplicate input. Full clients retain normal direct writes.
