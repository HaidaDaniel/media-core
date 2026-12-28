# Configuration

Configuration resolution is pure and deterministic: explicit flags override
environment variables, which override defaults. Resolving configuration
never creates a state directory, binds a listener, or renders secret
values.

## Values

| Value | Flag | Environment | Default |
| --- | --- | --- | --- |
| State directory | explicit flag | `MEDIA_CORE_STATE_DIR` | `$XDG_DATA_HOME/media-core`, else `$HOME/.local/share/media-core` |
| Listener address | explicit flag | — | `127.0.0.1:8787` |
| Public origin | explicit flag | — | unset (loopback mode) |
| Allow remote | explicit flag | — | `false` |
| TLS certificate file | explicit flag | — | unset |
| TLS key file | explicit flag | — | unset |
| Trusted LAN | explicit flag | — | `false` |
| LAN host | explicit flag | — | unset |
| Cover discovery | `serve --artwork` / `--no-artwork` | `MEDIA_CORE_ARTWORK` | `true` (explicit actions only, no background work); an explicit flag overrides the environment; `--no-artwork` also omits saved artwork URLs so the UI renders placeholders |
| Content library root | `--library-root` | `MEDIA_CORE_LIBRARY_ROOT` | unset (content library disabled; catalog-only behavior unchanged) |
| Narou downloader script | `acquire --downloader` | `MEDIA_CORE_NAROU_DOWNLOADER` | unset (automatic acquisition disabled) |
| Node executable | `acquire --node` | `MEDIA_CORE_NODE` | `node` (PATH lookup) |

## Content library root (ADR-0023)

- The value is opt-in. When unset, media-core behaves exactly as before and
  no content directories are created.
- A configured value must be an absolute path and must not be a symlink; its
  existing parent chain is also checked. The state database must remain on
  local disk, while only immutable content may live on a network-mounted root.
- The root holds `blobs/`, `sources/`, `translations/`, `artwork/`, `staging/`,
  `inbox/`, `quarantine/` and `snapshots/`. `staging/` and the final targets
  must share one filesystem so publication uses an atomic `rename`.
- See [content library](content-library.md) for identity, revision and
  reconciliation semantics.

### Optional Linux storage guard (0181)

For a library on removable storage, provision the directory on the verified
volume before enabling the guard. Keep both settings in the operator's
configuration for every process using that library, including `serve`,
`mcp`, `library`, `acquire` and `backup create --with-library`.

| Variable | Value |
| --- | --- |
| `MEDIA_CORE_LIBRARY_EXPECTED_ROOT` | Canonical absolute directory that the effective library root must match, even with a CLI override |
| `MEDIA_CORE_LIBRARY_IDENTITY` | `device:inode:marker` with decimal device and directory inode numbers and the separately provisioned random identifier below |

After independently verifying the intended filesystem UUID and mount
point, provision a fresh random 32-byte identifier once. Store it as 64
lowercase hexadecimal characters followed by one LF in a regular file
`.media-core-root` at the library root. Use a unique value for each root.
The service needs read access. Symlinks, hard links and submounts are
rejected for this file. Media Core never creates the marker.

Read the first two fields once with GNU `stat -c '%d:%i' -- "$MEDIA_CORE_LIBRARY_ROOT"`
and append a colon and the marker without its newline. Keep the approved
value outside the library. The marker distinguishes a new directory even
if its device and inode numbers are reused. A paired archive omits this
operator file. Provision a new identity on a verified recovery target. Never
compute it automatically at startup. Device numbers can change or be reused
after reboot. Recheck the filesystem UUID and path before approving any new
value. This local check supplements the systemd mount checks and requires a
trusted, single mount tree without nested mounts or untrusted local writers.

With a configured library, setting just one variable, an invalid identity,
a symlink, or a missing root stops guarded access before layout creation.
Without either variable, the existing local layout initialization applies.
A catalog without a library root remains usable. The reader never creates
a missing library.

On Linux the process opens the directory without following symlinks, pins
its descriptor and checks the mount ID, device and inode before publication.
The process uses `openat` with a pinned parent and no symlink traversal for
each path component. It checks the marker descriptor for a regular file
with one link on the same mount before reading through procfs. Missing
`statx` mount IDs or unavailable procfs stop guarded access. A downloader child
must be able to use the parent's pinned `/proc/<pid>/fd/<fd>` path. Loss
of that access fails the operation. A replacement at the old path cannot
redirect in-flight file writes or cleanup there. A detected mount change
blocks further publication and paired backup. The backup destination is
separate and requires its own storage checks.

After a failure, stop writers, verify the volume and directory independently,
restart after a remount, and check `library reconcile --dry-run` before
retrying. Mount changes and SQLite commits cannot be one atomic operation.
An interruption can leave staged bytes, an orphan revision or a stale pointer
on the original volume. Preserve them for reconciliation. To return to the
unguarded local mode, remove both settings only after stopping all writers
and verifying that the root is on permanent storage.

## Narou acquisition

- `MEDIA_CORE_NAROU_DOWNLOADER` is the absolute path of the maintained local
  `narou-text-downloader` `dist/index.js`. A configured script must be a
  regular, non-symlinked file. The path is operator configuration only; it is
  never accepted from an HTTP/CLI request body.
