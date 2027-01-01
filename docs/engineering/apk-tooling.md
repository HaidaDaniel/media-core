# AgenticProjectKit tooling

Media Core uses [AgenticProjectKit](https://github.com/HaidaDaniel/AgenticProjectKit) only as
development tooling for task lifecycle, evidence and generated instructions. It is not a Go
module, is not imported by application code, and is not part of the runtime, the embedded web
bundle or any release artifact.

## Pinned version

Task 0252 pins the local CLI to **v0.6.14** (2027-01-01). The annotated tag
`13a5397e80d27eec0e2a5e9f98f4eadd2e3c20cf` resolves to commit
`aa78143ffb026042a0827e400c3bb5d463497039`. The root manifest and lockfile
use the full commit. The [upstream publication record](https://github.com/HaidaDaniel/AgenticProjectKit/blob/614209df52f2f73b3655cb1c4d7af24f66e7aedf/docs/delivery/workflow-v0.6.14-post-release.md#installation-by-full-commit)
lists the archive, manifest and distribution hashes.

Use Node.js 22.22.1 or newer and the project's pnpm 12.31.0.

```sh
pnpm install --frozen-lockfile
pnpm exec apk --version
pnpm exec apk doctor --json
```

Check for `result=observed`, `locked.status=matched` and the commit above.
Compare the lock integrity and the installed and launcher hashes with the
published values. The [supervised handoff](../task-system.md#supervised-handoff-for-media-core)
still requires the separate ADR-0027 profile.

For rollback, first stop writers and preserve task files, journals and Git
metadata. On an isolated installation restore the root manifest, lockfile,
workflow settings and generated instructions from before 0252. Run a frozen
install and check historical gates read-only before considering a switch.
The previous commit was `773b69aee32ba1882299dcc8db797da3dbfa6eaa`,
which differs from the v0.6.6 tag. Keep one writer version per Git repository.

## Historical pin for v0.6.2

- `package.json` declares `agentic-project-kit` as `github:HaidaDaniel/AgenticProjectKit#v0.6.2`
  (previously `#v0.6.0`).
- The tag `v0.6.2` is an annotated tag object `bedff6e5b8b83794e8614b0dca1c0ca674adc2ed` that
  peels to commit `b4df405205e6ea66ae88c1093ea9bd6ae28080a0`.
- `pnpm-lock.yaml` resolves the package from the codeload tarball at exactly that commit, so the
  install is pinned to the reviewed commit rather than floating `main`.
- Upgrade command used with the existing package manager:
  `pnpm add -D agentic-project-kit@git+https://github.com/HaidaDaniel/AgenticProjectKit.git#v0.6.2`.
  pnpm normalizes the specifier to the same `github:...#v0.6.2` form as before.
- `pnpm install --frozen-lockfile` succeeds and leaves `pnpm-lock.yaml` unchanged.
- The repository-local executable `node_modules/.bin/apk` reports `agentic-project-kit 0.6.2`.
- The 0.6.2 package ships `handlebars` as its only runtime dependency; the previous 0.6.0
  transitive `@types/node`, `typescript` and `undici-types` entries are removed. This is the
  documented 0.6.1 dependency-narrowing change, not an unrelated dependency edit.

## Upgrade record (2026-11-28)

- Starting point: `main` / `origin/main` at `b62b2d136788b3992bef92b057222357d475dfea`.
- The upgrade was performed on branch `chore/apk-0.6.2` in a separate Git worktree, so the
  existing `feature/dark-ui-covers-0079` checkout, its tasks 0079/0080 and its local journals
  were not modified. Runtime code is untouched.
- Backups were written outside the repository (refs, bundles, tasks, journals, manifests and
  generated instructions).
- `apk sync` stayed in sync before and after the upgrade; no generated instruction file needed
  rewriting, so project-specific guidance in `docs/` and the generated `AGENTS.md`, `CLAUDE.md`
  and `GEMINI.md` are preserved.
- `apk adopt --apply` added the two canonical operational ignore entries introduced by 0.6.2
  (`.agentic/task-reconciliations.jsonl`, `.agentic/task-recoveries.jsonl`) to `.gitignore`.

## Diagnostics before and after

Captured in the isolated worktree with the upgrade task claimed (79 task files). Wall-clock
timings are single observations on this host, not a benchmark.

| command | 0.6.0 exit | 0.6.0 ms | 0.6.2 exit | 0.6.2 ms |
| --- | --- | --- | --- | --- |
| `apk --version` | 0 | 417 | 0 | 406 |
| `apk doctor` | 0 | 795 | 0 | 647 |
| `apk sync` | 0 | 653 | 0 | 556 |
| `apk lint --json` | 0 | 720 | 0 | 716 |
| `apk audit` | 0 | 526 | 0 | 608 |
| `apk status` | 0 | 661 | 0 | 778 |
| `apk status --detail` | 0 | 816 | 0 | 776 |
| `apk workers --json` | 0 | 498 | 0 | 467 |
| `apk quality detect --json` | 0 | 506 | 0 | 479 |

Doctor keeps the same four advisory warnings before and after (`application-discovery`,
`quality 4/7`, `license`, `env`) and adds a passing `ignore-entries` check after adoption.
`apk lint`, `apk doctor`, `apk sync` and `apk status` exit 0 in both versions. 0.6.2 lint
reports zero findings; the 0.6.0 lint capture additionally emitted one info-level
`context-reference-missing` note for the generated `docs/project-map.md` that was not present
at capture time, which is a capture-order artifact rather than an upgrade regression. With two
worktrees present, 0.6.2 emits a bounded diagnostic that lifecycle metadata
was read from two linked worktrees while task identity stayed bound to its canonical worktree,
baseline and candidate. That warning is expected while the isolated upgrade worktree exists.

## Historical task re-validation

The completed tasks 0079 and 0080 were re-read read-only with the 0.6.2 binary against the
untouched feature worktree. Their subject hashes and verdicts are unchanged:

- 0080 gate: `pass` under both 0.6.0 and 0.6.2.
- 0079 gate: `blocked` under both. The blockers are later 0080 files that are outside the 0079
  scope and verification/review evidence bound to a different candidate revision. This is the
  documented historical artifact of completing 0079 before 0080; it is not a live failure. The
  tasks were not reopened and their evidence was not rewritten.
- Task files, `evidence.jsonl` and `task-baselines.jsonl` in the feature worktree are
  byte-identical to the pre-upgrade backup.

## Isolated lifecycle and multi-worktree fixture

A throwaway Git repository was initialized with the 0.6.2 binary and exercised:
`init` → `agent register` → `task create` → `claim` → `verify` → `review` (different identity)
→ `gate pass` → `done`. A linked `git worktree` was created for the same fixture. From the
linked checkout, `apk status` read lifecycle metadata read-only and warned that identity stayed
bound to the canonical worktree, and both `apk release` and `apk done` failed closed (the claim
could not be mutated from the sibling checkout). No fixture failure indicated an APK defect.

## Upstream observation

The `v0.6.2` tag and peeled commit requested for this upgrade exist and match. At the time of
this upgrade the upstream release index still marks `v0.6.1` as the last validated release and
the `v0.6.2` note still says post-tag validation is pending. Media Core pins the requested tag
commit; the upstream validation bookkeeping is an upstream concern and is not a blocker here.

## Verification

Go build, vet and tests ran from the upgrade worktree after the change and passed. Canonical,
candidate-bound evidence is recorded by `apk task verify` through the task gate. Web checks
were not rerun here because no web or runtime file changed; hosted CI on `main` runs the full
Go/web/release suite after integration. No deployment, tag, release or NAS change is part of
this upgrade.

## Upgrade to v0.6.3 (2026-12-01, task 0083)

- `package.json` now declares `agentic-project-kit` as `github:HaidaDaniel/AgenticProjectKit#v0.6.3`.
  The tag `v0.6.3` is annotated object `7a10aa937c8419a1a1ea8bf1bbe74b057533fcc2` and peels to commit
  `aee63e91a1decd57598e376bfd94ba4fb7f21b55`; `pnpm-lock.yaml` resolves that exact codeload commit.
- Install command: `pnpm add -D "agentic-project-kit@git+https://github.com/HaidaDaniel/AgenticProjectKit.git#v0.6.3"`.
  The repository-local `apk --version` reports `0.6.3`; `pnpm install --frozen-lockfile` is reproducible.
- `apk adopt --preview` proposed no changes (config gated v2, 85 parseable tasks, complete coverage); no ignore entries were added.
- `apk sync --write` updated only generated `AGENTS.md` to the v0.6.3 managed-workspace wording; the project-specific gates and rules were preserved. `apk sync` then reported in-sync.
- `apk doctor` passes; `apk lint --json` reports zero errors/findings after the sync.
- Upstream v0.6.3 is a workspace-correctness release; no runtime, web, Go-module, deploy or release file changed. The earlier v0.6.2 note about pending upstream validation is historical and not a blocker.

## Upgrade to v0.6.4 (2026-12-02, task 0090)

- `package.json` now declares `agentic-project-kit` as `github:HaidaDaniel/AgenticProjectKit#v0.6.4`.
  The tag `v0.6.4` is annotated object `2e8785fb2961b6c9565c80f1b038cada6337cc5f` and peels to commit
  `f52d3d63afef8f54eaafe8b488e6ad298a30861a`; `pnpm-lock.yaml` resolves that exact codeload commit. The
  tag is unsigned; upstream lists v0.6.3 as the validated sentinel at tag time, so the release note is
  the authority for behavior and v0.6.4 validation is local to this repository.
- Install command: `pnpm add -D "agentic-project-kit@git+https://github.com/HaidaDaniel/AgenticProjectKit.git#v0.6.4"`.
  The repository-local `apk --version` reports `0.6.4`; two `pnpm install --frozen-lockfile` runs left
  the lockfile unchanged.
- Upstream v0.6.4 is a verification-reliability and evidence-integrity release: verification commands
  use a spawned process with bounded output and a per-command timeout; `apk task verify --resume` reuses
  a matching current-owner PASS only when the contract, candidate subject, check id, exact command and
  artifact reference all agree; completion-gate evidence must come from the current owner. The public
  workflow model and completion gate are unchanged. New options (`--command-timeout-ms`,
  `--max-output-bytes`, `--output-log`) are opt-in and were not enabled here.
- `apk adopt --preview` proposed no changes (config gated v2, 90 parseable tasks, complete coverage).
  `apk sync` reported all three generated files in sync; no generated file was written.
- `apk doctor` passes; `apk lint --json` reports zero findings; `python3 scripts/check-planning.py` and
  `go build ./... && go vet ./... && go test ./...` pass. No runtime, web, Go-module, deploy, scripts
  or release file changed, and no historical task evidence was reset.

## Upgrade to v0.6.6 (2026-12-14, task 0097)

- `package.json` now declares `agentic-project-kit` as `github:HaidaDaniel/AgenticProjectKit#v0.6.6`.
  The tag `v0.6.6` is annotated object `36660a86664778b1e54621bb91d0f921e0a475d9` and peels to commit
  `51019449393cf337a1e673926853df79176ae186`; `pnpm-lock.yaml` resolves that exact codeload commit. The
  tag is unsigned; upstream keeps `v0.6.5` as the validated sentinel at tag time and the v0.6.6 note is
  a pre-tag candidate note with publication validation pending, so the release note is the authority
  for behavior and v0.6.6 validation is local to this repository (precedent: v0.6.2, v0.6.4).
- v0.6.5 was never installed here; the pin jumps v0.6.4 -> v0.6.6. v0.6.5 is the merged-lineage
  recovery release (bounded two-parent verification epochs, lifecycle recovery and integrity,
  coverage reliability). v0.6.6 adds task-history verification of done gates, an interrupted
  verification journal with a Linux guardian, workspace cleanup/recovery fencing and worker
  issuance checks. The public workflow model and completion gate semantics are unchanged.
- Install command: `pnpm add -D "agentic-project-kit@git+https://github.com/HaidaDaniel/AgenticProjectKit.git#v0.6.6"`.
  The repository-local `apk --version` reports `0.6.6`; two `pnpm install --frozen-lockfile` runs left
  the lockfile unchanged (`5986bc932b883337bfd4d26277e88610`).
- Compatibility: the v0.6.6 reader reads v0.6.4-written journals forward-compatibly. Historical done
  tasks without a completion-time policy snapshot are labelled `legacy/unknown` in `apk tasks --all`
  and their gates fail closed with an explicit diagnostic ("historical completion fails closed").
  Gate subjects and evidence records are unchanged: 542 evidence records, the last still the 0096
  completion pass, and the 0096 gate subject hashes are byte-identical before and after. This is the
  documented upstream reader behavior (the v0.6.6 compatibility matrix lists Media Core as a
  read-only fixture with the same 95/96 legacy labelling), not a reset or relabeling.
- Mixed-version writer boundary: no pre-v0.6.6 mutator runs against this checkout. The managed
  workspaces 0092-0095 carry no local APK install; the external `media-core-apk062` worktree is an
  observe-only separate checkout pinned to its own 0.6.2 install. `apk status` now warns that the
  four managed workspace branch tips are not reachable from main — their integrated equivalents
  landed on main under different SHAs — and refuses automatic cleanup. This is an observe-only
  diagnostic over pre-existing integration topology, not a new failure. No preservation receipt and
  no v0.6.6 epoch journal exist yet; a downgrade after a v0.6.6 receipt is read-safe but not
  write-safe, so this upgrade is one-way in practice.
- `apk adopt --preview` proposed no changes (config gated v2, 97 parseable tasks, complete coverage,
  no known task-contract incompatibilities; the `installation:pinned-declaration` diagnostic passes).
  `apk sync` reported all three generated files in sync; no generated file was written.
- `apk doctor` passes with the same four advisory warnings as before the upgrade
  (`application-discovery`, `quality 4/7`, `license`, `env`); `apk lint --json` reports zero
  errors/findings; `apk audit` exits 0 with the three pre-existing INFO readiness findings
  (`.env.example`, license, optional quality capabilities); `python3 scripts/check-planning.py` and
  `go build ./... && go vet ./... && go test ./...` pass. No runtime, web, Go-module, deploy,
  scripts or release file changed, and no historical task evidence was reset.
