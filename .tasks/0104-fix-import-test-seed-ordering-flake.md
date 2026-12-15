# Task 0104 - Fix order-dependent seed flake in import duplicate test

State: doing
Owner: opencode-media-closure-20261215
Mode: mvp
Lane: implementation
Scope: library,tests
Risk: low
Parallel: false
Depends on: 0103
Tags: m5,flake,test-fix,ci

## Goal

Fix the order-dependent seed flake in `TestImportSingleFileDuplicateDetectionAndOverride` (`internal/library/import_external_test.go`, task 0099) that makes `go test ./...` and GitHub CI fail intermittently with `FOREIGN KEY constraint failed`: the two seed INSERTs are iterated from a Go map, so `work_titles` can be inserted before its parent `works` row. Reproduced locally with `-count=20` and under the Go 1.26 `-race` suite; the fix is a deterministic ordered seed sequence in test code only. The same failure is the identified cause of the first GitHub CI run on the 0103 closure range (run 49553832271, Go checks step).

## Context files

- AGENTS.md
- docs/progress.md
- internal/library/import_external_test.go

## Files allowed to edit

- .tasks/0104-fix-import-test-seed-ordering-flake.md
- docs/progress.md
- docs/implementation-plan.md
- internal/library/import_external_test.go

## Files forbidden to edit

- .tasks/*.md other than 0104's own task file
- internal/library/*.go other than import_external_test.go
- internal/httpapi/**
- internal/app/**
- internal/store/**
- web/**
- deploy/**
- scripts/**
- go.mod
- go.sum

## Steps

1. Reproduce: `go test ./internal/library/ -run TestImportSingleFileDuplicateDetectionAndOverride -count=20` fails intermittently with the FK seed error at import_external_test.go:186.
2. Replace the map-iterated seed with an ordered slice of statements executed works-then-work_titles; keep the seeded values byte-identical.
3. Search the same package for other order-dependent map-iteration seeds (writes whose order matters); assertion-only range-over-map loops are fine and stay.
4. Re-run the focused test with high count plus the full `internal/library` package under `-race`; then push and confirm GitHub CI.

## Acceptance criteria

- The focused test passes `-count=50` and the `internal/library` package passes under `-race`.
- No production code changes; only the test seed ordering changes.
- Full `go test ./...` passes and GitHub CI on the pushed main is green.

## Invariants

- Test intent unchanged: same seeded work/title, same duplicate-preview and override assertions.
- No other test's semantics change.

## Review questions

- Is the seed now executed in a fixed parent-before-child order on every run?
- Are there other order-dependent INSERT seeds from map iteration in the package?
- Is the diff test-only?

## Counterexample searches

- Run the focused test `-count=50`; any FK seed failure is a counterexample.
- Grep `range map[` in `internal/library/*_test.go` and classify each/write vs assertion.

## Verification

- `{"id":"library-race","type":"automated","required":true,"environment":"local","profile":"report","command":"go test -race ./internal/library/ -count=1"}`
- `{"id":"full-go-tests","type":"automated","required":true,"environment":"local","profile":"report","command":"go test ./... -count=1"}`
- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"python3 scripts/check-planning.py"}`

## Documentation updates

- docs/progress.md: record the flake root cause, fix and CI result.
- docs/implementation-plan.md: inventory row and requirement ownership for 0104.

## Notes

- Milestone: M5. Follow-up opened by task 0103's CI observation (2026-12-15): the 0103 closure was verified and gated, but the first GitHub CI run on its pushed range failed in Go checks; local reproduction under Go 1.26 `-race` and `-count=20` pinpointed this seed-ordering flake in the 0099 test. Regression tests are to be created by this task; none is claimed to pass today.
- Root cause confirmed: seed INSERTs iterated a `map[string][]any` (import_external_test.go:180), so insertion order was random per iteration; when `work_titles` ran first the FK failed at line 186. Reproduction: `-count=20` failed with `FOREIGN KEY constraint failed (787)` before the fix; `-count=50` and Go 1.26 `-race -count=5` pass after. Remaining `range map[` loops in the package are assertion-only (extension/href/want tables), order-independent.
