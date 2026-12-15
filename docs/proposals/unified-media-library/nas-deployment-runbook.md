# NAS deployment runbook (manual, UNEXECUTED)

Status: PROPOSED and NOT executed. This runbook was qualified and rewritten by
task 0102 (2026-12-15) against the real local build, but **no operator has run
it and no NAS was contacted**. Every step below is operator-run documentation.
Do not treat any step as verified on the NAS. Do not connect to the NAS from
an automated agent session; an agent may only prepare and locally verify the
pieces referenced here.

Qualification basis (local, 2026-12-15):

- `bash scripts/build-release.sh` passes and writes `release/SHA256SUMS`
  matching the linked artifacts; `media-core version` prints the truthful
  link-time identity (version, short commit, UTC build time, Go version).
- `bash tests/integration/run-qualification.sh` passes end-to-end offline
  (real media-core + real release-watcher binaries, downloader protocol
  candidate, mock-inference translator stage): see
  [integration harness](../../engineering/integration-harness.md).
- `bash scripts/check-acquire-units.sh` verifies the acquisition unit
  contract without systemd or root.

## Preconditions (operator)

- Approved ADR-0001 and the merged, reviewed implementation tasks.
- Artifacts built by `bash scripts/build-release.sh` on an approved machine,
  with their freshly written `SHA256SUMS`. Note: the published release
  remains v0.1.0; these are local-build artifacts (`version=dev` unless
  `MEDIA_CORE_VERSION` pinned the build). Using a local build on the NAS is
  an explicit operator decision.
- The Narou Downloader package available at an approved local location. Its
  source is not published from this repository (licensing); the operator
  supplies the installed package.
- release-watcher already deployed on the NAS (assumed; verify in step 1).
- A local-disk state path and a content library root decided. The SQLite
  database MUST live on NAS local disk, never on an SMB/NFS share.
- A tested backup location and retention policy.
- Separate secrets: media-core owner secret, media-core API keys (scoped),
  release-watcher MCP token. Never reuse a browser password or LLM keys.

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

## Steps

### 1. Inspect the current deployment (read-only)

Record what exists before touching anything:

```sh
# On the NAS, as the operator:
systemctl list-units --all 'media-core*' 'release-watcher*'   # what runs today
ls -ld <state-dir> <library-root> <backup-dir>                 # paths and modes
media-core version                                             # current identity, if installed
sha256sum <installed-binary>                                   # record the hash
```

- Verify: the inventory lists the running units, the state/library/backup
  paths and the current binary identity. Expected output: recorded values,
  copied into the operator acceptance record (step 11).
- If media-core is not installed yet, record "greenfield" and skip the
  preservation sub-steps of step 2 that apply only to an existing state.

### 2. Preserve catalog and reading history (before any change)

The catalog (works, editions, titles, releases) and the reading history
(consumption observations) live in the media-core state database; the content
(chapter revisions, translations, artwork, inbox) lives under the library
root. Preserve both before any migration step:

```sh
# Consistent snapshot + restore smoke (never stops the service, never
# mutates the live database):
if [ -x /opt/media-core/scripts/backup-smoke.sh ]; then
  /opt/media-core/scripts/backup-smoke.sh <state-dir> <backup-dir> media-core-premigration-
else
  # First install (step 4 has not installed the script yet): run the
  # staged copy from the build checkout, pointing MEDIA_CORE_BIN at the
  # currently installed binary:
  MEDIA_CORE_BIN=<current-binary-path> bash scripts/backup-smoke.sh <state-dir> <backup-dir> media-core-premigration-
fi

# Durable projection of the state database (read-only, not a restore input):
media-core export --state-dir <state-dir> --dest <backup-dir>/premigration-export.json

# Content: copy the library root preserving attributes and timestamps:
rsync -a <library-root>/ <backup-dir>/premigration-library/
```

- Verify: `backup-smoke.sh` exits 0 and reports the restore-and-read smoke
  passed; `sha256sum` the export and record it; `diff -r` (or rsync dry-run)
  shows the content copy matches. Record timestamps so the database and
  content backups correspond.
- Invariant: no later step may run before these backups exist and verify.

### 3. Stage and verify artifacts

```sh
# Copy to the NAS staging area, then verify integrity on the NAS:
sha256sum -c SHA256SUMS
```

