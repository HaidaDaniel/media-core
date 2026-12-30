# Task 0203 - Record cover selection and metadata discovery effects

State: review
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,docs
Risk: high
Parallel: false
Depends on: 0198,0201
Tags: history,w6,migration

## Goal

Record a manual cover and the actual changes from book discovery, even when a provider only fills some missing values.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/artwork.go
- internal/artwork/cache.go
- internal/artwork/catalog.go
- internal/store/catalog.go
- web/src/artwork/BookCatalog.tsx

## Files allowed to edit

- internal/store/artwork.go
- internal/store/artwork_test.go
- internal/store/catalog.go
- internal/store/artwork_changes_test.go
- internal/artwork/catalog.go
- internal/artwork/service.go
- internal/artwork/cache.go
- internal/artwork/catalog_test.go
- internal/httpapi/artwork.go
- web/src/artwork/BookCatalog.tsx
- web/src/add/QuickAddPage.tsx
- internal/store/change_log.go
- internal/store/catalog_changes.go
- internal/store/migrations/0029_artwork_changes.sql
- internal/store/migrations_test.go
- internal/app/export.go
- docs/decisions.md
- docs/application-contract.md
- docs/engineering/artwork-providers.md
- .tasks/0203-track-cover-and-metadata-changes.md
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

1. Read the relevant handoff section and completed dependency evidence (0198, 0201). Reproduce the case below in an isolated fixture before editing implementation.
2. Trace selection, replacement, retirement, automatic discovery and bulk fill. Persist IDs and bounded provenance for previous and next cover, alias IDs and adaptation links actually added.
3. Associate multiple commits from one lookup using the operation group. Mark partial success explicitly. Distinguish cache cleanup from selection change. Never keep temporary preview credentials or bytes in the log.
4. Check the race between a manual choice and a delayed discovery response with a stub provider. Keep existing cache bounds.

## Acceptance criteria

- An ambiguous search adds nothing, a confirmed manual cover wins, and completed fields have a precise history. Unavailable prior bytes disable direct cover undo.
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

- Could delayed provider results be misreported as one atomic, reversible edit?

## Counterexample searches

- Replace a cover twice, clear unreferenced cache and retry an earlier response. Verify the current choice, cache accounting and safe summary.

## Verification

- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web run typecheck","evidenceRef":"docs/progress.md"}`
- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/artwork ./internal/httpapi ./internal/app ./tests/migrations ./internal/backup","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md

## Notes

- Integrated scope reconciled by codex-next before claim. Reuse 0198 and 0201 typed details, add immutable references to the actual links created by discovery with schema, export and recovery checks. Surface partial updates.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
