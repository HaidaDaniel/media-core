# Task 0228 - Add explicitly assigned client identities and optional profiles

State: review
Owner: codex-next
Mode: mvp
Lane: migration
Type: migration
Scope: internal,tests,docs
Risk: high
Parallel: false
Depends on: 0197,0198,0232
Tags: opt-in,w6

## Goal

Support voluntary per-connection attribution and revocation. Every existing full connection keeps all web product actions, independent of model.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/store/api_keys.go
- internal/cli/apikey.go
- internal/runtime/runtime.go
- internal/mcp/http.go
- internal/mcp/server.go
- internal/app/export.go

## Files allowed to edit

- internal/domain/change_context.go
- internal/app/timeline.go
- internal/mcp/client_profile_test.go
- internal/mcp/change_context_test.go
- internal/store/change_log.go
- internal/store/migrations/0035_client_profiles.sql
- tests/acceptance/client_profile_test.go
- internal/store/migrations/*_client_profiles.sql
- internal/store/migrations_test.go
- tests/migrations/migrations_test.go
- internal/store/client_profile.go
- internal/store/client_profile_test.go
- internal/app/client_profile.go
- internal/app/client_profile_test.go
- internal/cli/client_profile.go
- internal/cli/client_profile_test.go
- internal/cli/cli.go
- internal/runtime/runtime.go
- internal/mcp/http.go
- internal/mcp/server.go
- internal/app/export.go
- internal/app/export_test.go
- docs/decisions.md
- docs/hermes.md
- .tasks/0228-manage-optional-client-identities-and-profiles.md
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

1. Read the relevant handoff section and completed dependency evidence (0197, 0198, 0232). Reproduce the case below in an isolated fixture before editing implementation.
2. Keep existing owner TLS and local stdio behavior. Reuse established key storage and revocation patterns with a distinct credential purpose. Never reuse a Library API, Watcher or browser credential as a new MCP client credential.
3. Provide explicit local issue, list, rotate and revoke operations. Reveal newly issued secrets once to the operator and omit them from model outputs, logs, exports, process arguments and history. Default to full capability for a valid full connection.
4. Define explicit full, reader, assistant, editor and admin assignments. Full and admin include all product actions. Do not enable a restricted profile until server-side enforcement in 0229. Document compatibility, expiry, restore and revocation behavior.
5. Allocate exactly one unused next migration number at implementation time. Preserve previous SQL and pin tests. Prove repeated upgrade, rollback on injected failure, reopen and export on a populated fixture.

## Acceptance criteria

- Unconfigured instances behave as before. An unknown or revoked credential fails closed. Explicit client identity remains traceable even after display name changes.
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

- Could an unrecognized credential inherit full access or an optional profile silently restrict a model?

## Counterexample searches

- Compare two valid connections varying model, vendor, clientInfo and claimed actor. Check revoked and wrong-purpose credentials, restart and restored-state handling with synthetic tokens.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/store ./internal/app ./internal/cli ./internal/runtime ./internal/mcp ./tests/migrations","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Issue revocable client credentials only in the local CLI. Include the trusted actor context and timeline filters. Pin migration 0035, verify HTTP authentication and exercise a synthetic restore.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
