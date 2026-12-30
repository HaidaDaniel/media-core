# Task 0251 - Ignore host overrides when checking deployment units

State: doing
Owner: codex-next
Mode: mvp
Lane: acceptance
Type: bugfix
Scope: tests,docs
Risk: medium
Parallel: false
Depends on: 0076,0244
Tags: packaging,acceptance

## Goal

Make the existing packaging verification deterministic. During 0244 a local replacement ExecStart masked the intentionally empty command in a temporary copy of media-core.service.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/implementation-plan.md
- docs/engineering/parity-release-checklist.md
- tests/packaging/deployment_test.go
- deploy/media-core.service
- deploy/media-core.service.d/trusted-lan.conf

## Files allowed to edit

- .tasks/0251-isolate-systemd-verification-from-local-overrides.md
- docs/implementation-plan.md
- docs/progress.md
- docs/engineering/parity-release-checklist.md
- tests/packaging/deployment_test.go

## Files forbidden to edit

- .agentic/**
- .github/**
- deploy/**
- scripts/**
- internal/**
- cmd/**
- web/**
- narou-transfer/**

## Steps

1. Inject a temporary same-name override into the inherited systemd search path and demonstrate that it can hide the invalid command before the fix.
2. Set the search path for the analyzer child only. Verify the requested temporary units and their supplied drop-ins. Preserve service, timer, corruption and backup assertions.
3. Verify the package under the race detector. Document how the follow-up closes the local reproducibility issue.

## Acceptance criteria

- The temporary foreign override cannot repair an invalid fixture, but the same explicit fixture override can replace the command.
- Existing valid service and timer examples pass. All four deliberate corruptions fail.

## Invariants

- Never install units, use a service manager, read credentials, or change production configuration.

## Review questions

- Does verification still read the requested drop-ins and require the real analyzer?

## Counterexample searches

- Keep the real host unchanged. Compare a valid replacement outside the fixture with the same replacement inside it.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"python3 scripts/check-planning.py","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"integration","command":"go test -race -count=1 -v ./tests/packaging","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update docs/progress.md and the local release checklist. Register the task in docs/implementation-plan.md.

## Notes

- Milestone: W9. Tests are planned and none is claimed to pass today. No rollout or publication. Test harness only.