- `MEDIA_CORE_NODE` is either `node` (PATH lookup) or an absolute executable
  path. The adapter runs exactly `node <script> episode` with the protocol
  environment variables and a media-core-owned staging directory.
- Leaving the script unset disables automatic execution; manual job creation,
  policy and bounded upload remain available where the library is configured.

## Bounded acquire tick (ADR-0024)

`media-core acquire tick` is an opt-in, non-resident command: one invocation performs exactly one bounded cycle (recover stale runs, sync configured events, reconcile inventory, run eligible queued jobs up to `--limit`) and then exits. No ticker, daemon or background acquisition goroutine exists in `serve`.

| Setting | Environment | Default |
| --- | --- | --- |
| Tick interval | `MEDIA_CORE_ACQUIRE_TICK_INTERVAL` | unset (tick disabled) |
| Event file | `MEDIA_CORE_ACQUIRE_SYNC_SOURCE` | unset (select exactly one input when enabling the tick) |
| Event command | `MEDIA_CORE_ACQUIRE_SYNC_COMMAND` | unset |
| Watcher MCP | `MEDIA_CORE_ACQUIRE_SYNC_MCP` | `0` (disabled) |
| Cursor path (file or command) | `MEDIA_CORE_ACQUIRE_CURSOR` | `<state-dir>/acquire-cursor.json` |

The interval must be between `1m` and `24h`. The event file must be an absolute, regular, non-symlinked file of Release Watcher envelopes. Alternatively the event command is an absolute executable path invoked with the fixed allowlisted argv `events --json --after <cursor>`; no shell and no caller-supplied command is used. The cursor is an absolute path inside the state directory, mode 0600, advanced only after a successful sync; event-id dedupe makes replay idempotent. Invalid values fail configuration resolution before any state is touched.

### Per-watch synchronization

Set `MEDIA_CORE_ACQUIRE_SYNC_MCP=1` only on the tick with an interval,
`MEDIA_CORE_WATCHER_ENDPOINT` and `MEDIA_CORE_WATCHER_TOKEN_FILE`. Leave
both event file and command unset. This mode never uses the file cursor.
It reads stored Release Watcher data. It cannot trigger a source scan.
The independent acquisition policy, downloader and text grant still apply.

Each invocation rotates through up to eight active Narou links, with 45 s
per link. Each gets an eight-event live page and a rotating prefix check
to catch late inserts, one retry from the start for each lost cursor, and a
bounded full inventory read for a confirmed binding. Check `data.watches`
even on exit 0. A cursor reset holds automatic dispatch until the restarted
pass reaches the end, including across process restarts. A single offline or incomplete feed can be held while
others progress. `catching_up` requires another tick. `unbound` retains
metadata and up to 256 pending events until the matching publication is
bound. A live page is staged before the prefix read. Both cursors advance only
with the validated inbox. An interruption
resumes from that inbox before fetching new data.

The first complete inventory is silent. With automatic acquisition enabled,
a caught-up tick can queue up to 50 later discoveries or changed local
chapters per watch. The outstanding set is keyed by chapter. Repeating
the tick drains larger batches, including surviving members of a batch
superseded by a removal. Exhausted attempts need explicit intervention. A remote
removal does not delete published content. Queued work remains subject to
the shared attempt limit. `quarantined` means an event ID has divergent
payloads. Inspect the producer history, original import and both recorded
digests against a known backup before an operator resolves the stream.
A restart or cursor reset must not bypass that hold. A regressed inventory
is held until a valid forward observation is available.

## State directory

- The value must be an absolute path; relative values are rejected.
- The default is always resolved from `XDG_DATA_HOME` or `HOME`, never from
  the checkout or working directory. A relative `XDG_DATA_HOME` is resolved
  against `HOME` per the XDG specification.
- An existing state directory that is a symlink is rejected; a regular
  directory is accepted and a missing path is accepted (creation happens
  only in explicit maintenance commands).
- Files inside the state directory use mode 0600 and the directory uses
  0700; the database file is fixed as `media-core.db`.

## Listener and remote access

- The default listener is loopback. There is no wildcard fallback: an
  unspecified listener never selects a public interface.
- A non-loopback listener is valid only when **all** of the following are
  explicit: allow-remote, a public origin that is an https URL with a host
  and no credentials, and TLS certificate and key file paths. Missing any
  of them is a validation error. Actually binding the listener and
  enforcing the TLS files happens in the `serve` lifecycle.
- The public origin must use https; credentials in the origin are
  rejected.