- Verify: both artifacts report `OK`. Expected output:
  `media-core-linux-amd64: OK` / `media-core-linux-arm64: OK`.
- Do not overwrite the previous binary until the new one is verified.

### 4. Install media-core and its service

```sh
sudo useradd --system --home-dir /var/lib/media-core --shell /usr/sbin/nologin media-core  # if absent
sudo install -d -o media-core -g media-core -m 0700 /var/lib/media-core
sudo install -d -o media-core -g media-core -m 0755 /opt/media-core
sudo install -o root -g root -m 0755 media-core-linux-<arch> /opt/media-core/media-core
sudo install -d -o root -g root -m 0755 /opt/media-core/scripts
sudo install -o root -g root -m 0755 scripts/backup-smoke.sh /opt/media-core/scripts/backup-smoke.sh
sudo install -m 0644 deploy/media-core.service /etc/systemd/system/media-core.service
sudo systemctl daemon-reload
```

Installing `scripts/backup-smoke.sh` to `/opt/media-core/scripts/` here is
what steps 2 and 12 invoke; its default `MEDIA_CORE_BIN` is
`/opt/media-core/media-core`, matching the install path above. On a first
install (step 2 runs before this step), use the staged checkout copy as
noted in step 2.

The example unit uses a dedicated `media-core` account, `NoNewPrivileges`,
`ProtectSystem=strict`, `RestrictSUIDSGID` and explicit `ReadWritePaths`; it
contains no secret values. Review paths and the account before enabling.

- Verify: `/opt/media-core/media-core version` prints the identity recorded
  in step 3's build; `sudo systemctl status media-core` shows the service
  running (or `media-core doctor --state-dir /var/lib/media-core` exits 0
  with all checks `pass`).

### 5. Configure transport security

- Loopback-only (default): `serve --listen 127.0.0.1:8787`; reach the UI
  through an SSH port forward.
- Authenticated LAN: install the example drop-in
  `deploy/media-core.service.d/trusted-lan.conf` (see
  [deployment.md](../../engineering/deployment.md)) or terminate TLS at an
  approved reverse proxy.
- Remote access additionally requires the explicit trio: `--allow-remote`,
  an https `--public-origin` and `--tls-cert`/`--tls-key`.

- Verify: `sudo systemd-analyze verify media-core.service` is clean; from an
  unapproved host the port refuses or the origin guard rejects; the owner
  secret lives only in a protected env file (mode 0600), never in a unit.
- No public exposure at any point.

### 6. Configure the scratch library root

Choose the canonical content library root (absolute, non-symlinked
directory) and point media-core at it:

```sh
sudo install -d -o media-core -g media-core -m 0755 <library-root>
# In the service environment (protected env file):
#   MEDIA_CORE_STATE_DIR=/var/lib/media-core
#   MEDIA_CORE_LIBRARY_ROOT=<library-root>
```

An empty or unset `MEDIA_CORE_LIBRARY_ROOT` leaves the content library
disabled (catalog-only mode); the machine and browser Library routes stay
off. This is the migration's scratch root until step 10 confirms the import.

- Verify: after `systemctl restart media-core`, an authenticated
  `GET /api/v1/library-browser/status` returns `configured: true` with the
  chosen root; `media-core doctor` still passes.

### 7. Install the local Downloader and its Node runtime

The media-core binary itself has **no runtime dependency on Node, pnpm or
Docker** (build-time only). Node is required at runtime solely to execute the
Narou Downloader package:

```sh
# In the service environment:
#   MEDIA_CORE_NAROU_DOWNLOADER=/opt/narou-text-downloader/dist/index.js
#   MEDIA_CORE_NODE=/usr/bin/node
node --version    # record the runtime version
```

The configured script path must be absolute and non-symlinked. The
maintained downloader fetches the real `ncode.syosetu.com`; respect its rate
limits and run acquisition jobs only in bounded batches.

- Verify: `test -f /opt/narou-text-downloader/dist/index.js && test -x
  /usr/bin/node`; media-core accepts the configuration (`media-core doctor`
  passes; an invalid downloader path fails configuration resolution at
  startup, which is the check).

### 8. Configure Release Watcher sync

Two supported modes (see `deploy/media-core-acquire.conf.example`):

