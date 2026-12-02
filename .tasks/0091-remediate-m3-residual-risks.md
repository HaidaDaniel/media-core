# Task 0091 - Remediate M3 residual risks and reconcile contracts

State: done
Owner: opencode-media-core-20261202
Mode: mvp
Lane: implementation
Scope: docs,contracts
Risk: medium
Parallel: false
Depends on: 0090
Tags: m3,docs,contracts,risk

## Goal

Fix verified documentation drift after tasks 0084-0089 and reconcile the proposal plan with the implemented task graph. The proposal in docs/proposals/unified-media-library/apk-task-plan.md assigned MC-0087 to manual inbox import, MC-0088 to the Release-Watcher event consumer and MC-0089 to the cross-repository harness, but the implemented tasks are 0087 typed Narou acquisition engine with bounded result transport, 0088 Release-Watcher event reconciliation and 0089 the 0085 documentation correction plus manifest race fix. Reconcile the canonical docs (architecture, decisions, risk register, progress) with the proposal docs, record ADR decisions for the approved bounded non-resident scheduler and for browser-facing library mutations, mark the stale 0085 watch item about the 1 MiB downloader result upload as resolved by the M3 bounded transport, and update the risk register.

## Context files

- AGENTS.md
- docs/architecture.md
- docs/decisions.md
- docs/progress.md
- docs/engineering/content-library.md
- docs/engineering/risk-register.md
- docs/implementation-plan.md
- docs/proposals/unified-media-library/apk-task-plan.md
- docs/proposals/unified-media-library/api-contract.md
- .tasks/0087-implement-typed-narou-acquisition-engine-and-bounded-result-transport.md
- .tasks/0088-integrate-release-watcher-events-with-acquisition-reconciliation.md
- .tasks/0089-correct-0085-documentation-and-finalize-manifest-race.md

## Files allowed to edit

- docs/architecture.md
- docs/decisions.md
- docs/engineering/risk-register.md
- docs/proposals/**
- docs/implementation-plan.md
- docs/progress.md
- .tasks/0091-remediate-m3-residual-risks.md

## Files forbidden to edit

- cmd/**
- internal/**
- web/**
- deploy/**
- scripts/**
- go.mod
- go.sum
- .github/workflows/**
- release/**

## Steps

1. Build the proposal-to-actual mapping table (below) from the completed task files 0084-0089 and the proposal plan; verify every row against the task state and progress evidence before writing.
2. Update docs/proposals/unified-media-library/apk-task-plan.md with the mapping table and a status note that manual import, the harness, the scheduler and the UI remain open as tasks 0092-0096; keep the proposal labeled PROPOSED.
3. Record ADR-0024 in docs/decisions.md for the approved bounded non-resident acquire tick (systemd timer, no resident daemon, no background goroutine in serve) and ADR-0025 for browser-facing library mutations behind the existing session/CSRF/Origin boundary with the machine API staying bearer-only.
4. Update the docs/architecture.md "No scheduler" sentence to name the bounded non-resident tick as the only scheduling mechanism while keeping the no-resident-daemon rule.
5. Mark the 0085 watch item "the downloader result upload keeps the 1 MiB bound until M3 defines its transport" as resolved by the 0087 bounded manifest plus per-chapter upload in docs/progress.md, and add the M3 residual-risk reconciliation entry.
6. Update docs/engineering/risk-register.md with rows for stale-run and lease recovery under timer execution, event-sync cursor replay and the browser mutation surface growth; keep every existing row.
7. Proposal-to-actual mapping (verified against the task files):
8. | Proposal ID | Proposal intent | Actual media-core task | Status |
9. | --- | --- | --- | --- |
10. | MC-0083 | Library domain, schema, identity, library-root config | 0084 | done (merged with MC-0084) |
11. | MC-0084 | Staged atomic source-revision publication | 0084 | done |
12. | MC-0085 | Authenticated Library read API | 0085 | done |
13. | MC-0086 | Authenticated Library write API | 0085 | done (folded into 0085) |
14. | MC-0087 | Manual inbox import + quarantine | open: 0095 | not started |
15. | MC-0088 | Release-Watcher event consumer | 0088 | done (event reconciliation) |
16. | MC-0089 | Cross-repository acceptance harness | open: 0094 | not started |
17. | (unnumbered) | Typed Narou acquisition engine + bounded transport | 0087 | done |
18. | (unnumbered) | 0085 documentation correction + manifest race | 0089 | done |
19. | (unnumbered) | Bounded non-resident acquire tick + systemd units | open: 0092 | not started |
20. | (unnumbered) | Browser-session library read/mutation UI | open: 0096 | not started |

## Acceptance criteria

- The proposal plan carries the mapping table above and names 0092-0096 as the remaining open work (manual import, harness, scheduler, UI).
- docs/decisions.md contains ADR-0024 (bounded non-resident scheduler) and ADR-0025 (browser-facing library mutations, machine API bearer-only).
- docs/architecture.md keeps the no-resident-daemon rule and names the bounded tick as the only scheduling mechanism.
- The 0085 1 MiB downloader-result watch item is marked resolved by the M3 bounded transport in docs/progress.md.
- docs/engineering/risk-register.md carries the M3 residual rows with owner task references.
- No runtime, web, deploy, scripts or release file changed; only documentation and proposal files.

## Invariants

- Documentation-only task; no application behavior, schema, dependency or release artifact changes.
- Proposal docs stay PROPOSED and are reconciled, never deleted or rewritten as canonical.
- Canonical docs (architecture, decisions, risk register) remain the source of truth; the proposal mirrors them.
- No task lifecycle state, evidence or gate is touched.

## Review questions

- Does every mapping row match the completed task's actual scope, not the proposal intent?
- Do the new ADRs record the operator-approved decisions (bounded tick, browser mutations) without inventing new scope?
- Is the "No scheduler" architecture statement still true for serve and relaxed only for the explicit non-resident tick?
- Is the 0085 watch item marked resolved with the 0087 evidence, not silently dropped?
- Did any forbidden file change?

## Counterexample searches

- Grep docs/ for "1 MiB" and confirm the 0085 watch item is marked resolved while the still-valid 1 MiB body-limit statements remain.
- Grep docs/architecture.md for "scheduler" and confirm the no-resident-daemon rule survives.
- Diff docs/proposals/** and confirm only mapping and status text changed, not the proposed scope.
- Confirm no file under cmd/**, internal/**, web/**, deploy/**, scripts/**, release/** or go.mod/go.sum changed.

## Verification

- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`
- `{"id":"diff-check","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check"}`

## Documentation updates

- docs/proposals/unified-media-library/apk-task-plan.md: proposal-to-actual mapping table and open-work status.
- docs/decisions.md: ADR-0024 bounded non-resident acquire tick; ADR-0025 browser-facing library mutations.
- docs/architecture.md: no-resident-daemon rule with the bounded tick named.
- docs/engineering/risk-register.md: M3 residual risk rows.
- docs/progress.md: residual-risk reconciliation entry and the resolved 0085 watch item.

## Notes

- Milestone: M3. Documentation and contract reconciliation after 0084-0089; no runtime change.
- Candidate commit c892403dbf387f3548a4c3ef9a87e3b95da5e931. All three required documentation checks passed in verification run verify-1796239761984-zbd54d.
- Keep this reconciliation commit separate from the 0092-0096 implementation work.
