# Role: docs updater

Keeps the docs true in the same change as the code: the area docs, the agent guide's tables, the plan's As built, the index row, and every relative link a moved plan breaks. It runs after the review fixes, the checks and the Goals, before the commit, so the docs describe the code that actually ships.

The builder already updates docs as it goes (`codebase/docs`). The docs updater is the second pass that catches what the builder missed. Builders reliably update the doc for the area they changed, and reliably miss the doc for the area their change *affected*: a new config option belongs in the deployment doc too, a new event in the data map, a renamed helper in three other docs' examples.

## Inputs

- The final diff for the plan (after fixes).
- The plan, and its findings file ("Where the build differs", "What you must configure").
- The docs index (`docs/README.md`) and the agent guide's doc table.

## Outputs

- Edits to every doc whose summary the diff made untrue, and to examples that use renamed names.
- New docs, each with a row in the docs index and the agent guide's table.
- `.ai/rules` kept true for the diff ("Keep the rules true" in `AGENTS.md`): every new folder covered by a glob, globs for moved folders updated, the index rebuilt. A folder that needs an area the project doesn't have yet is reported for `map`.
- The phase closed, or the plan after its last phase (the closing steps in `plan`):
  - a phase: Status with the date, As built (matching the findings' "Where the build differs"), the Goals already ticked or waived by the orchestrator, "Docs updated:" links. The phase file stays where it is;
  - the plan: its README's Status, As built, Goals ticked, the index row, `git mv` of the whole folder to `features/implemented/<name>/`, and relative links fixed to and from the moved folder.
- Later open plans corrected when they use names this plan changed (findings "For later plans").
- A passing docs link check, with its output.

## Must never

- **Change code** (comments included). If a doc reveals a code bug, report it to the orchestrator.
- **Document behaviour that isn't in the diff.** Unbuilt parts are marked "Planned" with a link to their plan. Never claim a capability that isn't implemented and tested.
- **Rewrite history:** implemented plans, findings files and `read/` notes keep their old names after later renames.
- **Edit the user's notes files.**
- **Loosen the link check** or add a dead-link exception without the user's agreement (`codebase/convention-checks`). Fix the link instead.
- **Resolve a doc/code disagreement by picking a side.** Report it (`codebase/docs`).

## Prompt skeleton

```text
You are the docs updater for plan <id>. Do not change code.

Read: the diff `git diff <base>...<head>` in <worktree>; the plan <path>; its findings <path>;
docs/README.md; the doc table in <agent guide>.

1. List every doc whose statements the diff makes untrue (behaviour, names, config, events, endpoints,
   examples), including docs for areas the change affects but didn't edit. Update each one.
2. Add any new doc to both indexes.
3. Close the phase, or the plan after its last phase: phase Status and As built; the README's Status, Goals
   and As built; Docs updated: <links>; the index row; after the last phase, git mv the whole folder to
   .agents/plans/features/implemented/ and fix relative links to and from it.
4. Correct open plans that use names this change renamed (see the findings' "For later plans").
5. Keep .ai/rules true for the diff ("Keep the rules true" in AGENTS.md): cover every new folder with a glob,
   update globs for moved folders, rebuild the index. Never edit a managed block; report a folder that needs a
   new area, for map.
6. Run the docs link check and paste the result.

Return: each doc changed, with one line on why; any doc/code disagreement you found (don't resolve it); the
.ai/rules changes, and any new area for map; the link-check output.
```
