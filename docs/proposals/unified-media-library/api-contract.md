# Library API contract — media-core HTTP v1

Status: PROPOSED. New surface, additive to the existing `/api/v1` browser/Web/MCP API.

## Principles

- Authenticated HTTPS over the LAN. Bearer API keys with scopes; separate from the browser
  session/CSRF flow. Constant-time comparison; keys stored hashed; audited per request.
- Reuse the existing envelope and error codes: `{schema_version, ok, data | error}`.
- Idempotent writes keyed by content hash / revision id; repeated identical requests are no-ops.
- No endpoint opens arbitrary paths, shells out, or executes caller-supplied commands.
- Unknown additive fields are ignored; incompatible changes require a new major.
- Body size and rate limits enforced (reuse existing 1 MiB bound; raise per-endpoint for chapter upload with an explicit larger, validated limit).

## Authentication

```
Authorization: Bearer <api-key>
```

Scopes:
- `library:read` — read catalog/source/translation data.
- `library:write` — publish source revisions and translation versions (translator-agent, operator).
- `downloader:write` — create/poll download jobs (downloader worker only).

A request without a valid key → `401 unauthorized`; wrong scope → `403 forbidden`.
API keys are distinct from `mc_session` and never accepted from browsers.

## Reads

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/v1/library/works/{workId}` | Work + editions + content inventory summary. |
| GET | `/api/v1/library/editions/{editionId}` | Edition, bound sources, latest revision per source, translation versions. |
| GET | `/api/v1/library/sources/{provider}/{sourceId}` | `source.json` + current `inventory.json` + revision list (no bodies). |
| GET | `/api/v1/library/sources/{provider}/{sourceId}/revisions` | Revision ids + inventory hashes. |
| GET | `/api/v1/library/sources/{provider}/{sourceId}/revisions/{revisionId}/chapters/{number}` | Chapter text; response headers `X-Content-SHA256`. |
| GET | `/api/v1/library/editions/{editionId}/translations` | Translation versions + status. |
| GET | `/api/v1/library/editions/{editionId}/translations/{versionId}` | Version manifest + progress. |
| GET | `/api/v1/library/editions/{editionId}/translations/{versionId}/chapters/{number}` | Translated chapter text. |
| GET | `/api/v1/library/editions/{editionId}/translation-progress` | `{total, translated, missing, stale, approved}`. |
| GET | `/api/v1/library/download-jobs/{jobId}` | Job status/result. |

## Writes

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/v1/library/sources` | Bind a source identity to an edition: `{provider, source_id, edition_id, language, title}`. Explicit, no fuzzy binding. |
| POST | `/api/v1/library/sources/{provider}/{sourceId}/revisions` | Publish a source revision: manifest + chapters (inline or multipart), or reference a completed downloader output. Staged then atomic. Idempotent by `inventory_sha256`. |
| POST | `/api/v1/library/editions/{editionId}/translations` | Create draft translation version: `{language, source_revision_id, translator_run_id}`. |
| PUT | `/api/v1/library/editions/{editionId}/translations/{versionId}/chapters/{number}` | Publish one translated chapter: `{text, source_sha256}`. Idempotent by hash. |
| POST | `/api/v1/library/editions/{editionId}/translations/{versionId}/finalize` | Atomically mark version approved/published. |
| POST | `/api/v1/library/import/manual` | Ingest an inbox path by name (server resolves inside `inbox/`; caller never supplies an arbitrary path). |
| POST | `/api/v1/library/download-jobs` | Create typed acquisition job: `{provider: "narou", source_id, missing_chapters[]}`. media-core constructs argv; caller cannot pass commands. |
| POST | `/api/v1/library/download-jobs/{jobId}/result` | Downloader worker uploads completion manifest + chapter files for validated import. |

## Request/response examples

Create a revision (idempotent):
```json
POST /api/v1/library/sources/narou/n2166fe/revisions
{
  "version": 1,
  "inventory_sha256": "<64hex>",
  "chapters": [{"number": 211, "filename": "0211.txt", "source_sha256": "<64hex>", "text": "..."}],
  "provenance": {"request_sha256": "<64hex>", "download_job_id": "job_...", "release_event_ids": ["evt_..."]}
}
```
Response:
```json
{"schema_version":"1.0","ok":true,"data":{"status":"published","revision_id":"<inv-hash>","source":{"provider":"narou","id":"n2166fe"}}}
```
Duplicate identical publish → `{"status":"already_present"}`.

Errors (reuse existing codes): `invalid_argument`, `not_found`, `conflict`, `identity_conflict`, `unauthorized`, `forbidden`, `rate_limited`, `locked`, `schema_mismatch`, `storage_error`. New allowed additions:
- `revision_conflict` — expected current revision changed (compare-and-swap failure).
- `not_ready` — revision/version not yet finalized or input incomplete.
- `unsafe_path` — path traversal/symlink/escape in a filesystem-backed request.

## Concurrency and idempotency

- Revision publish uses `(source, inventory_sha256)` as the idempotency key. Concurrent publishes of different inventories: first wins the pointer; second gets `revision_conflict` unless it uses compare-and-swap on the current revision.
- Translation chapter PUT is last-writer-wins only when `source_sha256` matches the version's bound source revision; otherwise `conflict` (source changed → regenerate).
- Finalize is idempotent; finalizing twice returns the same version.
- Per-source and per-version filesystem locks prevent torn staging during publish.

## Security

- Bearer keys only over TLS (LAN TLS proxy or direct TLS). Reject plaintext for non-loopback.
- API keys hashed at rest; rotation supported; per-scope audit log (who, what, result).
- All filesystem-backed endpoints resolve names inside the configured root and reject `..`, absolute paths, control characters and symlink escapes (mirrors translator-agent `_prepare_output_dir` checks).
- No endpoint accepts a shell command, argv, executable path or URL to fetch arbitrary resources.
- Chapter text served with `nosniff`, `no-store`, and content hash header; no directory listing.

## Relationship to existing media-core API

- Existing `/api/v1` browser endpoints (session, works, editions, imports, artwork) remain unchanged.
- The Library API is a separate authenticated namespace intended for machine clients (translator-agent, downloader worker, operator scripts).
- The Release-Watcher event import (`/imports/releases`, `pending-imports`) is unchanged; a later consumer/binder maps chapter events to `download-jobs` and source bindings.
