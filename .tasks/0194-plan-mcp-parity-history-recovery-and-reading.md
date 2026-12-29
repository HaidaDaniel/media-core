# Task 0194 - Plan MCP parity, history, recovery and reading

State: doing
Owner: codex-plan194
Mode: mvp
Lane: planning
Type: docs
Scope: docs,tasks
Risk: low
Parallel: false
Depends on: 0193
Tags: planning,docs

## Goal

Deliver a reviewed execution order and bounded worker contracts covering the approved follow-up to 0193. Preserve the operator's clarification about equal access. Planning only.

## Context files

- AGENTS.md
- docs/project.md
- docs/scope.md
- docs/architecture.md
- docs/task-system.md
- docs/context-system.md
- docs/decisions.md
- docs/hermes.md
- docs/web-ui.md
- docs/implementation-plan.md
- docs/product/requirements.md
- scripts/check-planning.py
- internal/httpapi/routes.go
- internal/httpapi/browser_library.go
- internal/httpapi/watch.go
- internal/mcp/server.go
- internal/app/backup.go
- web/src/reader/Reader.tsx

## Files allowed to edit

- .tasks/0194-plan-mcp-parity-history-recovery-and-reading.md
- docs/implementation-plan.md
- docs/engineering/agent-work-plan.md
- docs/progress.md
- .tasks/0195-map-web-actions-to-mcp.md
- .tasks/0196-read-library-inventory-and-download-state.md
- .tasks/0197-attribute-and-group-library-changes.md
- .tasks/0198-record-transactional-change-events.md
- .tasks/0199-track-progress-consumption-and-intention.md
- .tasks/0200-track-tags-ratings-and-notes.md
- .tasks/0201-track-catalog-and-archive-changes.md
- .tasks/0202-track-relations-references-and-release-bindings.md
- .tasks/0203-track-cover-and-metadata-changes.md
- .tasks/0204-track-content-and-acquisition-state.md
- .tasks/0205-track-watcher-actions-and-reconciliation.md
- .tasks/0206-expose-a-filtered-change-timeline.md
- .tasks/0207-show-library-and-work-change-history.md
- .tasks/0208-undo-reading-and-intention-changes.md
- .tasks/0209-undo-supported-catalog-corrections.md
- .tasks/0210-restore-retained-cover-selections.md
- .tasks/0211-preview-and-reverse-a-change-group.md
- .tasks/0212-share-undo-between-web-and-mcp.md
- .tasks/0213-review-and-undo-edits-in-history.md
- .tasks/0214-prove-paired-backup-exclusion-and-restore.md
- .tasks/0215-verify-and-retain-scheduled-paired-archives.md
- .tasks/0216-coordinate-an-opt-in-paired-backup-window.md
- .tasks/0217-rehearse-content-recovery-and-failures.md
- .tasks/0218-read-watcher-subscriptions-and-history-via-mcp.md
- .tasks/0219-summarize-book-availability-without-guessing.md
- .tasks/0220-read-verified-original-chapters-via-mcp.md
- .tasks/0221-manage-watcher-subscriptions-via-mcp.md
- .tasks/0222-search-and-preview-artwork-via-mcp.md
- .tasks/0223-select-and-discover-artwork-via-mcp.md
- .tasks/0224-bind-and-import-staged-books-via-mcp.md
- .tasks/0225-manage-download-plans-and-policy-via-mcp.md
- .tasks/0226-create-and-import-translation-drafts-via-mcp.md
- .tasks/0227-reduce-mcp-schema-and-response-overhead.md
- .tasks/0228-manage-optional-client-identities-and-profiles.md
- .tasks/0229-enforce-explicit-profiles-and-write-locks.md
- .tasks/0230-stage-optional-change-proposals.md
- .tasks/0231-review-proposals-through-web-and-mcp.md
- .tasks/0232-verify-full-web-and-mcp-parity.md
- .tasks/0233-isolate-the-plain-reader-renderer.md
- .tasks/0234-qualify-a-pinned-foliate-renderer.md
- .tasks/0235-integrate-switchable-paged-reading.md
- .tasks/0236-resume-original-chapters-across-devices.md
- .tasks/0237-expose-reading-positions-and-bookmarks-via-mcp.md
- .tasks/0238-read-published-translations-via-mcp.md
- .tasks/0239-download-book-exports-before-retranslation.md
- .tasks/0240-share-verified-exports-via-mcp.md
- .tasks/0241-qualify-renderers-and-cross-device-reading.md
- .tasks/0242-control-optional-profiles-and-locks-in-both-clients.md
- .tasks/0243-undo-personal-tags-ratings-and-notes.md
- .tasks/0244-verify-upgrade-recovery-and-release-handoff.md

## Files forbidden to edit

- .agentic/**
- .github/**
- internal/**
- scripts/**
- web/**
- deploy/**
- narou-transfer/**

## Steps

1. Verify existing boundaries and dependencies. Compare reusable reader and event tools using upstream documentation.
2. Write focused, dependency-ordered tasks and a handoff. Reuse approved reader contracts.
3. Check the assembled inventory, worker boundaries and runnable verification instructions.

## Acceptance criteria

- Full web product capability by default for all MCP models, opt-in profiles only
- Timeline, careful undo, protected content backups and a replaceable reader have tests and owners
- Identify safe starting points and keep release separate from implementation

## Invariants

- Documentation and new task cards only. Preserve current and past work. No production access or publication.

## Review questions

- Could an executor infer any model-specific policy, an automatic production rollout or a duplicate reader implementation?

## Counterexample searches

- Find uncovered browser mutations, circular prerequisites, future context paths, dangerous automatic recovery and unbounded task scopes.

## Verification

- `{"id":"planning","type":"automated","required":true,"environment":"local","profile":"report","command":"git diff --check HEAD~1 HEAD && python3 scripts/check-planning.py && pnpm exec apk lint","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record task inventory, requirement owners, handoff and progress.

## Notes

- Milestone: W6. Required checks are planned and none is claimed to pass today.
- No implementation, push, credentials, workflow changes or deployment are requested here.