- File mode: release-watcher's versioned event export lands at a readable
  path; set `MEDIA_CORE_ACQUIRE_SYNC_SOURCE=/var/lib/media-core/release-watcher-events.json`
  and `MEDIA_CORE_ACQUIRE_CURSOR=/var/lib/media-core/acquire-cursor.json`.
- Command mode: set `MEDIA_CORE_ACQUIRE_SYNC_COMMAND=/usr/local/bin/release-watcher`;
  media-core invokes the fixed-argv command `events --json --after <cursor>`.

Do not share databases; consume events only.

- Verify: one manual bounded cycle works before any timer is enabled:
  `media-core acquire sync --state-dir <state-dir> --library-root <library-root> --from <events-file>`
  exits 0 and prints a report whose `events`/`applied`/`queued` counters
  match the exported events; a replay of the same file reports replays and
  creates no duplicate jobs.

### 9. Enable the acquisition timer (opt-in, last)

```sh
sudo install -d -m 0755 /etc/media-core
sudo install -o media-core -g media-core -m 0600 deploy/media-core-acquire.conf.example /etc/media-core/acquire.env
sudo editor /etc/media-core/acquire.env      # fill in the paths from steps 6-8
sudo install -m 0644 deploy/media-core-acquire.service /etc/systemd/system/
sudo install -m 0644 deploy/media-core-acquire.timer /etc/systemd/system/
# Reconcile the shipped unit with steps 4 and 6 (see the note below):
sudo install -d -m 0755 /etc/systemd/system/media-core-acquire.service.d
sudo tee /etc/systemd/system/media-core-acquire.service.d/local-paths.conf >/dev/null <<'EOF'
[Service]
ExecStart=
ExecStart=/opt/media-core/media-core acquire tick
ReadWritePaths=
ReadWritePaths=/var/lib/media-core <library-root>
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now media-core-acquire.timer
```

Path reconciliation (required): the shipped
`deploy/media-core-acquire.service` expects the binary at
`/usr/bin/media-core` and hardcodes
`ReadWritePaths=/var/lib/media-core /srv/media-core-library`. Step 4
installs the binary at `/opt/media-core/media-core` and step 6 chooses the
library root, so the drop-in above overrides `ExecStart` and
`ReadWritePaths` to match those choices (replace `<library-root>` with the
step-6 root). The alternative consistent set — install the binary at
`/usr/bin/media-core` and use `/srv/media-core-library` as the library
root — needs no drop-in, but mixing the two sets does not work: with
`ProtectSystem=strict` the tick cannot write a library root that is not in
`ReadWritePaths`, and it cannot start from a binary path that does not
exist. Verify with `systemctl cat media-core-acquire.service` (the drop-in
must be listed last) and `systemd-analyze verify media-core-acquire.service`.

The service is `Type=oneshot` with CPU/memory/time limits; the timer is
`Persistent=true` with a randomized delay, so a missed run catches up once
and an interrupted run is recovered by the next tick. Override the cadence
with a drop-in under `/etc/systemd/system/media-core-acquire.timer.d/`.

- Verify: `journalctl -u media-core-acquire.service -n 20` shows bounded
  completed cycles; overlap is prevented by oneshot semantics and the
  one-active-run-per-source constraint.

### 10. Dry-run-first import of existing books and translations

Book imports start as a preview, then a dry run, then the real import. No
book import writes a revision before the dry run was reviewed. (Translation
imports have no dry-run flag; see the limitation below.)

Stage one entry at a time under `<library-root>/inbox/`:

- a directory named `<name>/` containing canonical `NNNN.txt` chapters, or
- a single `.txt`, `.epub` or `.pdf` file named `<name>.<ext>`.

```sh
# 1. Preview: format, chapter count, extracted title, duplicate candidates:
media-core library import-preview --state-dir <state-dir> --library-root <library-root> --name <name>

# 2. Dry run: full validation, nothing published:
media-core library import --state-dir <state-dir> --library-root <library-root> \
  --name <name> --source <provider>/<id> --language ru --title "<title>" --dry-run

# 3. Review duplicates from the preview. Only then the real import
#    (add --override-duplicates solely for a reviewed, intentional collision):
media-core library import --state-dir <state-dir> --library-root <library-root> \
  --name <name> --source <provider>/<id> --language ru --title "<title>"
```

Invalid input moves the entry to `quarantine/` with a bounded reason file
and leaves the database untouched; fix the entry and repeat from step 1.

