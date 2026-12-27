# Read-only NAS inventory (task 0111)

Observed on 2026-12-27 between 15:00 and 15:02 UTC on host `vdndisk`.
The operator explicitly authorized task 0111 as a read-only inventory of this
host. No service, timer, mount, file, database or configuration was changed,
and no migration or mutating Media Core command was run. Configuration values,
secrets, owner identity and library titles are deliberately omitted.

Baseline checkout: branch `feature/uml-0130-content-ui` at
`6593be58bb94aa66213cca84bdba61f1adb5b776`.

## Installed binaries and hashes

| Path | Identity | Mode / owner | Size | SHA-256 |
| --- | --- | --- | ---: | --- |
| `/opt/media-core/media-core` | `media-core v0.1.0 (commit b62b2d1, built 2026-11-23T19:37:54Z, go go1.26.0)` | 0755 `media-core:media-core` | 22,627,946 | `bd3d4ed1355c0023e40965c9c174ee7e8965b47a6635f7bd22ab815d90f8f967` |
| `/opt/media-core/scripts/backup-smoke.sh` | installed backup/restore smoke helper | 0755 `media-core:media-core` | 1,966 | `9673604d883a1be5ebea3893c6ba0d2280797fc9c6393f9712b57dd2f0098786` |
| `/opt/media-core/scripts/backup_retention.py` | installed retention helper | 0644 `media-core:media-core` | 5,842 | `cd45ee2aed00d06fb57432ce1e9aff09b7519f8c6fa3a9c4b5bb1318f8374246` |
| `/opt/release-watcher/current/release-watcher` | `release-watcher 0.2.0`, commit `c7f996b30d9e055ad71511307bbdd77184c667c9`, built `2026-11-06T16:13:56Z` | 0755 `root:root` | 14,618,784 | `8d15f3e0f02a6996ed45317b52dadca354e3e83dd1a73d222982c7684d8eeb7c` |

`/opt/release-watcher/current` is a symlink to
`/opt/release-watcher/releases/c7f996b30d9e055ad71511307bbdd77184c667c9`;
an additional older release directory `4d08eff121b691478236a5330e002460b74df1ec`
is present. The installed Release Watcher (`c7f996b`) is older than the
verified campaign branch `codex/uml-w1-rw-0040` at `78b0505`; compatibility
with the newer Media Core branch was not tested here.

No `/usr/bin/media-core` or `/usr/local/bin/media-core` is present. The
installed binary was invoked only with its stateless `version` subcommand.

## Active units, overrides and service identities

Accounts: `media-core` = UID 994 / GID 982; `release-watcher` = UID 995 /
GID 983. Unit `User`/`Group` and running processes matched those accounts.

| Unit | State at observation | Fragment / drop-ins |
| --- | --- | --- |
| `media-core.service` | active running since 2026-12-17T17:23:49Z | `/etc/systemd/system/media-core.service`; drop-ins `resource-limits.conf`, `trusted-lan.conf` (the latter replaces `ExecStart` for Trusted LAN) |
| `media-core-mcp.service` | active running since 2026-12-17T17:23:49Z | `/etc/systemd/system/media-core-mcp.service`; resource limits inline; Streamable HTTPS listener on the Trusted LAN |
| `media-core-backup.service` / `.timer` | service inactive/dead after success; timer active waiting, daily, next 2026-12-28T00:00:00Z | fragment plus `media-core-backup.service.d/resource-limits.conf` |
| `media-core-replica.service` / `.timer` | service inactive/dead after success; timer active waiting, daily 00:30 UTC, next 2026-12-28T00:30:00Z | `/etc/systemd/system/media-core-replica.*` |
| `release-watcher-mcp.service` | active running since 2026-12-17T17:23:49Z | `/etc/systemd/system/release-watcher-mcp.service` |
| `release-watcher.service` / `.timer` | service inactive/dead; timer active waiting, daily with randomized delay, next 2026-12-28T04:16:00Z | `/etc/systemd/system/release-watcher.*` |

`md0` and `release-watcher` are the only application service accounts
observed in these units. No `media-core-acquire.service`,
`media-core-acquire.timer`, translator unit or downloader unit is installed.
`/etc/media-core` does not exist. The Release Watcher environment files exist
at `/etc/release-watcher/environment` (0600 `release-watcher`) and
`/etc/release-watcher/mcp.env` (0600 `root`); their values were not read into
this report. Media Core unit environment is empty, and `/opt/media-core/tls`
holds the MCP certificate and a 0600 private key, whose contents were not
recorded.

## Paths and filesystems

| Purpose | Path | Owner / mode | Filesystem identity |
| --- | --- | --- | --- |
| Media Core state | `/var/lib/media-core` | `media-core:media-core`, 0700 | local LVM ext4 `/dev/mapper/ubuntu--vg-ubuntu--lv`, UUID `75375cc8-c66d-4c89-8201-29d60b2a4d87`, mounted at `/` |
| Media Core backups | `/var/backups/media-core` | `media-core:media-core`, 0700 | same local LVM ext4 root filesystem |
| Media Core installation | `/opt/media-core` | `media-core:media-core`, 0755 | local root filesystem |
| Release Watcher state | `/var/lib/release-watcher` | `release-watcher:release-watcher`, 0700 | local LVM ext4 root filesystem |
| Release Watcher backups | `/var/backups/release-watcher` | `release-watcher:release-watcher`, 0700 | local LVM ext4 root filesystem |
| Release Watcher installation | `/opt/release-watcher/current` | `root:root`, symlink | local root filesystem |