- Trusted LAN is explicit (`--trusted-lan`) and is never inferred from a
  private IP. It binds one concrete RFC1918 IPv4 or IPv6 ULA address on an
  explicit port; wildcards, public, loopback, link-local, multicast and
  hostname listeners are rejected. `--lan-host` is one lowercase DNS name
  without scheme, port or path. Trusted LAN cannot be combined with
  allow-remote, public origin or TLS files. In this mode the cookie is not
  `Secure` because HTTP is not a secure context; see
  [deployment](deployment.md#trusted-lan-deployment).

## Serve lifecycle (task 0024)

- `media-core serve` runs the resident HTTP lifecycle: resolve
  configuration (a non-loopback bind without the full remote trio fails
  here, before any listener exists), build the server (TLS certificate and
  key must load, again before any listener), bind, and serve until SIGINT
  or SIGTERM.
- Graceful shutdown: on a signal the server stops accepting connections,
  drains in-flight requests for up to 10 seconds, closes the listener, and
  exits 0. A process restart invalidates every session because sessions
  live in memory only.
- This milestone opens no database; the server exposes only the
  `/api/v1/session` routes (login, inspection, logout) behind the security
  boundary. Every other route is a JSON 404, so there is no
  unauthenticated writable endpoint.
- Security boundary: every response carries a self-only CSP (no inline or
  eval), `nosniff`, `frame-ancestors 'none'`/`DENY`, and
  `Referrer-Policy: no-referrer`; no CORS headers are sent. The `Host`
  header must match the configured listener (loopback), the public
  origin host (remote), or in Trusted LAN mode the listener IP and the one
  configured `--lan-host` on the same port; unsafe requests
  (POST/PUT/PATCH/DELETE) require an exact `http://` `Origin` match for
  loopback/LAN (the https public origin in remote mode), and a missing
  Origin is never treated as a non-browser bypass. Authenticated mutations
  require the per-session `X-CSRF-Token` header. Request bodies are limited
  to 1 MiB.
- Login is rate limited; the session cookie is `HttpOnly`,
  `SameSite=Strict`, `Path=/`, `Secure` on TLS (local loopback HTTP and
  explicit Trusted LAN HTTP are the exceptions), and bounded by the 12-hour
  absolute expiry. Idle
  sessions expire after 30 minutes; a new login rotates the single
  session.

## Owner secret

- `media-core owner generate` creates a 256-bit owner secret in the state
  directory as `owner-secret` (mode 0600) and prints its hex encoding to
  stdout; generation is idempotent and never replaces an existing secret.
  `media-core owner show` prints the existing hex encoding and fails when
  the file is absent.
- The secret value is printed only to the local operator's stdout and is
  never written to logs, diagnostics, or envelopes; the server compares it
  in constant time and reports a missing file distinctly from a wrong
  secret.
- Note: the original design had `init` generate the secret; `init` is
  owned by an earlier task, so generation lives in the explicit `owner`
  command instead.

## Secrets

- The owner secret is wrapped in a secret type whose rendered form is
  always `redacted` (or `<unset>`); configuration diagnostics never contain
  the secret value.
- TLS key material is not part of the resolved configuration; only the TLS
  certificate and key **file paths** are held and rendered, and enforcing
  those files happens in the `serve` lifecycle.
- Diagnostics render state directory, listener, public origin, allow-remote
  flag, and TLS file paths only.

## Doctor (task 0049)

- `media-core doctor [--state-dir <dir>]` diagnoses the resolved state
  directory with read-only probes: configuration, state directory,
  database file, schema state, and file permissions. It creates nothing —
  no state directory, no lock file, no database sidecar — takes no
  maintenance lock, and never opens the state database itself.
- The schema probe inspects a throwaway copy of the database file staged
  in the system temp dir and deleted afterwards: even a read-only SQLite
  open would materialize WAL sidecars into the state directory. The main
  file is self-consistent and the schema only changes through the
  exclusive init/migrate maintenance, so reading it without the live WAL
  is sound.
- The report is a JSON envelope with one entry per probe: `pass`, `warn`,
  or `fail`. A missing state asks for `media-core init`, a behind schema
  asks for `media-core migrate`, a newer schema asks for a newer build.
  Loose file modes are warnings, not failures, because the next normal
  open tightens them. `ok` is false exactly when a probe fails.
- Exit codes: 0 when the diagnosis completes (the verdict lives in the
  report), 2 for argument misuse, 1 for a failed configuration
  resolution.

## Export (task 0049)

- `media-core export [--dest <file>]` writes one versioned readable
  export document (format marker `media-core-export-v1`) containing every
  registry table with all columns, in a stable per-table row order:
  entity rows by id, observation rows by (observed_at, recorded_at, id),
  note revisions by (note_id, revision). IDs, provenance and the full
  observation history travel with the document.
- Every table is read inside a single transaction, so the document
  reflects one consistent snapshot and never mixes a partially committed
  write. Values are passed through verbatim; the export re-validates no
  domain value.
- Without `--dest` the document rides the envelope on stdout; with it the
  raw document is written to the file (mode 0600, an existing file is
  replaced) and the envelope carries the summary. `--dest` must be an
  absolute path.
- The export is a projection, not a restore input: its format marker is
  distinct from the backup archive marker, and restore consumes only a
  validated backup archive, rejecting an export document. The owner
  secret and sessions are not part of the state database and are never
  exported.

## Testing notes

Precedence, XDG/HOME fallback, rejection of relative and symlinked state
directories, the non-loopback trio, public origin validation, secret
redaction, and the no-side-effect guarantee are covered by unit tests in
`internal/config`.