Existing translations import as external versions bound to a confirmed
source revision (never presented as machine runs). Honest limitation:
`import-translation` has **no dry-run flag** — it validates the source
revision and chapter input, then writes the version directly. The dry-run
discipline therefore applies through preparation: confirm the bound revision
exists and matches the intended source (browser Library API or the /content
UI), import one translation as a canary, verify it in the UI, and only then
batch the rest:

```sh
media-core library import-translation --state-dir <state-dir> --library-root <library-root> \
  --edition <edition-id> --source <provider>/<id> --revision <revision-id> \
  --language ru --chapters '[{"number":1,"text":"..."}]'
```

Finish with the filesystem/database reconciliation:

```sh
media-core library reconcile --state-dir <state-dir> --library-root <library-root> --dry-run
media-core library reconcile --state-dir <state-dir> --library-root <library-root>
```

- Verify: each preview prints the expected format/chapters; each dry run
  exits 0 without a `revision_id`; the real import returns `status: imported`
  with a revision id; `reconcile --dry-run` reports no inconsistency before
  the real reconcile runs. Spot-check one imported work in the /content UI.

### 11. DEV Translator Agent access

The Translator Agent runs on DEV and talks to the NAS media-core over
authenticated HTTPS. The production `serve` route table registers the
machine Library API namespace (`/api/v1/library/*`, scoped bearer API keys)
whenever the Library is enabled — with or without Web UI assets (route-table
fix qualified by task 0103; the 0101/0102 "404, not registered" finding is
closed). The browser session routes (`/api/v1/library-browser/*`) remain a
separate session+CSRF boundary: a bearer key does not authenticate them, and
a session cookie does not authenticate the machine namespace. Do not work
around either boundary by scripting the other credential type.

```sh
# Create the scoped key once; store the printed secret in a 0600 file on DEV,
# never in a unit, URL, or log:
media-core api-key create --name translator-dev --scope library:read,library:write --state-dir <state-dir>

# Machine read over the production listener (loopback, or TLS off-loopback):
curl -s -w '\nHTTP %{http_code}\n' -H "Authorization: Bearer <key>" \
  https://<nas-host>:<port>/api/v1/library/works/<work-id>
# Expected: HTTP 200 with the work envelope. Without the bearer header:
# HTTP 401 (never 404 — a 404 here means a pre-fix binary is running).
```

Bearer authentication is accepted on loopback, or off-loopback only over
TLS; never send a key over plaintext LAN/HTTP. Re-qualification evidence:
`bash tests/integration/run-qualification.sh` (stage
`production-machine-api`).

### 12. Smoke and operator acceptance record

```sh
/opt/media-core/media-core version                          # matches step 3/4 identity
media-core doctor --state-dir <state-dir>                   # all checks pass
media-core list --query "<known title>" --state-dir <state-dir>   # known work readable
/opt/media-core/scripts/backup-smoke.sh <state-dir> <backup-dir> media-core-postmigration-
```

Record in the acceptance record: commit SHA and artifact hashes, service
unit state, schema version (`media-core doctor`), backup ids and timestamps,
smoke results, and the identity of whoever ran each step. Only then report
the deployment as done. Until then the status stays "not deployed / not
verified".

### Rollback

- Service: `sudo systemctl stop media-core`, reinstall the previous binary
  (verified by its recorded hash), restart. If the schema changed, restore
  the matching backup: stop all handles, then
  `media-core restore <archive> --state-dir <state-dir> [--force]`.
- Content: never delete history. A bad published revision is superseded by
  pointing the source at the previous revision (immutable revisions make
  this safe); `media-core library reconcile` realigns database and disk.
- Timer/acquisition: `sudo systemctl disable --now media-core-acquire.timer`
  stops unattended cycles immediately; queued jobs stay queued.
- Record the rollback outcome (what, why, verified state after) in the
  acceptance record.

## Hard prohibitions

- No SQLite over SMB/NFS.
- No public exposure; no plaintext API keys or owner secrets over non-loopback.
- No arbitrary remote command execution via the API.
- No automated agent SSH/NAS access, ever; this runbook is operator-run.
- No book import skips the preview or the dry-run pass; the translation
  import's missing dry-run mechanism is disclosed and compensated by a
  verified source revision plus a canary import.
- Never claim NAS verified, configured or updated unless the operator
  actually executed and recorded it.
