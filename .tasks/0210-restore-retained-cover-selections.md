# Task 0210 - Restore retained covers with explicit availability checks

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,docs
Risk: high
Parallel: false
Depends on: 0203,0208
Tags: history,w6

## Goal

Restore a previous manual cover when its bytes are still verifiable or explain how to select another one.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/artwork.go
- internal/artwork/cache.go
- internal/artwork/service.go
- internal/backup/archive.go

## Files allowed to edit

- internal/store/undo_artwork.go
- internal/store/undo_artwork_test.go
- internal/store/artwork.go
- internal/store/undo.go
- internal/app/undo.go
- internal/artwork/cache.go
- internal/artwork/undo_test.go
- internal/backup/artwork_test.go
- docs/engineering/artwork-providers.md
- internal/artwork/service.go
- internal/artwork/catalog.go
- internal/app/undo_test.go
- internal/httpapi/artwork.go
- internal/httpapi/artwork_test.go
- .tasks/0210-restore-retained-cover-selections.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- narou-transfer/**
- go.mod
- go.sum
- package.json
- pnpm-lock.yaml
- web/package.json
- web/pnpm-lock.yaml
- deploy/**

## Steps

1. Read the relevant handoff section and completed dependency evidence (0203, 0208). Reproduce the case below in an isolated fixture before editing implementation.
2. Use immutable selection identity, owner and hash. Validate the prior cached image and space limits before changing a current selection. Distinguish the first selection from a replacement.
3. Perform expected-selection and work checks at commit. Keep cache eviction and protected-current-image accounting correct. Append a linked undo event.
4. Surface prior-image-unavailable after eviction or a restore that contains active covers only. Supply the regular picker path without silently downloading a replacement.

## Acceptance criteria

- A → B → undo restores the same verified A when retained. Cleared bytes, a new manual C or a mismatch leave the active cover intact.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Does history reference a reconstructible image or only a retired record?

## Counterexample searches

- Remove the old cache entry between preview and confirmation. Check the resulting current image and bounded cache size.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/artwork ./internal/app ./internal/backup ./internal/httpapi","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Reconciled by codex-next before claim. Select, ClearCache and DiscoverBook own the read-protected-refs to cache eviction window. Coordinate those three writers with the restoration transaction across service processes. Exercise the shared app entry point.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
