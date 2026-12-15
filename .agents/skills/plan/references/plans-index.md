# The plans index: the build queue

Read when adding a plan to the queue, picking the next plan to build, shaping a plan's phases, or closing a plan.

## Layout

```
.agents/plans/
  README.md                      the index: open plans in build order, future plans, how they fit together
  features/
    <plan>/README.md             an open plan: overview, shared design, phases table, plan-level Decisions and Goals
    <plan>/phases/NN-<slug>.md   one phase, one reviewable commit (`build`)
    <plan>/findings.md           the plan's build report, one `## Phase NN` section per phase
    <plan>/screenshots/          evidence (`build`)
    <plan>/read/                 the hand-off for a run on this plan (`overnight`)
    read/                        the hand-off for a run across open plans
    implemented/<plan>/          shipped plans, whole folders
  future/<plan>/README.md        bigger directions, not in the build order yet
```

**`features/` holds only open plans.** A plan that has shipped is `git mv`-ed into `implemented/`, so a directory listing is the to-do list.

**Every plan is a folder**, with a `README.md` and a `phases/` directory ([plan-template.md](plan-template.md#layout)). A small plan is one phase. There is no single-file plan.

## The index table

`.agents/plans/README.md` begins with one sentence on the rule (every architectural change gets a plan before code) and then the table:

```markdown
## Open plans, in build order

Build them in this order. Each one assumes the ones above it are done, and later plans are
written with the names and tables earlier ones introduce.

| # | Plan | Needs | Status |
| --- | --- | --- | --- |
| 1 | [<plan>](features/implemented/<plan>/README.md): `<resource>.<fact>` event names; a `CHECK` on `<table>.<column>` | none | implemented <YYYY-MM-DD> |
| 4 | [<plan>](features/implemented/<plan>/README.md): budgets on every signed-in request, quotas; `<old_table>` → `<new_table>` | 1, 2 | implemented <YYYY-MM-DD>, before plan 2 (its name test is a test of its own) |
| 5 | [<plan>](features/<plan>/README.md): real client IPs behind a proxy (`<IP_HEADER_VAR>`, `<PROXIES_VAR>`) | 4 (limit keys) | decisions confirmed <YYYY-MM-DD> |
| 6 | [<plan>](features/<plan>/README.md): challenge levels, a `<Dialog>` component | 4, and 5 before any proxied deploy | building (phase 02 of 05) |
```

Column rules:

| Column | Holds | Why |
| --- | --- | --- |
| `#` | A number that never changes once given. Shipped rows stay in the table | Plans, findings and commits refer to "plan 4". Renumbering breaks every reference |
| Plan | A link to the plan folder's `README.md`, then a **one-line summary naming what it introduces**: new tables, env vars, events, components, limit names | The next planner writes against these names without opening every plan |
| Needs | Plan numbers that must ship first, with the reason in brackets when it's partial ("4 (limit keys)"; "6 optional") | This is the dependency graph. The next buildable plan is the first row whose Needs have all shipped |
| Status | `draft`, `decisions to confirm`, `decisions confirmed <date>`, `building (phase 02 of 05)`, or `implemented <date>`, plus any deviation | The queue's state at a glance. The phase count comes from the plan's own phases table. A deviation like "before plan 2" or "the admin page moved to plan 21" explains history without opening the plan |

Rules:
- **Add the row when the plan is drafted,** not when it's built.
- **One row per plan,** linking its README. The plan's own table lists its phases; the index never repeats them.
- **Later plans use the names earlier plans introduce.** If plan 6 depends on plan 4's limit struct, plan 6 says `threshold` levels on plan 4's `Limit`. It never invents a parallel name.
- **When a plan's scope moves** (a page moves to another plan), both rows say so.
- **Never delete a shipped row.** The table is the project's shipped history.
- **Two plans with the same number** is a merge accident. Fix it when you see it: give the later one the next free number.

## How the open plans fit together

A section after the table. It names whatever is shared across plans, so two builders don't each invent their own:
- **Shared names:** where they come from (`codebase/naming`, the naming doc), and which plan introduces which.
- **Shared locks:** "Deletion and invitations take the same tenant row lock, always in `id` order."
- **Shared components:** "Plan 3 adds `ConfirmationDialog`; every later confirmation uses it."
- **Ownership of shared payloads:** "Plan 6 owns the `rate_limit.reached` payload."
- **Pointers to plans whose README carries rules later plans follow.**

Update this section when a plan is drafted that touches something shared.

## Implementing a plan (the short version in the index)

The index carries this checklist, so a builder who only opens the index still follows it:
1. Confirm the README's Decisions and the next phase's Decisions with the user first.
2. Read the docs for every area it touches, plus the naming doc and the checks doc. Don't work around a failing check (`codebase/convention-checks`).
3. Build one phase, run its Goals, and commit it. The next phase starts from the README's `Next:` line.
4. After the last phase, run the README's Goals and close the plan ([plan-template.md](plan-template.md#closing-a-plan)).

## Future plans

`.agents/plans/future/` holds bigger directions that aren't in the build order: a core extraction, a rewrite, a new product area. Each is `.agents/plans/future/<plan>/README.md`, a folder with a README and no phases yet. They have their own table:

```markdown
## Future plans

| Plan | Starts after | Status |
| --- | --- | --- |
| [<plan>](future/<plan>/README.md): extract the core into a reusable library and starter | the open <feature> plans (`<part>`, `<part>`), since they change many of the files it moves | decisions to confirm |
```

- **"Starts after"** replaces Needs. A future plan waits on a milestone, not on a single plan.
- A future plan **moves into `features/`, gets a numbered row and grows its `phases/`** only once its decisions are confirmed and it's next.
- A plan's "Future features" section can point at a `future/` direction.

## Plan folders

Every plan owns its own phases table and the rules a phase can't change alone, in its README ([plan-template.md](plan-template.md#readme-template)). Large and small plans use the same format: a large plan simply has more phases, and each phase is its own reviewable commit with its own Goals.
