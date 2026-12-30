# Task 0242 - Manage explicit access and locks from both clients

State: doing
Owner: codex-next
Mode: mvp
Lane: implementation
Type: feature
Scope: internal,web,tests,docs
Risk: high
Parallel: false
Depends on: 0229,0207
Tags: opt-in,w6

## Goal

Allow authorized owners to inspect effective access and deliberately change client profile, global write pause or a per-work lock with an audit trail.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- internal/httpapi/routes.go
- internal/mcp/server.go
- web/src/work/WorkPage.tsx
- web/src/ui/Dialog.tsx
- web/src/ui/Notifications.tsx

## Files allowed to edit

- internal/mcp/policy.go
- internal/mcp/size_test.go
- internal/mcp/batch_reads_test.go
- internal/app/write_policy.go
- internal/store/write_policy.go
- docs/engineering/mcp-tool-sizes.md
- web/src/history/history.css
- web/src/history/HistoryPage.test.tsx
- web/src/work/WorkPage.test.tsx
- tests/acceptance/client_policy_test.go
- internal/httpapi/client_policy.go
- internal/httpapi/client_policy_test.go
- internal/mcp/client_policy.go
- internal/mcp/client_policy_test.go
- internal/httpapi/routes.go
- internal/mcp/server.go
- web/src/history/ClientAccess.tsx
- web/src/history/ClientAccess.test.tsx
- web/src/history/HistoryPage.tsx
- web/src/history/historyApi.ts
- web/src/work/WorkPage.tsx
- tests/contracts/client_policy_test.go
- docs/engineering/web-mcp-matrix.md
- tests/contracts/fixtures/web_mcp_inventory.json
- tests/contracts/web_mcp_inventory_test.go
- docs/web-ui.md
- docs/hermes.md
- .tasks/0242-control-optional-profiles-and-locks-in-both-clients.md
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

1. Read the relevant handoff section and completed dependency evidence (0229, 0207). Reproduce the case below in an isolated fixture before editing implementation.
2. Offer equivalent typed status, preview and confirmed changes through both transports using 0229 enforcement. Keep issuance and sensitive key material in the local admin CLI. Show redacted identity, scope, reason and affected objects.
3. Make the normal full and unlocked default obvious. Explain a denied command without disclosing other credentials. Allow ordinary owner recovery in web or local CLI while agent writes are paused. No self-unlock by a restricted client.
4. Record decisions in the timeline, handle stale previews and expose effective status on a work. Include the policy operations in parity fixtures and document the explicit privileged recovery exception.

## Acceptance criteria

- An owner can see and change a lock. Identical default credentials on different models behave identically, and explicitly restricted clients cannot widen their own grant.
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

- Can a poorly chosen profile strand the owner, leak a token or merely hide a still-callable operation?

## Counterexample searches

- Switch a lock while another client has a pending preview. Try a revoked synthetic credential, unblock through the authorized owner path and check history.

## Verification

- `{"id":"go","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/mcp ./tests/contracts ./internal/store ./internal/app","evidenceRef":"docs/progress.md"}`
- `{"id":"web","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"pnpm --dir web exec tsc --noEmit && pnpm --dir web exec vitest run src/history","evidenceRef":"docs/progress.md"}`
- `{"id":"observed","type":"manual","required":true,"environment":"local","profile":"report","instruction":"Demonstrate the counterexample in this card with an isolated fixture. Report the concrete before/after result and reference the test and candidate SHA. Reuse trusted automated output when it demonstrates the case.","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task status and evidence in docs/progress.md
- Update only the allowed documentation for the behavior actually verified.

## Notes

- Include the policy dispatcher, wire limits and UI history styles. Test the actual named HTTP credential paths, blocked unlock, stale preview and owner recovery.
- Milestone: W6. Required checks are planned and none is claimed to pass today.
- Read the published contracts of completed predecessors. Never claim a separate task in this checkout to work around a missing prerequisite.
