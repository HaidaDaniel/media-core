# Task 0200 - Track tag, rating and note revisions

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: false
Depends on: 0198
Tags: history,w6,INTERACTIVE

## Goal

Make everyday personal edits visible and reversible without copying whole note bodies into change summaries.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/tags.go
- internal/store/ratings.go
- internal/store/notes.go
- internal/mcp/annotations_test.go

## Files allowed to edit

- internal/store/tags.go
- internal/store/tags_test.go
- internal/store/ratings.go
- internal/store/ratings_test.go
- internal/store/notes.go
- internal/store/notes_test.go
- internal/store/annotation_changes_test.go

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

1. Read the relevant handoff section and completed dependency evidence (0198). Reproduce the case below in an isolated fixture before editing implementation.
2. For attach, detach, rating, clear, note add, edit and retract use the event writer before committing. Retain work or edition scope and stable observation or revision IDs.
3. Store bounded differences and link old text through immutable note revisions. Ensure a normalized duplicate tag is a no-op and note retraction remains auditable.
4. Reopen the database and verify tags on a work and edition with the same spelling remain distinct.

## Acceptance criteria

- An add and detach are two visible events, a repeat delivery is one, and rating cleared differs from an unknown earlier rating. Historical note revisions remain retrievable only through authorized detail reads.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- Equal web and MCP product access by default. Preserve existing validation and explicit confirmations. Never branch on model, vendor or perceived capability.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- The supervised worker edits only the literal worker paths. The integration owner records lifecycle and verification.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Can listing the feed expose unbounded personal text or report a no-op as an edit?

## Counterexample searches

- Change only letter case on a tag, edit identical note text across works, then retract one. Verify unrelated events are unchanged.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/mcp","evidenceRef":"docs/progress.md"}`

## Documentation updates

- APK manages .tasks/0200-track-tags-ratings-and-notes.md
- Integration owner updates docs/progress.md

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
