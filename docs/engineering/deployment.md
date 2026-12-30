# Deployment

This document describes how to build the release artifacts and run
media-core on a host. media-core is a single static Go binary: the HTTP
API, the embedded web UI, the CLI and the MCP stdio server all live in it.
There is no runtime dependency on Node, pnpm or Docker; the only
filesystem requirements are the state directory and, for remote access,
TLS certificate files.

## Release artifacts

`scripts/build-release.sh` builds the complete release. It is the only
step that needs a toolchain beyond Go: the frontend build runs
`pnpm --dir web exec vite build`, after which the script stages and
validates the assets before embedding them. The script:

1. Builds the frontend with Vite.
2. Stages the build in a temporary directory and validates it: the index
   shell is non-empty, it references no external `http(s)` resources, and
   every local reference resolves to a staged file. A manifest with each
   file's name, size and SHA-256 is written alongside and then verified at
   runtime against the real staged files: complete file set, no self-entry,
   matching sizes and hashes. The build script runs the gate itself with
   absolute staging paths: the manifest check while staged files exist, and
   `MEDIA_CORE_RELEASE_GATE=1 go test ./tests/packaging -run TestPackageReleaseArtifacts`
   after linking to fail if either release binary is missing. A standalone
   `go test` without the gate flag may skip when artifacts are absent; the
   release gate cannot skip the manifest check.
3. Swaps the validated build into `internal/webassets/dist` only after the
   validation passes, then links `CGO_ENABLED=0` binaries for
   `linux/amd64` and `linux/arm64` with the build identity
   (`-ldflags -X` into `internal/buildinfo`: version, short commit, UTC
   build time). The version defaults to `dev` and can be pinned with
   `MEDIA_CORE_VERSION=<version>`.
4. Verifies both artifacts' ELF magic and target machine types with
   `go test ./tests/packaging -run TestPackageReleaseArtifacts`, then
   smoke-tests the host-matching artifact (`version`, `init`, `list` in a
   throwaway state dir). The other architecture is format-checked only: it
   is linked and its ELF machine type is verified, but it is not executed
   when the host cannot run it.
5. Restores the tracked placeholder in `internal/webassets/dist`, so the
   working tree stays clean; the release binaries in `release/` keep the
   real assets.

Artifacts:

```
release/
  media-core-linux-amd64
  media-core-linux-arm64
  SHA256SUMS
```

`SHA256SUMS` is rewritten on every build with bare file names, so an operator
can verify a copied artifact set with `sha256sum -c SHA256SUMS` on the target
host.

Both are statically linked (`CGO_ENABLED=0`), self-contained, and embed
the validated UI. `media-core version` prints the identity line:
`media-core <version> (commit <commit>, built <time>, go <go>)`.

The embedded UI is the validated build when the script has run and the
tracked placeholder otherwise; the placeholder renders a notice that the
release build has not been staged. Staged build files are git-ignored
(`internal/webassets/dist/*` except the placeholder); `release/` is
git-ignored as well. Nothing in the build publishes: no tag, no push, no
upload.

## Running the service

The state directory holds the database, the owner secret and the
maintenance lock. Initialize it once:

```
media-core init --state-dir <dir>
```

Then serve. The default listener is loopback; there is no wildcard
fallback.

```
media-core serve --state-dir <dir>
```

The UI is served same-origin at `/` (with client-side route fallback),
the API under `/api/v1`, and the owner-secret login at
`POST /api/v1/session`. Static assets under `/assets/` are served
`immutable` (Vite hashes their names); the index shell is served
`no-cache` so a new release is picked up on the next load.

### Remote access

The supported remote topology keeps the listener on loopback and tunnels
through SSH, so the TLS and origin configuration stays out of the
tunnel:

```
ssh -N -L 8480:127.0.0.1:8480 user@host
```

pointed at a local `media-core serve --state-dir <dir> --listen
127.0.0.1:8480`. The browser then talks to `http://127.0.0.1:8480` and
the loopback security policy (host and origin checks) is unchanged.

A directly reachable listener is also possible but requires **all** of:
`--allow-remote`, an https `--public-origin`, and `--tls-cert` /
`--tls-key` files. Missing any of them is a validation error before the
listener binds. The public origin must be https with a host and no
credentials; the origin is the only accepted `Origin` for unsafe
requests, and the session cookie is bound to it.

