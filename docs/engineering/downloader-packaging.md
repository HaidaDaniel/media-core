# Local Narou downloader packaging

Task 0093 provides local, reproducible packaging of the maintained
narou-text-downloader fork. It creates an artifact; it does **not** publish,
push, install system-wide, deploy to NAS or create a release tag.

## Source and artifact

- Maintained local checkout used during verification:
  `/home/nodecall/projects/personal/narou-text-downloader` at commit
  `fe038214abfafdbb508b5f26589755a7d8d9e17c` (fork origin
  `https://github.com/HaidaDaniel/narou-text-downloader.git`, upstream
  `sazanamix/narou-text-downloader`). The fork is read-only to this task.
- Output must be inside the repository's gitignored `tmp/apk/` directory, for
  example `tmp/apk/narou-downloader/current/`, so no artifact is tracked.

## Verified commands

```sh
# From the media-core repository root:
bash scripts/package-narou-downloader.sh \
  --source /home/nodecall/projects/personal/narou-text-downloader \
  --out tmp/apk/narou-downloader

bash scripts/check-narou-downloader-package.sh tmp/apk/narou-downloader/current

go test ./tests/packaging/... -run Narou -race
```

The package script rejects a source with uncommitted changes, a symlinked or
missing source directory, a failed `npm test` or `npm run build`, and any output
outside `tmp/apk/`. It builds `dist/`, copies the locked `node_modules`
closure, writes `PACKAGE.info` (package name, version, source commit, UTC build
time, entry point) and a deterministic `SHA256SUMS` over every regular file.
The check script re-verifies the manifest, checksums and canonical
`dist/index.js` entry without rebuilding or network access.

## media-core configuration

Staging an executable leaves text downloads disabled. Before authorizing a
book, qualify the artifact and confirm permission to fetch that book's text,
the request budget and access restrictions (0134). Catalog and metadata
approvals in Release Watcher apply separately. A CLI flag, policy change,
stored job, bearer scope or browser request cannot supply text permission.

The operator may configure `MEDIA_CORE_NAROU_TEXT_GRANTS` in the environments
of the intended service and worker. Use a clean absolute path in a dedicated
private directory outside library, inbox, backup and state trees. The file
must be a regular file readable by the service, mode 0400 or 0600, up to
64 KiB, with no symlinks in the path. Each nonempty LF-delimited line is
exactly `narou text <lowercase-ncode>` with single spaces. Example syntax
for a synthetic fixture follows.

```text
narou text n1234a
```

There are no wildcards, comments or URL fields. One invalid line disables
the entire file. Missing or invalid admission leaves the library, uploads,
reading and completed results available. The server and CLI read the file
again before taking a job, at the adapter boundary and before publication.
The episode URL comes from the admitted code. A producer URL cannot select
a different book. Only the operator selects the Node executable and script.

```sh
# Example service configuration. Substitute verified absolute paths.
export MEDIA_CORE_LIBRARY_ROOT=/srv/media-core-library
export MEDIA_CORE_NAROU_DOWNLOADER=/opt/narou-text-downloader/current/dist/index.js
export MEDIA_CORE_NODE=/usr/bin/node
export MEDIA_CORE_NAROU_TEXT_GRANTS=/etc/media-core/private/text-grants
media-core acquire job "$JOB_ID"
```

Replace the file atomically to grant or revoke a book. Removing the file
blocks all future text dispatches, including pre-existing jobs after restart.
An initial denial returns `not_ready` and leaves the attempt count unchanged.
An already sent request cannot be recalled. If revocation is observed after
dispatch, the attempt fails without publishing its result. For a strict
cutoff, pause dispatch and drain any active attempts before replacing the
file. If downgrading to a binary without this check, first disable the
downloader and timer.

For an offline check run `bash tests/integration/run-qualification.sh` with
`QUALIFY_WATCHER_REPO` pointing to a compatible checkout. The HTTP process
must decline a marker-only adapter. Only the fixture CLI subprocess receives
a disposable grant and the fixed loopback downloader. The synthetic grant
does not establish access rights or certify the maintained package on NAS.

## Operator decisions that remain open

- Public fork creation, license clarity from upstream and GitHub write
  credentials are unresolved; see the downloader's `FORK-NOTICE.md`. No public
  fork, push or published release is performed here.
- APK initialization inside the downloader repository and any NAS/on-demand
  job runner belong to a separate, operator-approved task.
- Installing the staged artifact under `/opt/`, creating service users and
  enabling the acquisition timer are manual NAS actions; no SSH, NAS access
  or deployment is performed by this task.

## Transferred build on vdndisk (0184)

The operator supplied the private `fe03821` Linux x86-64 bundle including
its own Node runtime. The [W1 package check](integration-harness.md#w1-with-the-transferred-package-0184)
uses this exact archive without rebuilding the local fork. The source
commit is the one declared by PACKAGE.info. Keep the transfer private.
When staging a verified package, select its bundled `bin/node` and
`dist/index.js` together. The loopback launcher is for tests only.
