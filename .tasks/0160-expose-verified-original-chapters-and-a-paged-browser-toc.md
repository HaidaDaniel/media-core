# Task 0160 - Expose verified original chapters and a paged browser TOC

State: review
Owner: codex-uml-mc-w1
Mode: mvp
Lane: implementation
Type: feature
Scope: internal
Risk: medium
Parallel: true
Depends on: 0112,0103
Tags: uml,w4,p0

## Goal

After reader approval serve bounded session GET for pinned original, hash and previous or next from a revision-bound paged table of contents. Reject wrong edition and unsupported keys. Do not accept filesystem paths.

## Context files

- AGENTS.md
- docs/task-system.md
- docs/decisions.md
- internal/app/library_api.go
- docs/unified-media-library/architecture/target-architecture.md
- docs/unified-media-library/architecture/domain-ownership.md

## Files allowed to edit

- internal/httpapi/browser_library*.go
- internal/httpapi/reader*.go
- internal/app/reader*.go
- internal/library/summaries*.go
- .tasks/0160-expose-verified-original-chapters-and-a-paged-browser-toc.md
- docs/progress.md

## Files forbidden to edit

- .agentic/**
- .github/**
- AGENTS.md
- package.json
- pnpm-lock.yaml

## Steps

1. Read internal/app/library_api.go at ReadLibrarySourceChapter. Only machine clients have a direct chapter read surface.
2. After reader approval serve bounded session GET for pinned original, hash and previous or next from a revision-bound paged table of contents. Reject wrong edition and unsupported keys. Do not accept filesystem paths.
3. Pin a failing case before the change. Assert both the public response and resulting state after retry in an isolated integration test. No UI edits for this boundary.

## Acceptance criteria

- Use existing source plus immutable positive number as the v1 key before 0120. Hold ambiguous labels or renumbering. Never infer order from a contiguous count.
- 1 then 3 never requests 2
- No unauthenticated bytes
- Changed pointer cannot mix revisions
- Damaged content returns a visible error
- Record the observed result and a negative or interrupted case for independent review.

## Invariants

- Use disposable state and synthetic inputs only. No NAS or real provider access; preserve edition history and non-book consumers

## Required evidence

- Candidate SHA and sanitized proof for 1 then 3 never requests 2 / no unauthenticated bytes / changed pointer cannot mix revisions / damaged content returns a visible error

## Review questions

- Does the change resolve this observable gap? Only machine clients have a direct chapter read surface.

## Counterexample searches

- 1 then 3 never requests 2 / no unauthenticated bytes / changed pointer cannot mix revisions / damaged content returns a visible error

## Verification

- `{"id":"local-1","type":"automated","required":true,"environment":"local","profile":"deterministic","command":"go test -count=1 ./internal/httpapi ./internal/app ./internal/library","evidenceRef":"docs/progress.md"}`

## Documentation updates

- Record reader outcomes, command results, versions and outstanding limitations in docs/progress.md.
- Update docs/progress.md at lifecycle changes.

## Notes

- Milestone: W4. Unified Media Library · media-core · P0 · complexity medium · lane B, Go HTTP and session contracts.
- Context: ADR-0013 and ADR-0023/24/25. Cross-repository prerequisites before claim: none, use the local boundary or fixtures. Check campaign manifest even when APK lists no foreign dependency.
- Concurrency: serialize edits to internal/httpapi/browser_library*.go and any overlapping allowed path. Recheck prerequisites on the integrated SHA. No other repository or adjacent refactor.
- Stop for an unapproved scope change, real access or an incompatible published contract. Obtain explicit disposition of the relevant ADR-0023/25 exclusion before enabling this capability.
- Withdraw the change as a separate revert. Keep old reads, persisted history and user selections intact.
- Done requires candidate verification, independent review on the same SHA, policy gate and separate lifecycle record. Future tests only, none is claimed to pass today.
