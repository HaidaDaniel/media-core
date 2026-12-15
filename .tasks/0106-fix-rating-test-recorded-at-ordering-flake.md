# Task 0106 - Fix rating test recorded_at ordering flake

State: doing
Owner: opencode-media-closure-20261215
Mode: mvp
Lane: implementation
Scope: tests,ci
Risk: low
Parallel: false
Depends on: 0105
Tags: ci,flake,test-fix

## Goal

Fix the GitHub CI failure of `TestRatingSetChangeClear` (`internal/app`, identified by the task 0105 annotation diagnostic on run 49569535308: Go build/vet pass, Go test fails in this test). Root cause: the test's raw SQL reads the original/latest observation with `ORDER BY recorded_at [, id]`, but `recorded_at` has millisecond resolution (`instantUTC`); on the fast GitHub runner the two rating writes land in the same millisecond, so the tie is broken by random UUID and the query can return the newer row as the "original". Locally the writes are slower than 1ms apart, which hid the flake. Order the test queries by `observed_at` (distinct by construction in these scenarios, and the same primary key the product selection uses), give the correction test distinct explicit ObservedAt values, apply the same ordering fix to the two analogous store-test queries, and extend the CI annotation grep to include `_test.go:<line>:` detail lines so any future failure is diagnosable without log access.

## Context files

- AGENTS.md
- docs/progress.md
- internal/app/ratings_test.go
- internal/store/ratings_test.go
- .github/workflows/ci.yml

## Files allowed to edit

- .tasks/0106-fix-rating-test-recorded-at-ordering-flake.md
- docs/progress.md
- docs/implementation-plan.md
- internal/app/ratings_test.go
- internal/store/ratings_test.go
- .github/workflows/ci.yml

## Files forbidden to edit

- .tasks/*.md other than 0106's own task file
- internal/app/contracts.go
- internal/app/ratings.go
- internal/store/ratings.go
- internal/store/works.go
- internal/httpapi/**
- internal/library/**
- internal/acquisition/**
- web/**
- deploy/**
- scripts/**
- go.mod
- go.sum

## Steps

1. app ratings_test: change the original-row query to `ORDER BY observed_at, recorded_at, id` and the clear-row query to `ORDER BY observed_at DESC, recorded_at DESC, id DESC`; in the correction test give both SetRating calls distinct explicit ObservedAt (testNow, testNow+1s) and order its first-row query by observed_at first.
2. store ratings_test: change the two `ORDER BY recorded_at DESC, id DESC` queries (clear check, current-id check) to `ORDER BY observed_at DESC, recorded_at DESC, id DESC` (observed instants are distinct in those scenarios).
3. ci.yml: extend both test-step annotation greps with `_test\.go:[0-9]+:` detail lines.
4. Verify focused repetition plus race on both packages, push, and confirm full CI green.

## Acceptance criteria

- `TestRatingSetChangeClear` and the correction/store rating tests pass repeatedly (`-count=20`) locally.
- No production code changes; product ordering semantics untouched (test queries only, plus CI annotation grep).
- Full GitHub CI on pushed main concludes success (including the Go race step).

## Invariants

- Test intent unchanged: same values, same assertions, deterministic row selection.
- CI commands unchanged; annotation grep only adds failure detail lines.

## Review questions

- Do the changed queries now select rows by a key that is distinct by construction in each scenario?
- Is the correction test's first-row selection deterministic even when both writes share a millisecond?
- Could the annotation grep extension mask or alter exit codes?

## Counterexample searches

- `-count=20` on the app and store rating tests; any ordering failure is a counterexample.
- Simulate the CI snippet with output containing `_test.go:73:` detail lines; annotations must include them and exit code preserved.

## Verification

- `{"id":"rating-tests-repeat","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./internal/app/ ./internal/store/ -run TestRating -count=5"}`
- `{"id":"full-go-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./... -count=1"}`
- `{"id":"ci-yaml","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 -c \"import yaml; yaml.safe_load(open('.github/workflows/ci.yml')); print('yaml ok')\""}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/progress.md: record root cause, fix and CI result.
- docs/implementation-plan.md: inventory row and requirement ownership for 0106.

## Notes

- Milestone: M4. Located by task 0105's annotation diagnostic (CI run 49569535308: Go build/vet pass, Go test fails, annotations name `internal/app` / `TestRatingSetChangeClear`); the test passes locally on Go 1.26.0/1.26.12/1.27.1 including cold caches, which points at runner-speed timing (millisecond `recorded_at` ties broken by UUID), not at product logic — product current-rating selection orders by `observed_at` first. Regression tests are to be created by this task; none is claimed to pass today.
- Implementation: app queries now order by `observed_at, recorded_at, id` (original) and `observed_at DESC, recorded_at DESC, id DESC` (clear); the correction test passes explicit distinct ObservedAt values (testNow, +1s) so its first-row query is deterministic even within one millisecond; store clear/current queries order by observed_at first (observed instants are distinct there); CI annotation greps also match `_test.go:<line>:` detail lines. Focused `-count=5` passes in both packages locally.
