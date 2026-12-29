# Task 0245 - Prepare sequential OpenCode handoff after inventory review

State: doing
Owner: codex-queue245
Mode: mvp
Lane: planning
Type: docs
Scope: tasks,docs
Risk: low
Parallel: false
Depends on: 0195
Tags: planning,parity

## Goal

Make a local task-by-task OpenCode handoff practical after the 0195 review. New MCP capabilities must update the strict live inventory under the same task. The user wants a consolidated review without repeated manual switching.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/engineering/agent-work-plan.md
- docs/engineering/web-mcp-matrix.md
- docs/implementation-plan.md
- tests/contracts/web_mcp_inventory_test.go
- tests/contracts/fixtures/web_mcp_inventory.json
- scripts/check-planning.py
- .tasks/0196-read-library-inventory-and-download-state.md
- .tasks/0218-read-watcher-subscriptions-and-history-via-mcp.md
- .tasks/0219-summarize-book-availability-without-guessing.md
- .tasks/0220-read-verified-original-chapters-via-mcp.md
- .tasks/0222-search-and-preview-artwork-via-mcp.md
- .tasks/0214-prove-paired-backup-exclusion-and-restore.md
- .tasks/0233-isolate-the-plain-reader-renderer.md
- .tasks/0206-expose-a-filtered-change-timeline.md
- .tasks/0212-share-undo-between-web-and-mcp.md
- .tasks/0221-manage-watcher-subscriptions-via-mcp.md
- .tasks/0223-select-and-discover-artwork-via-mcp.md
- .tasks/0224-bind-and-import-staged-books-via-mcp.md
- .tasks/0225-manage-download-plans-and-policy-via-mcp.md
- .tasks/0226-create-and-import-translation-drafts-via-mcp.md
- .tasks/0227-reduce-mcp-schema-and-response-overhead.md
- .tasks/0232-verify-full-web-and-mcp-parity.md
- .tasks/0237-expose-reading-positions-and-bookmarks-via-mcp.md
- .tasks/0239-download-book-exports-before-retranslation.md

## Files allowed to edit

- .tasks/0245-prepare-sequential-opencode-handoff-after-inventory-review.md
- docs/implementation-plan.md
- docs/engineering/agent-work-plan.md
- docs/progress.md
- .tasks/0196-read-library-inventory-and-download-state.md
- .tasks/0218-read-watcher-subscriptions-and-history-via-mcp.md
- .tasks/0219-summarize-book-availability-without-guessing.md
- .tasks/0220-read-verified-original-chapters-via-mcp.md
- .tasks/0222-search-and-preview-artwork-via-mcp.md
- .tasks/0206-expose-a-filtered-change-timeline.md
- .tasks/0212-share-undo-between-web-and-mcp.md
- .tasks/0221-manage-watcher-subscriptions-via-mcp.md
- .tasks/0223-select-and-discover-artwork-via-mcp.md
- .tasks/0224-bind-and-import-staged-books-via-mcp.md
- .tasks/0225-manage-download-plans-and-policy-via-mcp.md
- .tasks/0226-create-and-import-translation-drafts-via-mcp.md
- .tasks/0227-reduce-mcp-schema-and-response-overhead.md
- .tasks/0232-verify-full-web-and-mcp-parity.md
- .tasks/0237-expose-reading-positions-and-bookmarks-via-mcp.md
- .tasks/0239-download-book-exports-before-retranslation.md

## Files forbidden to edit

- internal/**
- web/**
- tests/**
- .agentic/**
- .github/**
- deploy/**
- narou-transfer/**

## Steps

1. Compare the strict tool and route inventory to existing authorizations and commands.
2. Add precise mapping responsibilities and contract verification to affected unclaimed cards. Retain original file permissions and checks.
3. Provide a dependency-ordered queue with one active card, traceable evidence and a final cross-task review. Keep the two independent tasks as a separate continuation.

## Acceptance criteria

- No invented mappings or permission to disable a check
- Verify executable order and distinguish dependency readiness from permission to launch
- Preserve all required reviews before dependent work and keep the NAS untouched

## Invariants

- Prepare local documents only. Do not claim another task, start a worker, publish or deploy in this planning task.

## Review questions

- Can a worker add a tool without breaking 0195 or weakening scope checks?

## Counterexample searches

- Missing mapping permissions, a dependency still in progress, a failing verification and partial review.

## Verification

- `{"id":"plan","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py && pnpm exec apk lint","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Update handoff, requirement coverage, status and the relevant unclaimed worker cards.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
