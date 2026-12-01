# Dependency graph and milestones

Status: PROPOSED.

## Milestones (map to the requested 8 phases)

| Milestone | Name | Repository | Depends on | Blocks |
| --- | --- | --- | --- | --- |
| M0 | MediaCore release with existing redesign | media-core | — | none (can ship in parallel) |
| M1 | Unified Library foundation | media-core | ADR approval, M0 (baseline) | M2, M3, M4, M5 |
| M2 | Narou incremental acquisition | narou-text-downloader (+ reuse of translator-agent protocol v1) | M1 API shapes (or protocol-only first) | M4, M6 |
| M3 | Release Watcher integration | release-watcher (+ media-core consumer) | M1 | M5, M6 |
| M4 | Translator Agent remote library + publication | translator-agent | M1, M2 | M6 |
| M5 | Manual import UX | media-core (± web) | M1, M3 | M6 |
| M6 | Cross-repository acceptance | all | M1–M5 | M7 |
| M7 | Deployment packaging + operator runbook | media-core, release-watcher, downloader | M0–M6 | — |
| (later) | Remote translation job queue + DEV-worker auto-assignment | translator-agent + media-core | M4, M6 | n/a (explicitly not in this milestone) |

## Dependency edges

```
ADR approval ──┬──> M1 (media-core foundation) ──┬──> M2 (downloader incremental)
               │                                ├──> M3 (release-watcher integration)
               │                                ├──> M4 (translator-agent remote library) <── M2
               │                                └──> M5 (manual import UX) <── M3
M0 (media-core release) ── (independent, can ship first)
M1 + M2 + M3 + M4 + M5 ──> M6 (cross-repo acceptance) ──> M7 (deployment packaging)
M4 + M6 ──> later: remote translation job queue / DEV worker assignment
```

## Parallelism guidance

- M0 can proceed immediately and independently (it is already implemented on `main`; it needs a release tag + fresh checksums, not new code).
- M1 is the critical path and should be a single, reviewable media-core task series.
- M2 (protocol v1 + incremental) can start against the already-defined translator-agent protocol before M1's HTTP API exists, because it is a process/file contract. Final wiring waits for M1.
- M3 (release-watcher) needs little or no producer change: catalog events already carry chapter inventory. The work is a consumer/binder in media-core plus fixtures.
- M4 can begin source-fetch adapter design against the frozen M1 read endpoints; publication waits for M1 write endpoints and M2's manifest.
- M5 depends on M1/M3 for the mapping between pending events and source bindings.
- Use separate Git worktrees per parallel mutable task (APK rule). One claimed task per checkout.

## Responsibility invariants per milestone

- M1 must not add Python/LLM/DEV dependencies to media-core.
- M2 must not require a persistent server; on-demand/allowlisted execution only.
- M3 must not merge editions or invent chapter numbers.
- M4 must not write into media-core's DB; only via Library API.
- M5 must not require SMB; SMB is an optional convenience.
- M6/M7 must not claim NAS verification; the runbook is executed manually later.
