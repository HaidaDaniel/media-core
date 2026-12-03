# Task 0092 - Add bounded non-resident acquire tick command and opt-in systemd units

State: done
Owner: opencode-media-core-tick-20261202
Mode: mvp
Lane: implementation
Scope: acquisition,cli,config,deploy,tests,docs
Risk: high
Parallel: true
Depends on: 0091
Tags: m3,acquisition,scheduling,systemd

## Goal

Add `media-core acquire tick`, a bounded, non-resident command that performs one acquisition cycle and exits: (a) recover stale runs via engine.Recover, (b) synchronize Release Watcher events from an operator-configured file or command with fixed allowlisted argv, tracking a persistent opaque cursor under the state directory, (c) reconcile the remote inventory, and (d) run eligible queued jobs through engine.RunQueued with a bounded limit. Provide opt-in systemd service plus timer units (oneshot, Persistent=true, interval configurable via a drop-in, overlap prevention, resource limits, retry/recovery semantics). No resident daemon and no background goroutine in `serve`; the docs/architecture.md "no scheduler" statement is updated only in task 0091.

## Context files

- AGENTS.md
- docs/architecture.md
- docs/engineering/configuration.md
- docs/engineering/deployment.md
- docs/progress.md
- internal/cli/acquisition.go
- internal/acquisition/engine.go
- internal/config/config.go
- deploy/media-core.service
- .tasks/0091-remediate-m3-residual-risks.md

## Files allowed to edit

- internal/acquisition/**
- internal/cli/acquisition.go
- internal/cli/acquisition_test.go
- internal/config/**
- internal/config/config_test.go
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go
- deploy/media-core-acquire.service
- deploy/media-core-acquire.timer
- deploy/media-core-acquire.conf.example
- scripts/check-acquire-units.sh
- tests/acceptance/acquire_tick_test.go
- docs/engineering/configuration.md
- docs/engineering/deployment.md
- docs/progress.md
- .tasks/0092-add-bounded-acquire-tick-command.md

## Files forbidden to edit

- web/**
- internal/httpapi/**
- internal/library/**
- internal/store/**
- go.mod
- go.sum
- .github/workflows/**
- release/**
- docs/architecture.md
- docs/decisions.md
- docs/proposals/**

## Steps

1. Add config `MEDIA_CORE_ACQUIRE_TICK_INTERVAL` (duration; unset disables the tick), `MEDIA_CORE_ACQUIRE_SYNC_SOURCE` (absolute file path or allowlisted command) and `MEDIA_CORE_ACQUIRE_CURSOR` (opaque cursor file under the state dir, default `<state-dir>/acquire-cursor.json`), with strict validation mirroring the existing downloader config: absolute paths, no symlinks, the command form limited to an allowlisted executable with fixed argv; invalid values fail config resolution.
2. Implement `media-core acquire tick` in internal/cli/acquisition.go: resolve config, open the store, call engine.Recover, read events from the configured source (file: read records after the cursor; command: run the fixed argv once with bounded output and timeout), persist the opaque cursor after a successful sync, reconcile the inventory, then run engine.RunQueued with the bounded limit; exit 0 with a summary and exit 1 on failure.
3. Keep the command non-resident: no listener, no background goroutine, no loop; one cycle per invocation; cancellation via context on SIGINT/SIGTERM.
4. Add deploy/media-core-acquire.service (Type=oneshot, resource limits, absolute ExecStart path) and deploy/media-core-acquire.timer (Persistent=true, OnBootSec/OnCalendar interval, randomized delay) plus deploy/media-core-acquire.conf.example documenting the interval drop-in; overlap prevention relies on systemd oneshot semantics plus the existing per-source store lock and unique run index.
5. Document the opt-in units, cursor semantics, retry/recovery behavior (missed runs catch up once via Persistent=true; stale runs are recovered by the next tick) and the no-resident-daemon rule in docs/engineering/deployment.md and docs/engineering/configuration.md.
6. Add tests: fake event fixture file and command, cursor persistence across ticks, idempotent replay of the same events, stale-run recovery, bounded limit honored, cancellation, no-op when the tick is disabled, and subprocess allowlist rejection of non-allowlisted argv.

## Acceptance criteria

- `media-core acquire tick` performs exactly one bounded cycle (recover, sync, reconcile, run queued with limit) and exits; repeated identical events do not create duplicate jobs or runs.
- The cursor persists under the state dir and advances only after a successful sync; replay from the persisted cursor is idempotent.
- The sync source is operator configuration only: fixed allowlisted argv, no shell, no caller-supplied command, path or executable.
- The systemd units are oneshot, Persistent=true, interval-configurable via drop-in, with resource limits; no resident daemon is introduced and `serve` gains no background goroutine.
- With the tick config unset or disabled the command is a no-op with a clear message; existing acquire subcommands are unchanged.
- docs/engineering/configuration.md and docs/engineering/deployment.md describe the new config, units and recovery semantics.

## Invariants

- No resident daemon; scheduling is bounded, non-resident and operator opt-in.
- The downloader executable/script and the sync source remain operator configuration, never request input.
- Event idempotency stays by event_id; job idempotency by the canonical source/chapter request.
- The state database stays on local disk; the cursor is plain state-dir data.

## Review questions

- Can a tick invocation run twice concurrently and double-execute a job?
- Can the sync source configuration select an arbitrary command, shell or path?
- Does a failed sync advance the cursor or lose events?
- Is the bounded limit actually enforced on engine.RunQueued?
- Do the units prevent overlap and bound resources without a resident process?

## Counterexample searches

- Feed the same event file across two ticks; assert one job and a stable cursor.
- Kill a tick mid-run; assert the next tick recovers the stale run and retries within bounds.
- Configure a non-allowlisted command or a relative or symlinked file; assert config rejection.
- Run two ticks concurrently; assert one active run per source and no duplicate publication.
- Disable the tick; assert a no-op exit without touching the store.

## Verification

- `{"id":"tick-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/acquisition/... ./internal/config/... ./internal/cli/... -race"}`
- `{"id":"go-build","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./..."}`
- `{"id":"systemd-units","type":"automated","required":true,"environment":"local","profile":"report","command":"bash scripts/check-acquire-units.sh"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/engineering/configuration.md: MEDIA_CORE_ACQUIRE_TICK_INTERVAL, MEDIA_CORE_ACQUIRE_SYNC_SOURCE, MEDIA_CORE_ACQUIRE_CURSOR and validation rules.
- docs/engineering/deployment.md: opt-in systemd units, drop-in interval, overlap prevention, retry/recovery semantics.
- docs/progress.md: record evidence when the task changes lifecycle.

## Notes

- Milestone: M3. Bounded non-resident scheduling per the ADR recorded in task 0091.
- Candidate 00d385d71c1db10c8fff76b7f706499de0753bc4: all required checks passed; independent review passed. See .agentic/evidence.jsonl for candidate-bound evidence.
- `systemd-analyze verify` is optional where available; the structural check above is the required gate.
