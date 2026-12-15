# Task 0105 - Split CI Go checks and surface test failures

State: review
Owner: opencode-media-closure-20261215
Mode: mvp
Lane: implementation
Scope: ci,tests
Risk: low
Parallel: false
Depends on: 0104
Tags: ci,diagnostics

## Goal

GitHub CI on main fails deterministically in the combined `Go checks` step (~73s, runs 49553832271 and 49563021811) while the same commands pass locally under Go 1.26.0/1.26.12/1.27.1, cold caches included. The step granularity hides which command fails and the job log needs an authenticated token this environment does not have. Split the CI Go checks into separate build/vet/test/race steps (identical commands) and emit `::error::` annotations for `--- FAIL:`/`FAIL` lines from the test steps, so the failing command and package are visible from the unauthenticated check-runs annotations API; then fix the identified root cause under an amended scope for whichever files it touches and confirm green CI.

## Context files

- AGENTS.md
- .github/workflows/ci.yml
- docs/progress.md

## Files allowed to edit

- .tasks/0105-split-ci-go-checks-and-surface-failures.md
- docs/progress.md
- docs/implementation-plan.md
- .github/workflows/ci.yml

## Files forbidden to edit

- .tasks/*.md other than 0105's own task file
- internal/**
- tests/**
- web/**
- deploy/**
- scripts/**
- go.mod
- go.sum

## Steps

1. Split the `Go checks` step into `Go build`, `Go vet`, `Go test`, `Go race` steps with identical commands; test/race steps capture output, echo it, emit `::error::` annotations for failure lines, and exit with the test command's status.
2. Push and read the failing step plus check-runs annotations to identify the exact failing command/package/test.
3. Amend this task's scope (operator-approved epoch) to the identified root-cause file(s) only, fix the root cause, and re-verify.
4. Push and confirm the full CI job is green; keep the step split and annotations (permanent observability improvement).

## Acceptance criteria

- CI Go commands run as separate named steps with unchanged commands and exit semantics.
- A test failure surfaces its `--- FAIL:` lines as check annotations readable without log access.
- The identified root cause is fixed and a full CI run on pushed main concludes success.
- No other CI step behavior changes (shell syntax, structural, web, browser, release, backup steps untouched).

## Invariants

- `go build`, `go vet`, `go test`, `go test -race` commands and their order are unchanged; only step boundaries and failure annotation echoing are added.
- A passing suite emits no annotations and exits 0 exactly as before.

## Review questions

- Do the split steps preserve the original commands and fail-fast semantics?
- Does the annotation extraction run on failure without masking the exit code?
- Is the root-cause fix confined to the amended files?

## Counterexample searches

- Simulate a failing test locally through the step shell snippet: exit code must be the test's non-zero and FAIL lines annotated.
- Simulate passing output: exit 0, no annotations.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`
- `{"id":"go-build-vet-test","type":"automated","required":true,"environment":"local","profile":"report","command":"go build ./... && go vet ./... && go test ./internal/httpapi/ -count=1"}`
- `{"id":"ci-yaml","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 -c \"import yaml,sys; yaml.safe_load(open('.github/workflows/ci.yml')); print('yaml ok')\""}`

## Documentation updates

- docs/progress.md: record the CI failure diagnosis and root-cause fix.
- docs/implementation-plan.md: inventory row and requirement ownership for 0105.

## Notes

- Milestone: M6. Opened 2026-12-15 after two consecutive GitHub CI failures on main (49553832271 at 6228137, 49563021811 at e32b108), both in the combined Go checks step at ~73s, while local cold-cache runs under Go 1.26.0/1.26.12/1.27.1 pass build, vet and tests. The seed-ordering flake fixed by 0104 was real but is not the remaining failure. Regression tests are to be created by this task; none is claimed to pass today.
