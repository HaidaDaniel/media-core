# Task System

- One task file per unit of work.
- Each task must list context files, allowed files, acceptance criteria, and verification commands.
- Choose checks from this repository's tools and the task's changed behavior; APK does not impose its own quality pipeline.
- Use focused feedback during edits and a non-overlapping final verification set on the committed candidate; coverage already runs its measured tests.
- Documentation-only tasks need applicable contract, link, or example checks rather than unrelated application suites.
- Independent review inspects current trusted evidence and focused counterexamples; rerun broader checks when evidence is stale, failed, missing, or insufficient.

For local tasks, use the [repository CLI](engineering/apk-tooling.md#pinned-version)
with `pnpm exec apk`. Supervised launches have a separate eligibility check.

## File ownership for supervised work

Ordinary tasks include their own card and `docs/progress.md` in the allowed
files. For a supervised assignment, add the exact tag `INTERACTIVE` and
list only the worker's editable files under `Files allowed to edit`. Use
1–64 distinct literal repository paths. Keep task files and the progress
log out of the worker's permissions.

In `Documentation updates`, include both lines below. Replace the example
card path with the actual path. APK preserves this section on state changes.

```text
- APK manages .tasks/NNNN-example.md
- Integration owner updates docs/progress.md
```

Run `python3 scripts/check-planning.py` after adding the inventory and
requirement entries. Orchestrator separately checks the live checkout,
the allowed files and the project space before delegation.

## Supervised handoff for media-core

This checklist builds on the file ownership rules above and covers local
planning and handoff only. NAS deployment and the media libraries stay
outside the task.

Before choosing a card, confirm the toolchain and the checkout:

- The supervised profile still requires APK 0.6.6 at `773b69a` (ADR-0027).
  The local 0.6.14 pin is ineligible for this profile. Stop before delegation
  unless Orchestrator has a reviewed profile matching the installed build.
- Work starts from a clean checkout whose live branch is `main` and
  matches `origin/main`. Stop on a dirty checkout or any other branch.

Choose the card:

- The coordinator selects exactly one todo card with `Owner: none` and
  the exact `INTERACTIVE` tag.
- Require low or medium risk, every `Depends on` entry completed, and
  `Files allowed to edit` listing exact editable files with no globs and
  no task metadata.
- The planning check `python3 scripts/check-planning.py` above remains
  part of this workflow.

Run the plan preflight:

```text
agents plan media-core PREVIOUS_OPERATION --task NNNN
```

- Replace `NNNN` with the selected card's four-digit task number.
- Replace `PREVIOUS_OPERATION` with the id of the last CLOSED operation
  reported by `agents --json`. Omit `PREVIOUS_OPERATION` only for an
  unused slot; never invent an id.
- A `READY` result is a read-only preflight. READY cannot prove the
  worker launched and does not authorize publication.

Launch and confirm:

- READY is not a launch. Starting work requires a separate, explicit
  order from the coordinator chat.
- After the order, confirm the worker appears in its own tab in the named
  Herdr space `media-core`. The space name is exact; a different or
  unanchored space is a stop.
- Stop on a refusal or a missing visible worker and report the stop.
  Never start a hidden fallback.
- Keep three states distinct: a successful READY plan, a visibly running
  worker, and a verified result. Report each separately.
