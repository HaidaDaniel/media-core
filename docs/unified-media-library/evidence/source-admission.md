# Source admission and downloader provenance (task 0134)

Observed on 2026-12-27 from 15:06 to 15:08 UTC on host `vdndisk`, following
the operator-authorized read-only inventory in task 0111. This was a
read-only audit: no service, timer, file, database, grant, configuration or
network state was changed. Live source access and downloader execution
remain **blocked/off**.

Baseline checkout: branch `feature/uml-0130-content-ui` at
`f21306d111c2c95832d09e00fa151c896c6a6644`.

## Decision

No installed downloader package, exact version, checksum, protocol
qualification, source permission or approved acquisition cadence was
verified on this host. The maintained fork documented by task 0093 is also
not present here. Therefore unverified identity and permission keep text
access off. No live catalog or episode request was made, and no automatic
HTML probe was attempted.

The only operations currently allowed are read-only inspection and offline
documentation/fixture checks. A future live launch needs the explicit
pre-launch evidence listed below, including separate catalog and text
permissions. This decision does not authorize installing another copy or
enabling an acquisition unit.

## Existing installation and provenance

- No downloader installation or package artifact was found in the readable
  paths inspected: `/opt`, `/usr/local`, `/var/lib`, `/srv`, `/etc` and
  `/home` (bounded search for `narou`, `downloader` and `PACKAGE.info`).
  Only Media Core source/docs/tests reference the downloader; no
  `media-core-acquire.service` or `.timer` exists.
- `/etc/media-core` is absent. The installed Media Core units have no
  downloader flag or downloader environment setting, and
  `/opt/media-core` contains only the Media Core binary, backup helpers and
  MCP TLS material (see [0111 inventory](nas-inventory.md)).
- The repository-local packaging output `tmp/apk/narou-downloader/current`
  is absent on this host (`tmp/` itself is absent), and the documented
  maintained checkout `/home/nodecall/projects/personal/narou-text-downloader`
  does not exist here. Thus the historical reference commit
  `fe038214abfafdbb508b5f26589755a7d8d9e17c` cannot be treated as an
  installed or verified package on this host.
- No `PACKAGE.info` or `FORK-NOTICE.md` from a downloader package was found.
  The package contract in `scripts/package-narou-downloader.sh` requires
  `package=media-core-narou-downloader-local`, a version, the 40-hex source
  commit, entry `dist/index.js` and a deterministic `SHA256SUMS` over every
  regular file; `check-narou-downloader-package.sh` verifies the manifest,
  regular-entry constraint and checksums without network access. Because no
  package exists here, no package checksum was computed or verified and the
  exact installed version is **none/unverified**.
- The documented protocol is v1: operation `narou-episode-download`, output
  format `flat-utf8-txt-v1`, fixed request fields including canonical source
  identity, exactly requested positive chapters, a new staging directory,
  mode `all`, bounded attempts and `request_sha256`; the completion manifest
  must echo the request hash and canonical files with lengths and SHA-256
  for exactly the requested set. This is the repository/code contract only;
  no package was available to execute or qualify it, and the installed
  Release Watcher is v0.2.0 at `c7f996b` (older than campaign branch
  `78b0505`). Protocol conformance of a real package on a real source is
  **unverified**.

## Separate permissions: catalog and text

Catalog/metadata permission and text permission are distinct and neither
may be inferred from the other, from a Media Core policy, job, bearer
scope, browser button or CLI flag.

- **Catalog/metadata:** Release Watcher owns watch and source permission.
  Its installed version, state and private environment were not readable
  by the inventory account and no approved watch/source was identified.
  The existence of the installed Release Watcher service or its daily
  timer is not evidence of source permission. Catalog permission is
  therefore **unverified/blocked**.
