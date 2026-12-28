# Task 0162 - Resolve readable translations without exposing drafts

State: todo
Owner: none
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: true
Depends on: 0160,0138
Tags: uml,w4,p0

## Goal

Read selected or explicit historically published version for the same key via session. Validate immutable digest and source link. Return safe flags for missing, pending, removed or stale, with explicit original fallback.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/httpapi/reader*.go
- internal/httpapi/browser_library.go
- internal/app/reader*.go
- internal/library/publication*.go
- .tasks/0162-resolve-readable-translations-without-exposing-drafts.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/library_api.go at ReadLibraryTranslationChapter. Latest-per-language progress cannot identify the chosen readable bytes.
2. Read selected or explicit historically published version for the same key via session. Validate immutable digest and source link. Return safe flags for missing, pending, removed or stale, with explicit original fallback.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- unselected draft never returned even by direct URL
- Wrong language or edition rejected
- Historical version clearly identified
- Corrupt blob not rendered
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for unselected draft never returned even by direct URL / wrong language or edition rejected / historical version clearly identified / corrupt blob not rendered

## Review questions

- Does the change resolve this observable gap? Latest-per-language progress cannot identify the chosen readable bytes.

## Counterexample searches

- unselected draft never returned even by direct URL / wrong language or edition rejected / historical version clearly identified / corrupt blob not rendered

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/app ./internal/library","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record readtx outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Use the session route registry in browser_library.go. Preserve any existing presentation order, labels and stable identifiers from 0196.
- Milestone: W4. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/httpapi/reader*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
