# Task 0230 - Stage edits for optional proposal review

State: doing
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0229,0211
Tags: opt-in,w6

## Goal

Offer an explicit propose action for supported local edits. Never replace a normal full-client write with an approval flow.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/app/mutation.go
- internal/app/progress.go
- internal/app/ratings.go
- internal/store/identity.go
- internal/store/api_keys.go

## Files allowed to edit

- internal/store/migrations/*_change_proposals.sql
- internal/store/migrations_test.go
- tests/migrations/migrations_test.go
- internal/store/change_proposal.go
- internal/store/change_proposal_test.go
- internal/app/change_proposal.go
- internal/app/change_proposal_test.go
- internal/app/undo_group.go
- internal/store/undo_group.go
- internal/app/export.go
- internal/app/export_test.go
- docs/decisions.md
- docs/application-contract.md
- .tasks/0230-stage-optional-change-proposals.md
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

1. Read the relevant handoff section and completed dependency evidence (0229, 0211). Reproduce the case below in an isolated fixture before editing implementation.
2. Reuse typed batch validation, stable targets, actor and expected revisions. Persist bounded proposed fields with an expiry, status and proposer. No library mutation before approval.
3. Support pending, rejected, expired, stale and applied states. Revalidate the exact diff, version and current lock policy on decision. Commit the decision and supported edits together under an independent authorized reviewer when required by profile.
4. Link approved edits to the ordinary timeline and shared group undo. Handle repeat approval and rejection without duplication. Preserve the normal direct-write path for all full users.
5. Allocate exactly one unused next migration number at implementation time. Preserve previous SQL and pin tests. Prove repeated upgrade, rollback on injected failure, reopen and export on a populated fixture.

## Acceptance criteria

- A proposal for chapter 145 and rating 8 is readable as a diff while the edition remains unchanged. Approval commits both once, rejection changes neither.
- Cover both the normal path and the edge case in the focused checks. Preserve all unrelated behavior.

## Correctness assumptions

- Follow the actual interfaces at the integrated SHA. Some allowed files are new. If a prerequisite chose a different path, reconcile the task scope with the owner before editing outside it.

## Invariants

- An explicit grant or lock is the only reason for a difference in capabilities. Keep full access as the normal default. Never infer intent or skill from model identity.
- Local synthetic state only. Do not access the live library, send messages, run real external jobs, push or deploy.

## Required evidence

- Integration owner task. Keep review and deployment separate. Record verification against the committed candidate.
- Supply the exact test names, command outcomes, sanitized observed values and remaining limitations. No real credentials, book text or user records.

## Review questions

- Is the actor who proposed a change distinguished from the actor who approved it?

## Counterexample searches

- Race two approvers, edit the chapter manually while pending, expire a proposal and try approving from the proposing restricted profile.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/app ./internal/store ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
