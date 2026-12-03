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

After staging, point media-core at the absolute entry point:

```sh
export MEDIA_CORE_LIBRARY_ROOT=/srv/media-core-library
export MEDIA_CORE_NAROU_DOWNLOADER=/absolute/path/to/tmp/apk/narou-downloader/current/dist/index.js
export MEDIA_CORE_NODE=/usr/bin/node
media-core acquire job <job-id>
```

The downloader invocation is always the fixed protocol form
`node <script> episode` with request-bound environment variables; media-core
never accepts a caller-supplied executable, argv or output path. Once staged,
acquisition is network-free apart from the downloader's own fetch of the
configured chapters.

## Operator decisions that remain open

- Public fork creation, license clarity from upstream and GitHub write
  credentials are unresolved; see the downloader's `FORK-NOTICE.md`. No public
  fork, push or published release is performed here.
- APK initialization inside the downloader repository and any NAS/on-demand
  job runner belong to a separate, operator-approved task.
- Installing the staged artifact under `/opt/`, creating service users and
  enabling the acquisition timer are manual NAS actions; no SSH, NAS access
  or deployment is performed by this task.