Trusted LAN is a separate, explicit mode for other devices on a home
network. It is never inferred from a private IP, and it never changes the
remote HTTPS rules above. See [Trusted LAN deployment](#trusted-lan-deployment).

### Owner secret

The owner secret is created only by `media-core owner generate --state-dir
<dir>` and stored in the state directory with mode 0600; neither `init` nor
`serve` creates it, and login fails with a distinct "not configured" 401
until it exists. It never leaves the state directory: backups and exports never
include it, and restore retains the destination's own secret file. v2
backups do include selected cover bytes, but no owner secret, session
material or TLS key. Regeneration is idempotent and never overwrites an existing
secret, so a forgotten secret is an operator recovery decision, not a
`generate` retry. Sessions are in-memory and do not survive a restart.

## MCP

`media-core mcp --state-dir <dir>` speaks MCP over stdio with the same
state; it starts no listener and needs no Node. Clients connect over a
local pipe or an SSH-forwarded stdio session, which keeps the same
loopback-only posture as the service. `media-core mcp --http` opts into a
loopback Streamable HTTP listener mounted only at `/mcp`; every request
needs the state directory's owner secret as a Bearer token, and a
non-loopback bind requires the same allow-remote + https public-origin +
TLS trio as `serve`. The Origin guard is configured by the SDK; `serve`
never mounts an MCP endpoint.

## Unsupported architectures

The release script always builds both `linux/amd64` and `linux/arm64`,
but it can only execute the binary that matches the host. It invokes the
packaging test for both artifacts, which checks the ELF magic and the
`e_machine` field against the target architecture; the non-host artifact is
then reported as format-checked only. Run it on a matching host (or
emulator) for a full smoke.

## First-run setup (operator runbook)

1. Install the binary and keep state outside the checkout: `/opt/media-core/media-core`, state in `/var/lib/media-core` (directory 0700, files 0600).
2. `media-core init --state-dir /var/lib/media-core` creates and migrates the database. It does **not** create the owner secret.
3. `media-core owner generate --state-dir /var/lib/media-core` writes a 256-bit secret to a 0600 file and prints it once to the local operator's stdout; `owner show` displays it again locally. Never put it in a unit file, workflow, URL or browser storage.
4. Start with `media-core serve --state-dir /var/lib/media-core --listen 127.0.0.1:8787` (or enable the example `deploy/media-core.service`). Log in from the same host or through an SSH port forward; direct remote access additionally requires `--allow-remote`, an https `--public-origin` and a TLS certificate/key.

## Service management

`deploy/media-core.service`, `deploy/media-core-backup.service` and `deploy/media-core-backup.timer` are examples, not an installation step. They use a dedicated `media-core` account, `NoNewPrivileges`, `ProtectSystem=strict`, `RestrictSUIDSGID` and explicit `ReadWritePaths` for the state and backup directories; they contain no secret values. Review paths and the account before enabling any unit.

The backup unit sets `Environment=MEDIA_CORE_BIN=/opt/media-core/media-core`; the smoke script defaults to that installed absolute path and rejects a relative or non-executable override, so a scheduled run does not depend on `PATH`. Before enabling the timer, create `/var/lib/media-core` and `/var/backups/media-core` owned by `media-core` with mode 0700, install the binary at `/opt/media-core/media-core` and the executable script at `/opt/media-core/scripts/backup-smoke.sh`, and verify that the service account can read the working directory and open `<state-dir>/maintenance.lock` for the shared backup lock. `ProtectSystem=strict`, `ProtectHome` and `PrivateTmp` are compatible with the smoke because only the state and backup directories (plus the private temp directory) need writes; a running `serve`/`mcp` process only holds the shared lock and does not block a backup. The timer uses `Persistent=true` and `WantedBy=timers.target`, so a missed run is executed after reboot. Errors exit non-zero, and neither unit nor script log the owner secret. `tests/packaging/deployment_test.go` checks these configuration invariants and runs a systemd-like smoke with an explicit binary path; it does not start real systemd.

## Opt-in acquisition timer (ADR-0024)

`deploy/media-core-acquire.service` and `deploy/media-core-acquire.timer` are optional, non-resident units for unattended acquisition. The service is `Type=oneshot` with CPU, memory and time limits; the timer uses `Persistent=true`, an `OnCalendar` interval and a randomized delay. An interval drop-in under `/etc/systemd/system/media-core-acquire.timer.d/` overrides the cadence; `deploy/media-core-acquire.conf.example` lists the required environment. Overlap is prevented by systemd oneshot semantics and the existing one-active-run-per-source database constraint, not by a resident process.

Enable with `systemctl enable --now media-core-acquire.timer` only after the operator has configured the state dir, library root, event source and downloader. A missed run catches up once via `Persistent=true`; an interrupted run is recovered by the next tick through lease recovery. Nothing is installed, enabled or contacted by this repository: NAS deployment remains a manual operator action.

`bash scripts/check-acquire-units.sh` verifies the unit contract locally without systemd or root.

## Backup and restore smoke

`scripts/backup-smoke.sh <state-dir> <backup-dir> [prefix]` creates a consistent snapshot archive, restores it into a fresh temporary state directory and runs a read there. v2 archives include the selected cover bytes referenced by active rows, so a restore brings the covers back without network access; current cache writes are capped at 64 MiB, which normally bounds the extra archive size. The timer passes the prefix `media-core-auto-`; a manual invocation defaults to `media-core-smoke-`. It never stops the service, changes the live database or publishes anything. The destination directory must be outside the state directory. Run it manually after setup and schedule it with `deploy/media-core-backup.timer` (daily by default). A real restore of a live state remains an explicit operator action: stop all handles first, validate the archive, then use `media-core restore <archive> --state-dir <dir> [--force]`.

## Trusted LAN deployment

Trusted LAN serves the unmodified Go binary over plain HTTP on one
explicitly chosen private interface. There is no reverse proxy, Caddy,
Nginx, Docker, second IP per application, built-in DNS server or public
HTTPS. The NAS DNS name is resolved by the router or another local DNS
server that the operator controls; Media Core never changes network or
router configuration.

```
media-core serve \
  --state-dir /var/lib/media-core \
  --trusted-lan \
  --listen <NAS_LAN_IP>:8787 \
  --lan-host media.home.arpa
```

`--trusted-lan` must be explicit. Without it the default stays
`127.0.0.1:8787`, and a non-loopback bind still requires the full remote
HTTPS trio. The listener must be a concrete RFC1918 IPv4 address
(`10/8`, `172.16/12`, `192.168/16`) or an IPv6 ULA in `fc00::/7`.
Wildcards (`0.0.0.0`, `::`), loopback, link-local, multicast, public IPs,
hostnames and an IPv4-mapped IPv6 address are rejected before binding.
`--lan-host` accepts exactly one lowercase DNS name without scheme, port,
path or wildcard; `home.arpa` is the recommended home zone, while `.local`
(mDNS) is rejected. The two accepted `Host` spellings are the listener IP
and the configured name on the same port, and the only accepted unsafe
request `Origin` values are their `http://` forms. Unknown Host, foreign or
missing Origin, missing CSRF token and missing session are all refused;
there is no permissive CORS, no wildcard and no security-header downgrade.

### Security limits (read before enabling)

HTTP is **not** a secure context and does not encrypt anything. The owner
secret sent at login, the session cookie and all library traffic travel in
clear text on the LAN. A malicious device on the same network can sniff or
modify them, and a private IP or a local DNS name does **not** by itself
prove isolation from the internet. Enable Trusted LAN only on a trusted
home network, restrict TCP/8787 with the NAS firewall to known LAN clients,
and keep WAN/UPnP forwarding closed. Never reuse the owner secret on an
untrusted network. The session cookie stays `HttpOnly` and `SameSite=Strict`;
it is deliberately **not** `Secure` on HTTP (a `Secure` cookie would not be
returned and login would fail), while HTTPS remote mode still requires
`Secure`. `crypto.randomUUID` is unavailable on HTTP LAN origins, so the
web client builds UUID v4 request ids from `crypto.getRandomValues`.

### 1. Find and pin the NAS LAN IP

On the NAS:

```bash
ip -4 -o addr show scope global
hostname -I
```

Use the address of the interface that reaches the rest of the home network
(for example `192.168.1.100` in examples below; substitute the real value
everywhere). In the router's DHCP client list, give the NAS a **DHCP
reservation** (static lease) bound to its MAC address, or configure a
static address on the NAS outside the DHCP pool. Without a stable address,
the DNS A record silently points at the wrong host after a lease change.

### 2. Create the local DNS record

In the router's Local DNS / DNS Hostnames / DHCP DNS page, add an A record:

```
media.home.arpa → <NAS_LAN_IP>
```

Use `home.arpa`, not `.local`: `.local` is normally owned by mDNS and a
plain DNS A record there is unreliable. Do not point the record at a public
DNS provider, and do not configure the router to forward this zone to the
internet. If the router cannot hold local records, an operator may install
AdGuard Home or Pi-hole as an **optional** alternative; neither is required
by Media Core.

Several applications can share the NAS IP because each owns its own port:

```
media.home.arpa      A → <NAS_LAN_IP>     http://media.home.arpa:8787
inventory.home.arpa  A → <NAS_LAN_IP>     http://inventory.home.arpa:8080
releases.home.arpa   A → <NAS_LAN_IP>     http://releases.home.arpa:9090
```

ResLedger and Release Watcher above are illustrative only. Each application
listens on its own port and handles its own requests; Media Core neither
proxies nor depends on them.

### 3. Why the port stays in the URL

DNS maps a name to an IP address only; it does not advertise TCP ports and
browser HTTP requests do not use DNS SRV records for ordinary web URLs.
Therefore the URL must spell the port: `http://media.home.arpa:8787`.
The hostname and the IP both work, both with `:8787`, and only those two
spellings are accepted by the server.

### 4. Verify DNS from each client

```bash
getent hosts media.home.arpa
nslookup media.home.arpa      # Windows / macOS alternative
```

The result must be `<NAS_LAN_IP>`. On Windows PowerShell use
`Resolve-DnsName media.home.arpa`.

### 5. Open the UI

- Linux: `xdg-open http://media.home.arpa:8787`
- macOS: `open http://media.home.arpa:8787`
- Windows: open the URL in Edge/Chrome; `start http://media.home.arpa:8787` also works.

On a phone, use the browser address bar on the same Wi-Fi:
`http://media.home.arpa:8787`. Sign in with the owner secret generated by
`media-core owner generate --state-dir /var/lib/media-core`.

If a device uses an external DNS resolver, VPN or Android/iOS Private DNS
(DoT/DoH), its resolver may never see the router's local zone. Point that
device at the router as its DNS server, add the zone/record to the DNS
server it actually uses, or exclude `home.arpa` from private/secure DNS
forwarding. A working IP URL with a failing hostname URL means DNS, not
Media Core, is the problem.

### 6. Verify firewall and WAN exposure

From another LAN device:

```bash
curl -I http://media.home.arpa:8787/
nc -vz <NAS_LAN_IP> 8787
```

On a network outside the home, `curl --connect-timeout 5
http://<NAS_PUBLIC_IP>:8787/` must fail (timeout/connection refused).
Check the router for WAN port forwards and UPnP rules covering 8787, and
the NAS firewall (for example `ufw status verbose`) for an explicit allow
from the LAN subnet only. Do not treat RFC1918 addressing as a firewall.

### 7. Verify Origin, HTTP and proxy assumptions

The browser must request exactly `http://media.home.arpa:8787` (or the
exact IP). A page opened from `http://some-other-name:8787` is rejected as
an invalid Host, and a form posted from a different origin is rejected as
an invalid Origin even if the URL is correct. There is no HTTPS listener in
Trusted LAN mode; use an SSH tunnel or the authenticated TLS remote trio if
encryption is required. Requests go straight to the Go listener: a browser
DevTools network entry should show `http://media.home.arpa:8787/api/v1/...`
with no proxy hop.

### 8. Systemd drop-in (Ubuntu NAS)

Keep `deploy/media-core.service` unchanged; install the example drop-in
after replacing the placeholder IP and hostname:

```bash
sudo install -d -m 0755 /etc/systemd/system/media-core.service.d
sudo install -m 0644 deploy/media-core.service.d/trusted-lan.conf \
  /etc/systemd/system/media-core.service.d/trusted-lan.conf
sudo editor /etc/systemd/system/media-core.service.d/trusted-lan.conf
sudo systemd-analyze verify /etc/systemd/system/media-core.service
sudo systemctl daemon-reload
sudo systemctl restart media-core
systemctl --no-pager status media-core
```

The drop-in clears the default `ExecStart`, sets the Trusted LAN command,
waits for `network-online.target`, and inherits the dedicated user,
`NoNewPrivileges`, `ProtectSystem=strict`, `ReadWritePaths`, restart policy
and backup timer from the base units. It contains no secrets. Remove the
drop-in and reload to return to the loopback default.

### 9. Install commands on an Ubuntu NAS

```bash
sudo useradd --system --home-dir /nonexistent --shell /usr/sbin/nologin media-core
sudo install -d -o media-core -g media-core -m 0700 /var/lib/media-core /var/backups/media-core
sudo install -d -o media-core -g media-core -m 0755 /opt/media-core /opt/media-core/scripts
sudo install -o media-core -g media-core -m 0755 release/media-core-linux-amd64 /opt/media-core/media-core
sudo install -o media-core -g media-core -m 0755 scripts/backup-smoke.sh /opt/media-core/scripts/backup-smoke.sh
/opt/media-core/media-core init --state-dir /var/lib/media-core
/opt/media-core/media-core owner generate --state-dir /var/lib/media-core
sudo install -m 0644 deploy/media-core.service /etc/systemd/system/media-core.service
sudo install -m 0644 deploy/media-core-backup.service /etc/systemd/system/media-core-backup.service
sudo install -m 0644 deploy/media-core-backup.timer /etc/systemd/system/media-core-backup.timer
```

Use the `linux-arm64` artifact on ARM NAS hardware. Then follow the drop-in
steps above and enable `media-core.service` and `media-core-backup.timer`
only after reviewing paths and the firewall. No unit file contains the owner
secret; keep the printed secret in the operator's password manager.

## CI and release gate

`.github/workflows/ci.yml` runs build, vet, tests, race tests, shell syntax, structural checks, TypeScript, Vitest, Playwright and a local release build on every push/PR. `.github/workflows/release-gate.yml` re-runs that verification and uploads a local Actions artifact containing both binaries and `SHA256SUMS`.

The `gate` job resolves the version and commit from the exact checked-out SHA, builds both binaries and checks their embedded identity before it hashes them or writes the artifact. A separate `publish` job runs only when the gate succeeded, the event is a tag push and the tag starts with `v`. It uses the built-in `GITHUB_TOKEN` with `contents: write` on that job alone; no personal access token is needed. `workflow_dispatch` runs the same checks and artifact upload but never publishes. If a release for the tag already exists, publication refuses to overwrite it. After uploading, the workflow downloads each asset and the release page from `https://github.com/` without any `Authorization` header and re-checks the downloaded bytes against `SHA256SUMS`. None of these jobs deploys to a NAS.

## Downloading a published release

Version tags look like `v0.1.0`. The release page is
`https://github.com/HaidaDaniel/media-core/releases/tag/<tag>`; assets are
served publicly over HTTPS without a token or GitHub login:

```bash
TAG=v0.1.0
BASE="https://github.com/HaidaDaniel/media-core/releases/download/$TAG"
curl --fail --location --silent --show-error --remote-name "$BASE/SHA256SUMS"
curl --fail --location --silent --show-error --remote-name "$BASE/media-core-linux-amd64"
curl --fail --location --silent --show-error --remote-name "$BASE/media-core-linux-arm64"
```

Use only the artifact for the NAS architecture: `media-core-linux-amd64`
for `x86_64`, `media-core-linux-arm64` for `aarch64`. To confirm that assets
are public, run a plain HTTPS request with no credentials:

```bash
curl --fail --location --silent --show-error --output /dev/null \
  --write-out '%{http_code}\n' "$BASE/SHA256SUMS"
```

The result must be `200`. A redirect to a signed CDN URL is normal; no
`Authorization` header is sent and no token is required.

## Verifying SHA256SUMS

`SHA256SUMS` is generated by the release gate from the exact binaries that
are published. Check it in the same directory as the downloads before
installing anything:

```bash
sha256sum --check SHA256SUMS
```

Every line must print `OK`. A missing file, a changed hash or a failed
download must stop the installation; do not install a binary whose checksum
was not verified. Optionally verify the embedded identity too:

```bash
./media-core-linux-amd64 version
```

The version must equal the release tag and the short commit must be a prefix
of the full source commit shown on the release page.

## Installing a published release on the NAS

This is an operator action on the NAS; the workflow never deploys or changes
NAS configuration. After verifying the checksum, install the matching binary
and continue with [first-run setup](#first-run-setup-operator-runbook) and
[Trusted LAN deployment](#trusted-lan-deployment):

```bash
sudo useradd --system --home-dir /nonexistent --shell /usr/sbin/nologin media-core
sudo install -d -o media-core -g media-core -m 0700 /var/lib/media-core /var/backups/media-core
sudo install -d -o media-core -g media-core -m 0755 /opt/media-core /opt/media-core/scripts
sudo install -o media-core -g media-core -m 0755 media-core-linux-amd64 /opt/media-core/media-core
/opt/media-core/media-core version
/opt/media-core/media-core init --state-dir /var/lib/media-core
/opt/media-core/media-core owner generate --state-dir /var/lib/media-core
sudo install -o media-core -g media-core -m 0755 scripts/backup-smoke.sh /opt/media-core/scripts/backup-smoke.sh
sudo install -m 0644 deploy/media-core.service /etc/systemd/system/media-core.service
sudo install -m 0644 deploy/media-core-backup.service /etc/systemd/system/media-core-backup.service
sudo install -m 0644 deploy/media-core-backup.timer /etc/systemd/system/media-core-backup.timer
```

Replace `media-core-linux-amd64` with `media-core-linux-arm64` on ARM NAS
hardware. The unit files and the optional Trusted LAN drop-in are still
reviewed and enabled by the operator from the checkout, not by CI. Upgrades
replace only `/opt/media-core/media-core`; the state directory, owner secret
and backup history are never touched by a release download.

### Upgrading an installed Media Core from a GitHub Release

1. Take a backup first: `media-core backup create --state-dir /var/lib/media-core --dest /var/backups/media-core` (see [backup and restore](#backup-and-restore-smoke)). Record the archive path.
2. Download the new tag's `SHA256SUMS` and the artifact for your architecture, then run `sha256sum --check SHA256SUMS` as described above.
3. Stop the service: `sudo systemctl stop media-core`. A running process holds the maintenance lock, so restoring while it runs is refused.
4. Replace only the binary: `sudo install -o media-core -g media-core -m 0755 media-core-linux-amd64 /opt/media-core/media-core`.
5. Start it and let migration 0014 run on the existing state directory: `sudo systemctl start media-core && systemctl --no-pager status media-core`. The new `work_artwork` table is created in place; all existing rows are preserved.
6. Verify: `/opt/media-core/media-core version` must show the new tag, and `/opt/media-core/media-core doctor --state-dir /var/lib/media-core` must report the current schema. Open the UI and confirm the library still shows all works.
7. Rollback: stop the service, reinstall the previous release binary from its own verified archive, and restore the database backup taken in step 1 if the schema changed. Never run an older binary against a newer schema without restoring; `CheckSchema` refuses it by design. Re-select covers after a rollback across the 0014 boundary if the cache was cleared.

## Retention

Automatic archives (`media-core-auto-<UTC timestamp>`) receive a `.verified` marker only after a new archive passes restore smoke. `scripts/backup_retention.py <backup-dir>` keeps the newest 7 UTC daily, 4 ISO-weekly and 3 monthly buckets, always keeps the newest verified archive, and deletes only automatic, marked archives. Manual archives, unknown names and symlinks are never touched; deletions run under a bounded lock and only after the successful smoke that invoked the script. Use `--dry-run` to print the exact deletion plan without changing files. Retention is not a substitute for a separate copy on another physical medium.

## Deployment qualification record (M7, task 0102, 2026-12-15)

Local-only qualification of the current build for a later operator-run NAS
migration. Nothing was deployed, no NAS was contacted, no tag was created.

- Build: `bash scripts/build-release.sh` passes. The script now writes
  `release/SHA256SUMS` on every build (bare file names); `sha256sum -c
  SHA256SUMS` verifies both artifacts on any host. The linked identity is
  truthful: `media-core version` printed `media-core dev (commit 03aea2f,
  built 2026-12-15T01:50:35Z, go go1.27.1)` for the qualified build, and the
  arm64 artifact was ELF-format-checked (static, aarch64) without execution
  on this x86_64 host.
- Runtime boundary: the media-core binary is a single static Go binary with
  no runtime dependency on Node, pnpm or Docker (build-time only). Node is
  required at runtime solely to execute the configured Narou Downloader
  package (`MEDIA_CORE_NAROU_DOWNLOADER` + `MEDIA_CORE_NODE`).
- Units: `deploy/media-core.service`, `deploy/media-core-backup.{service,
  timer}` and the opt-in `deploy/media-core-acquire.{service,timer}` are
  reviewed examples; `bash scripts/check-acquire-units.sh` verifies the
  acquisition unit contract locally without systemd or root.
- TLS: loopback by default; remote access requires the explicit
  `--allow-remote` + https `--public-origin` + certificate/key trio; the
  Trusted LAN drop-in is documented above.
- Backup and rollback: `scripts/backup-smoke.sh` snapshot-plus-restore smoke,
  `media-core restore` for a real restore, retention via
  `scripts/backup_retention.py`; the rollback path (previous binary, matching
  backup, superseding revisions, timer disable) is documented in the runbook.
- Integration: `bash tests/integration/run-qualification.sh` qualifies the
  multi-process pipeline offline (see
  [integration-harness.md](integration-harness.md)).
- Known deployment gap (recorded by task 0101, blocks the runbook's
  Translator Agent step): the production `serve` route table does not
  register the machine Library API namespace (`/api/v1/library/*` bearer
  routes); only the browser session routes are served. A follow-up task must
  register those routes and re-run the qualification before automated
  Translator Agent access can be configured on a real deployment.
- The operator-run migration procedure is
  [nas-deployment-runbook.md](../proposals/unified-media-library/nas-deployment-runbook.md);
  it stays PROPOSED and unexecuted until an operator runs and records it.

## Optional Safe volume startup checks (0113)

The three `safe-volume.conf` examples under `deploy/media-core.service.d`,
`deploy/media-core-acquire.service.d` and `deploy/media-core-backup.service.d`
form one opt-in set. Leave them uninstalled for stock catalog use. A running
installation needs an inventory, verified rollback copy and approved window
before changing paths. Do not guess the mount from the disk label.

- With writers stopped, verify the local filesystem mount, UUID, free space,
  directory ownership and backup destination. Check as the service account
  that `/usr/bin/findmnt -nro UUID -M /srv/safe` and
  `/usr/bin/findmnt -nro UUID -T /srv/safe/media-core/library` both return
  the expected single value. Blank, ambiguous or unreadable identity must
  stop rollout. Use a dedicated pre-existing private library (0700, same
  media-core UID and GID). Do not use a symlink, nested mount or bind alias.
- Render all three files together. Replace every example mount and library
  path with canonical absolute paths without spaces or shell metacharacters.
  Replace both occurrences of `REPLACE_SAFE_UUID` in each with the verified
  filesystem UUID. Keep SQLite local in `/var/lib/media-core`. Check the
  existing `/etc/media-core/acquire.env` against both paths. Preserve the
  absolute `/opt/media-core/media-core` binary for serve, tick and smoke.
  The example LAN override can still select the listener.
- Inspect the merged service definitions and run `systemd-analyze verify`
  on the rendered units before enabling any schedule. The manager asserts
  the mount, then each service checks the selected paths and UUID before
  starting. The tick replaces its old writable paths. Backup keeps the
  existing online v2 smoke with read-only library access. Schedule offline
  [paired backups](backup-restore.md) separately.
- Stop on a failed preflight. Inspect the mount and namespace from the
  service account before retrying. Keep the previous units and environment
  together for rollback with timers stopped. Never create a replacement root
  under an absent mount. These checks apply to startup. Task 0181 covers
  direct commands and changes while processes are running.

Keep `RestrictSUIDSGID=yes`. On vdndisk with systemd 255 the policy made
`openat2` return `ENOSYS` even for a read-only directory descriptor. Use
the component-wise Linux guard from 0187. Test the release with disposable
state, a temporary marker and the installed unit restrictions. Verify both
successful startup and refusal with a different identity before switching.
Static unit validation alone cannot establish syscall availability.

Local evidence on Linux amd64 with Go 1.27.1 and systemd 255.
`go test -count=1 -v -run TestSafeVolumeOverrides ./tests/packaging`
first failed on the missing drop-in. Sandbox verification then exposed
the missing media-core man page in the optional tick example. With its
documentation reference corrected, all three preflight scripts passed
on two successive starts with simulated matching UUIDs and unchanged UID,
mode and inode. Absent root, missing or wrong mount, different target UUID,
environment drift and symlink all refused. The temporary unit copies
including Trusted LAN passed systemd-analyze. `bash scripts/check-acquire-units.sh`
passed. No host service, actual mount, installer or NAS was used.

## Disabled paired backup window (0216)

The v2 catalog backup and replica schedules remain independent. The
paired service and timer are examples, shipped disabled. They require
separate installation and authorization. The repository never starts them.

The service runs as `media-core`. Use root-owned, non-writable installed
scripts `paired_window.py` and `paired_backup.py` under
`/opt/media-core/scripts/` and a trusted binary at `/opt/media-core/media-core`.
Review all ReadWritePaths against the actual mount layout. Provide a private
persistent `/var/lib/media-core-paired` directory, mode 0700, outside all
snapshot roots. Set the absolute paths and previously recorded identities
from [the paired helper](backup-restore.md) in the separate configuration.
Keep `PAIR_ENABLED=no` during preparation. Use actual separate loopback
HTTP ports for active listeners. The readiness probe expects an anonymous
401 from the web catalog and MCP routes. This tests authentication and
listener startup without credentials. A deployment without those local
HTTP endpoints needs a separate health adapter.

Before any activation, arrange narrowly scoped service-manager permission
to inspect the exact units and start or stop only the five names below.
The example grants no additional privileges. Refuse activation if permissions,
timeouts, automatic service recovery, independent storage, mount identity,
capacity or participation of all transfer tools have not been established.

- Writers are `media-core.service` and `media-core-mcp.service`.
- Timers are `media-core-backup.timer`, `media-core-replica.timer` and
  `media-core-acquire.timer`. Corresponding jobs block capture. Never
  interrupt their running services or stop Release Watcher.
- Use a shared advisory lock on the stable
  `/var/lib/media-core-paired/window.lock` for the entire duration of
  manual transfers and out-of-band jobs. For example, wrap each such
  command with `flock --shared --nonblock` on that path. The coordinator
  takes the same lock exclusively without waiting. A separate
  `coordinator.lock` serializes recovery with scheduled runs. Manual
  transfers cannot block restart after a crash. Uncoordinated copies,
  remounts and outside service changes cannot be fenced by this program.
  An additional reader such as a stdio client can still cause capture to
  fail at the exclusive Go maintenance lock. Leave it alone and retry later.

Invoke `paired_window.py preflight` in the prepared service environment.
The helper checks the identities, separate backing disks, paths, executable
and free space. No unit transitions occur. Only an explicitly enabled
`run` pauses running timers and writers and invokes v3 capture. The
configured 1–600 second budget includes stopping time and limits the
helper. Every stop and status call inside the window has a timeout of at most
25 seconds or the remaining budget, whichever is shorter. Restoration still
runs after expiration. OS delays or restart may exceed the capture budget. Measure the actual
window on staging before authorizing any schedule.

The coordinator durably records intent before each stop. It restarts
the previous writers and timers after capture and checks readiness before
asking the helper to stage and verify. Verification only previews retention.
The last success is recorded after verification. Check `paired_window.py status`
for age in seconds, last result and pending recovery. Busy jobs, missing
mounts, invalid configuration and health failures require investigation.
Never substitute a v2 marker or an incomplete set for a verified pair.

On a signal the coordinator aborts capture and restores the recorded set.
For a killed process systemd owns its control group and runs
`paired_window.py recover` via ExecStopPost. A pending journal is retried
before any further enabled run and consumes that attempt. After a power
loss or failed manager recovery, inspect the journal and use the recovery
action in the same authorized environment before resuming scheduling.
Repeated recovery is safe. A start or readiness failure retains the
journal and blocks verification. Recovery cannot compensate for loss of
the journal volume or a permanently unavailable service manager.
