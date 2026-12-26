# Task System

- One task file per unit of work.
- Each task must list context files, allowed files, acceptance criteria, and verification commands.
- Choose checks from this repository's tools and the task's changed behavior; APK does not impose its own quality pipeline.
- Use focused feedback during edits and a non-overlapping final verification set on the committed candidate; coverage already runs its measured tests.
- Documentation-only tasks need applicable contract, link, or example checks rather than unrelated application suites.
- Independent review inspects current trusted evidence and focused counterexamples; rerun broader checks when evidence is stale, failed, missing, or insufficient.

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
