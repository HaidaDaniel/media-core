# NAS deployment runbook (manual, UNEXECUTED)

Status: PROPOSED and NOT executed. The real NAS is unavailable by design for this phase. This
runbook is for a later, explicit operator session. Do not treat any step here as verified.
Do not connect to the NAS from an automated agent session.

## Preconditions (operator)

- Approved ADR-0001 and merged, reviewed implementation tasks (MC-0083..0091, NAROU-0002, RW-0029 as applicable).
- Released artifacts with matching `SHA256SUMS` for media-core and the downloader; release-watcher already deployed (ASSUMED per operator; repository docs also claim it).
- Separate secrets: media-core Library API keys (scoped), release-watcher MCP token. Never reuse browser password or LLM keys.
- A local-disk state path and a content library root decided. The DB MUST be on the NAS local disk, not on an SMB/NFS share.
- A tested backup location and retention policy.

## Topology (target)

```
NAS (stable server apps)                      DEV (working machine)
  media-core (HTTP/Web/API)  <── HTTPS ───>   translator-agent
    state dir: NAS local disk                 local runs, caches,
    library root: NAS storage                 source snapshots, outputs
  release-watcher (timer + MCP)               publishes approved translations
  narou downloader (on-demand job runner)     back to media-core API
    writes to media-core staging
LLM inference on separate GPU hosts / external APIs (never on media-core)
```

## Steps (to be executed manually later)

1. Stage artifacts
   - Copy media-core binary + `SHA256SUMS` to NAS. Verify `sha256sum -c SHA256SUMS` passes.
   - Copy downloader package (NAROU-0002) and its checksums. Verify.
   - Do not overwrite the previous binary until the new one is verified.

2. Install/refresh media-core service
   - Create/confirm a dedicated unprivileged user.
   - `MEDIA_CORE_STATE_DIR` = NAS local disk path (e.g. a `/var/lib/...` path), owned by the service user, mode 0700.
   - `MEDIA_CORE_LIBRARY_ROOT` = chosen NAS storage path; confirm same-filesystem staging.
   - Put API keys / secrets in a protected env file (0600), not in the unit or shell history.
   - Run the schema migration/init exactly as the media-core version requires. The service refuses newer/unknown schemas; back up first.

3. Configure transport security
   - Serve the Web/API behind the approved LAN TLS setup (reverse proxy or built-in TLS), authenticated.
   - Restrict to LAN; no public exposure. Loopback-only for anything not needed remotely.

4. Configure release-watcher integration
   - release-watcher continues its timer/MCP as already deployed. Ensure its versioned event export/cursor is reachable by the media-core consumer (MC-0088) over the approved transport.
   - Do not share databases; consume events only.

5. Configure the downloader job runner
   - Install as an on-demand/oneshot runner, not an arbitrary-command server.
   - It only accepts typed media-core jobs (source identity + missing chapter numbers); media-core constructs argv.
   - It writes to a fresh staging directory and uploads only a verified protocol-v1 completion result.

6. Configure translator-agent (remains on DEV)
   - Point it at the media-core Library API over authenticated HTTPS.
   - It fetches originals into a local disposable cache, records the source snapshot, and publishes approved translation versions.
   - NAS deployment of translator-agent is NOT required and NOT part of the target architecture.

7. Backup
   - media-core DB: existing `VACUUM INTO`/backup flow to a local backup dir, then off-host.
   - Content: copy immutable `revisions/`, `translations/`, `artwork/`, `source.json` and `snapshots/` manifests; use link-dest for space efficiency.
   - release-watcher: its existing backup flow.
   - Record timestamps so DB and content backups correspond.

8. Smoke (manual, scoped)
   - `media-core version` matches artifact identity.
   - Read a known work via CLI/UI/API.
   - Publish one small source revision and read a chapter back; verify hash.
   - Run one typed download job against a small, known range (respect rate limits).
   - Verify a mock/approved translation version round-trips through the API.
   - Confirm release-watcher events import idempotently.

9. Rollback
   - media-core: stop service, restore previous binary and (if schema changed) the matching backup; verify schema compatibility.
   - Content: repoint `current` to the previous revision if a bad revision was published; do not delete history.
   - downloader/release-watcher: restore previous binaries/services.
   - Document the rollback outcome.

10. Operator acceptance record
    - Record commit SHAs, artifact hashes, migration versions, backup IDs, smoke results.
    - Only then report deployment as done. Until then, status stays "not deployed/not verified".

## Hard prohibitions

- No SQLite over SMB/NFS.
- No public exposure; no plaintext API keys over non-loopback.
- No arbitrary remote command execution via the API.
- No automated agent SSH/NAS access in this planning phase.
- Never claim NAS verified, configured or updated unless the operator actually executed and recorded it.