- **Text:** Media Core requires an operator-controlled private file named by
  `MEDIA_CORE_NAROU_TEXT_GRANTS` in the intended service/worker environment.
  It must be a regular, non-symlinked file, mode 0400 or 0600, at most
  64 KiB, with every nonempty LF-delimited line exactly
  `narou text <lowercase-ncode>`; one invalid line disables the entire
  file. There are no wildcards, comments or URL fields. Missing, invalid,
  revoked or unwritable admission returns `not_ready` and is checked before
  claiming a job, before invoking the adapter and after validating bytes.
  The admitted code, not a producer URL, selects the fixed canonical episode
  URL. On this host `/etc/media-core` is absent, no grant file was found and
  the service environment contains no such setting, so text permission is
  **off/unverified**.

No explicit operator permission for fetching any real book's catalog or
text was recorded before this audit. Access stays off.

## Cadence, rights and stop signals

- **Cadence:** acquisition is opt-in and non-resident. There is no acquire
  timer or service installed; the supported shape is a bounded
  `media-core acquire tick` invocation with an operator-enabled systemd
  oneshot/timer, interval bounded to `1m`–`24h`, one active run per source
  and a bounded shared attempt budget. The existing Release Watcher daily
  timer scans catalog metadata only and does not authorize or schedule text
  downloads. No interval, launch window or request budget has been
  approved, so the effective acquisition cadence is **disabled**.
- **Rights:** license clarity and redistribution rights for the maintained
  fork remain unresolved (the packaging notice points to an upstream/fork
  notice that is not present here), public fork publication is not
  authorized, and no operator record admits rights for a specific source or
  book. Rights are therefore **unverified/blocked**.
- **Stop signals for any future admitted run:** replacing/removing the
  private grant file blocks future text dispatches, including pre-existing
  jobs after restart; an already sent request cannot be recalled; for a
  strict cutoff pause dispatch and drain active attempts before replacing
  the file; disable the downloader and timer before downgrading to a build
  without the permission check; missing, malformed or revoked grant returns
  `not_ready` without spending an attempt on initial denial; there is no
  automatic fallback to another client. Operator stop is to keep the timer
  disabled/stopped and remove or invalidate the grant. None of these was
  exercised against live access here.

## Evidence required before any future launch

Record in this file or a linked approved record before enabling anything:

1. installed package path, `PACKAGE.info` version/source commit, package
   `SHA256SUMS` verification result and verification that the staged
   directory is not a symlink or dirty copy;
2. protocol v1 qualification on the pinned package using offline/synthetic
   fixtures (or a separately approved live-source exercise), including
   incomplete manifest, wrong name/hash, stale revision, retry and no
   fallback cases;
3. resolved license/rights notice and explicit operator permission for the
   specific source/book, recorded separately for catalog and text;
4. Release Watcher catalog permission record for the exact source;
5. private text grant path, owner, mode and exact admitted N-code, kept
   outside library/inbox/backup/state trees;
6. approved acquisition cadence, window, attempt budget, resource limits,
   stop/rollback procedure and post-check baseline.

Until all items are present, unverified identity or permission keeps live
access off.

## Observed result and negative/interrupted case

Observed result: no existing downloader copy on this host; no package or
reference checkout to hash; no grant/config directory; no acquire unit;
catalog and text permissions unverified; live use blocked.

Negative case for review: the documented packaging source path
`/home/nodecall/...` is absent and `tmp/apk` is absent, so the package
check cannot be run and the historical reference commit is not a verified
installation. Private state/configuration directories (and any downloader
path that might be set there) remain unreadable to the unprivileged
inventory account from 0111, so the audit stopped at uncertainty rather
than escalating, installing, copying a package or probing a live HTML
source. No automatic HTML request, downloader subprocess, README/rights
bypass, service change or data change was made. Rollback is not applicable
because nothing was changed.

## Commands and limitations

Read-only inspection used `ls`, bounded `find` for downloader/package names,
`systemctl list-unit-files '*acquire*'`, `ls /etc/media-core`, and reads of
repository documentation, scripts and acquisition code. No network client,
Node downloader script, Media Core state-opening command (`init`, `serve`,
`mcp`, `backup`, `restore`, `list`, `acquire`) or Release Watcher command
was executed. This result is host-specific to `vdndisk`; it does not prove
absence of a downloader on another machine or change the separate
qualification tasks 0135/0041/0116.