The installed Media Core `ExecStart` for serve and MCP names only
`--state-dir /var/lib/media-core`; it has no `--library-root`, no
`MEDIA_CORE_LIBRARY_ROOT` in `systemctl show -p Environment`, and no
`/etc/media-core` environment file. The effective library root could not be
verified independently because the state directory and process environment
are private (0700 / different UID). This is recorded as an uncertainty, not
as proof that a library is configured or absent.

## Mounted Safe volume

`/srv/nas/safe` is a local ext4 filesystem on `/dev/md0`, UUID
`6a27279e-3e27-40cf-97c3-b8849b6ca974`, mount option `rw,relatime`.
`findmnt -T /srv/nas/safe` and
`findmnt -T /srv/nas/safe/.media-core-verified` both resolve to `/dev/md0`
and the same UUID. `/proc/mdstat` reports `md0` active RAID1 with members
`sdb[0]` and `sdf[1]`, `[2/2] [UU]`, with no degraded member observed.

Space reported by `df -B1 /srv/nas/safe`:

- total: 313,775,095,808 bytes (~292.2 GiB)
- used: 211,774,328,832 bytes (~197.2 GiB)
- available: 85,987,110,912 bytes (~80.1 GiB)
- use: 72%

`/srv/nas/safe/.media-core-verified` exists as a real directory (not a
symlink), mode 0700, owner `media-core:media-core`, on the same `md0` mount.
The directory parent `/srv/nas/safe` itself is mode 2775 `virtusdno:virtusdno`.
No user file names or library contents were listed or read.

## Last backup and restore target

- Standard Media Core backup/smoke timer last succeeded at
  2026-12-27T00:00:03Z. Journal output names
  `/var/backups/media-core/media-core-auto-20261227T000003Z`, with
  `backup smoke ok`. The directory itself is not listable by the inventory
  account, so archive contents and retention counts were not independently
  enumerated.
- Replica snapshot last succeeded at 2026-12-27T11:35:46Z on
  `/dev/md0`; journal output names
  `/srv/nas/safe/.media-core-verified/media-core-auto-20261227T113544Z`.
  The service runs `findmnt` against `/dev/md0`, rejects a symlinked target
  directory, and uses the same `backup-smoke.sh` helper with prefix
  `media-core-auto-`.
- `backup-smoke.sh` creates a consistent Media Core snapshot, then restores
  it into a fresh temporary state directory created by `mktemp -d` (private
  temporary directory for the systemd unit), runs a read-only `list` there,
  and writes a `.verified` marker. It does not restore into or restart the
  live state directory. No persistent restore target or live restore was
  observed or performed.
- Both backup copies are on this same host (one on the system SSD/LVM root,
  one on `md0`); no off-host copy or independent restore location was
  verified.

## Release Watcher and possible downloader

Release Watcher is installed at `/opt/release-watcher/current` (version
0.2.0, commit `c7f996b30d9e055ad71511307bbdd77184c667c9`) with state in
`/var/lib/release-watcher` and an active MCP service. It was not invoked
during this inventory. Its installed binary hash and manifest were read only.

No file or directory matching `narou` or `downloader` was found in the
searchable paths `/opt`, `/usr/local`, `/var/lib`, `/srv`, `/home/virtusdno/bin`
and `/etc` (depth 4), and no acquisition/downloader/translator systemd unit
was found. Node (`/usr/local/bin/node`, v22.23.2) and pnpm are present, but no
Node downloader package was located. Because protected configuration files
and the Media Core state directory cannot be read by this account, the
absence of a custom downloader path in private configuration is not proven.
No downloader, Release Watcher binary, model or translation worker was
executed.

## Negative and interrupted observations

- `sudo -n true` failed with `a password is required`; no privilege
  escalation was attempted.
- Listing `/var/lib/media-core`, `/var/backups/media-core`,
  `/var/lib/release-watcher`, `/var/backups/release-watcher` and
  `/srv/nas/safe/.media-core-verified` returned `Permission denied`. The
  inventory stopped at metadata inspection rather than opening databases,
  changing permissions or reading private configuration.
- `/etc/media-core` is absent, so no acquisition environment file was found
  at the documented location and no acquisition unit was present.
- Because of the private state directory and unreadable process environment,
  the deployed library root and any configured downloader path remain
  unverified. This is the explicit stop/uncertainty case for review; no
  service or data change was needed to make progress.

## Commands used (sanitized, read-only)

`systemctl list-units`, `systemctl list-unit-files`, `systemctl cat`,
`systemctl show`, `systemctl list-timers`, `ps`, `sha256sum`, `stat`,
`findmnt`, `df -B1`, `lsblk`, `cat /proc/mdstat`, `id`, `journalctl` (service
status lines only), `find` for downloader names, and
`/opt/media-core/media-core version` (no state directory or database
argument). No `init`, `serve`, `mcp`, `backup`, `restore`, `list`,
`acquire` or other state-opening Media Core command was run.

## Rollback and change record

No change was made to services, timers, mounts, binaries, configuration,
databases or user files. Rollback is therefore not applicable. Follow-up
tasks remain separate: 0116 (rollback proof), 0117 (Safe storage and catalog
rollout), 0181 (runtime storage-identity guard), and 0134/0041 (downloader
and Release Watcher qualification).
