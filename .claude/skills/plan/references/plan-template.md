# Plan folders: template and lifecycle

Read when writing, confirming, building against or closing a plan. When a plan is required at all is owned by `codebase/docs`. How plans queue up is in [plans-index.md](plans-index.md).

## Layout

Every plan is a folder. The README is the plan; each file in `phases/` is one reviewable commit.

```
.agents/plans/features/<name>/
  README.md                 the plan: overview, shared design, phases table, plan-level Decisions and Goals
  phases/
    01-<slug>.md            one phase, one reviewable commit
    02-<slug>.md
  findings.md               `build`'s report, one `## Phase NN` section per phase
  screenshots/              `build`'s evidence
  read/                     the hand-off for a run on this plan (`overnight`)
```

- **There is no single-file plan.** A small plan is the same folder with one phase, `phases/01-<slug>.md`.
- **Two-digit phase numbers** in build order: `01-foundation.md`, `02-docker-sandboxes.md`. Three digits past 99.
- **The README holds what every phase shares:** the overview, the shared design, the rules every phase keeps, the plan-level Decisions and the plan-level Goals. A phase holds only its own slice.
- **Never move a phase file once it exists.** The README, findings, commits and the index link it. A finished phase stays where it is, with its Status, As built and ticked Goals.
- **The folder moves as a whole**, after the last phase: `features/<name>/` → `features/implemented/<name>/`.
- **A direction that isn't in the build order yet** is `.agents/plans/future/<name>/README.md`. It gets a `phases/` folder when it moves into `features/` and gets a number.

## Lifecycle

| State | Where | Status line | What happens next |
| --- | --- | --- | --- |
| Draft | README, and every phase | `Status: **draft 2026-11-01**` | The planner writes every section. Each open question goes in **Decisions**, with a recommendation |
| Questions asked | README, and the phases with questions | `Status: **draft 2026-11-01**, decisions to confirm` | The user answers in conversation ([roles/planner.md](roles/planner.md)) |
| Confirmed | README, and the phase about to be built | `Status: **confirmed 2026-11-01**` (or `confirmed 2026-11-01, as recommended (overnight run)`) | Decisions retitled and dated. Now, and only now, code may be written |
| Building | README, and the phase being built | README: `Status: **building 2026-11-02**, phase 02 of 05`; phase: `Status: **building 2026-11-02**` | The build loop in `build` |
| Phase implemented | that phase | `Status: **implemented 2026-11-02** (Goal 3 waived: see As built)` | As built written, every Goal ticked or waived, the phase left in place |
| Implemented | README, after the last phase | `Status: **implemented 2026-12-02** (decisions 1 and 3 changed by the user; see As built)` | Plan Goals ticked, As built written, index row updated, folder `git mv`-ed to `implemented/` |
| Closed | the moved folder | — | History. Later renames never rewrite it |

Rules:

1. **No code before the decisions are confirmed.** Before a phase is built, the README's Decisions and that phase's Decisions are confirmed and dated. Later phases' Decisions can be confirmed later. The only exception is auto mode, where every decision already has a recorded default (`overnight`).
2. **Re-read the plan before building a phase.** A plan describes the tree on the day it was written. Recheck the tree for code added since then, and rename or adapt that code the same way.
3. **A decision that changes during the build** is changed in place, with its new date, and noted in As built and the findings file.
4. **A phase is implemented only when every Goal is ticked, or the user waived it.** A waiver is written in the phase's As built.
5. **The plan is implemented when every phase is, and the README's Goals pass.** A Goal that can't be checked where the build runs is left unticked for the user, with the exact command.
6. **Implemented plans are history.** Later renames never rewrite them, and their old names stay. The same goes for findings files and `read/` notes.
7. **The README and each phase carry their own Status line.** The README's says `phase 02 of 05`; each phase's says what happened to that phase.
8. **Phase files never move.** Only the finished folder does.

## README template

Every section is present. For a section that doesn't apply, write `None.` and the reason (`Rules every phase keeps: none; one phase`). That way a reader can tell "considered and empty" from "forgotten".

```markdown
# <Plan name>

Status: **draft 2026-11-01**
Needs: <plans that must ship first, or "none">. Follows: [<related plan>](../<related>/README.md). Absorbs: [<older plan>](../<older>/README.md).
Skills: <every skill the build must load, from the areas it touches in `.ai/rules/index.md`, e.g. `backend/api`, `accounts/enumeration`, `accounts/tokens`, `testing/security-tests`>.

## Overview

The user's words, quoted and dated:

> "<their note>"

Then one paragraph restating it precisely. This is what the user reads to check you understood them.

## <Shared design>

One or more free-form sections the phases rely on: the end goal, the endpoints, the vocabulary, the flow a
phase can't change alone. Tables for vocabularies, numbered steps for flows, short code for shapes.

## Phases

| # | Phase | Adds | Needs | Status |
| --- | --- | --- | --- | --- |
| 01 | [foundation](phases/01-foundation.md) | <what this phase leaves working> | none | draft |
| 02 | [<phase>](phases/02-<slug>.md) | <what it adds> | 01 | draft |

**Next:** <the decision to confirm, or the phase to build, and anything to measure first>.

## Rules every phase keeps

1. **<A rule that holds in every phase.>** <Why, and what it prevents.>

## What it answers and what it can't

- **It answers:** <what the finished plan covers>.
- **It can't:** <the limits, so nobody assumes it covers more>.

## Decisions that span every phase

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | <one question> | <the recommendation and its reason, with the consequence the user would notice> |

## End state

<What the product looks like once every phase has shipped, in one paragraph.>

## Later, not planned yet

- **<Idea>:** <why it waits>.

## Goals

The plan is done when all of these pass, checked after the last phase:

- [ ] <an end-to-end outcome, with how to check it>
```

`As built` is added when the plan is closed. It is never left out: a missing As built means nobody checked.

## Phase template

A phase keeps every section below, ends in **Goals**, and takes its skills from the README's Skills line. It adds its own `Skills:` line only when it needs more.

```markdown
# 01 · <Phase name>

Status: **draft 2026-11-01**
Needs: <phase numbers that must ship first, or "none">. Part of: [<plan>](../README.md).

## Overview

What this phase leaves working, in one paragraph.

## Why

The problem in concrete terms: what's wrong or missing today, with real examples
(`POST /projects` is `createProject` here and `projects.add()` there).
What it costs (bugs, confusion, risk). What "done" looks like, in one paragraph.

## Features

Numbered list of every capability this phase adds, each one line and testable
("An owner can revoke a pending invitation; the link then answers 404").

## MVP

Which of the Features (by number) ship in this phase's build, and the one-sentence test of "done"
for the MVP. Anything not listed here is not built, even when it's easy.

## Optional

Nice-to-haves. Each one is built only if a Decision row says so. Otherwise it moves to Future features.

## Future features

Wanted, but not in this phase. Each becomes a later phase, a `.agents/plans/future/` direction, or a
"Later, not planned yet" line in the README. Name which.

## Design

The rule or flow being introduced, stated so someone could apply it without you.
Tables for vocabularies, numbered steps for flows, short code for shapes.
Name the files and modules involved and where new code goes (`codebase/structure`).
Names come from `codebase/naming`.

## API and data changes

- Endpoints added or changed: method, path, action, permission, rate limit, status codes (`backend/api`).
- Tables and columns added, each with its data-map row (personal data, purpose, retention, who sees it).
- Events added. Config added: name, default, and the production rule
  (for example, "production refuses to start without it").
- Migrations: the numbers this phase will use (its range, when parallel lines run; see `overnight`).

### Changes to existing code (refactors and renames)

As of <date>. Recheck <files> for anything added since before starting.

| Where | Now | After |
| --- | --- | --- |
| `lib/api/projects.<ext>` | `create` | `store` |

If it's true, say "This is a rename only. No behaviour, response, SQL or URL changes."

## Security

### The user's notes

Anything the user said about security, quoted. "None given" if none.

### Risks and how they're avoided

| Risk | Control |
| --- | --- |
| Revealing whether an email has an account | The same answer, status and timing for both; a test compares them (`accounts/enumeration`) |

Write "None new" only with the reason (no URL, header, loader or API change), and name the existing
tests that guard the boundary.

## Tests

- New tests: behaviour, security boundaries, real persistence (`testing/strategy`). For a new check, "see it fail on today's tree first".
- Existing suites that must pass unchanged.
- Commands to run: test, check, build, e2e.
- Screenshots to capture (screens, dialogs; light and dark, desktop and phone).

## Docs

Every doc that changes, and what changes in it. New docs and their index rows.

## Decisions

| # | Question | Recommendation |
| --- | --- | --- |
| 1 | Where do the tests go? | Beside the page they test; cross-area tests at the area root |
| 2 | Build Optional item 1 (CSV export)? | No: a Future feature. Nobody has asked for exports yet |

## Not included

What this phase deliberately leaves out, each with a one-line reason or the phase or plan that covers it.

## Goals

The phase is done when all of these pass:

- [ ] <a check someone other than the builder can run, and the result that means pass>
```

## Choosing the phases

- **One phase per reviewable commit.** The reviewer, the security review and the checks run per phase.
- **Split a phase that would touch more than one area heavily** (the whole API plus the whole UI plus the data model). Two phases that each leave the app working beat one that can't be reviewed.
- **Order phases so each builds on the last and leaves the app working.** Every phase ships something a user or a client can use, and never a half-migration the next phase finishes.
- **A plan that fits one reviewable commit has one phase**, `phases/01-<slug>.md`. Don't invent phases to look thorough.
- **Name a phase for the outcome**, not the layer: `02-sign-in`, not `02-backend`.

## Writing good Decisions

- **One question per row.** State it so the user can answer "yes" or pick an option without opening the code.
- **Every row has a recommendation and its reason.** "Up to you" isn't a recommendation. In auto mode the recommendation *is* what gets built.
- **Name the consequence the user would notice**, for example "**Today" and "Yesterday" are UTC days**, or "production refuses to start without `<CONFIG_VAR>`". Bold the few rows worth a look, so the user can skim a 22-row table.
- **The user's own asks are already decided.** If the user said "a Filters dialog with badges", that row reads "Decided (your note)". It isn't re-asked.
- **Don't ask what the docs answer.** A question whose answer is a written rule is a design statement, not a decision.
- **Prefer the reversible, safer option** as the recommendation when the choice is close.

## Writing good Goals

Goals are the completion gate. `build`'s orchestrator runs every Goal of a phase against the real thing, ticks it in the phase file, and records the evidence in the findings file. A phase is implemented only when every Goal is ticked or the user waived it; the plan is implemented only when its own Goals pass.

- **Each item is observable and checkable by someone other than the builder.** Say who runs what and what they see.
- **Each item names its check and the result that means pass:** a command and its expected output, a behaviour a user or client sees, a measured number, or a security control that refuses something.
- **Cover every MVP feature and every Security risk's control.** A feature without a Goal isn't verified; a risk without one has an untested control.
- **Never "code is clean" or "tests written".** That's the Tests section. A Goal asks whether the behaviour is true, not whether a file exists.
- **Run against the real thing:** the real install, the real app with its real configuration and database, not a dev shortcut or a mock.
- **Every phase leaves the app working**, so each Goal holds at the end of its phase, not only at the end of the plan.
- **The plan's Goals are the end-to-end outcomes,** checked after the last phase, and each names how to check it.
- **A Goal that can't be checked where the build runs** (a fresh VM, real DNS, a paid account) still gets written. `build` leaves it unticked and gives the user the exact command.

## Recording decisions

After the user answers, retitle the section and fill it in. The general rule (date, keep overrides visible) is `codebase/docs`. In a plan, it looks like this:

```markdown
## Decisions (confirmed 2026-11-01)

| # | Question | Decision |
| --- | --- | --- |
| 1 | Account settings page | **Moves like every page** (`settings/index.<ext>`). (Original recommendation — stay a single file until it gets tabs — replaced.) |
| 2 | Where tests go | **Beside the page they test.** |
```

The README's `## Decisions that span every phase` is confirmed before the first phase is built. Each phase's `## Decisions` is confirmed before that phase is built; later phases can wait, and their Status lines still say `decisions to confirm`.

In auto mode, the heading says how the decisions were confirmed: `## Decisions (confirmed 2026-11-01, as recommended)`. Every row is then a default the user can still overturn. `read/questions.md` lists the ones worth a look.

- The date is when the user confirmed, not when you wrote the plan.
- An override keeps the original recommendation in its row, marked replaced, so nobody "fixes" it back.

## As built

Added when a phase or the plan is closed. It is never left out: a missing As built means nobody checked.

A phase's As built names what differs and any Goal the user waived:

```markdown
## As built

Built as planned. Goal 3 is waived: the real DNS provider needs a paid account, so the user checks it.

- <What differs, and why>.
- <Anything found and fixed along the way>.
```

The plan's As built names the phases and links the findings:

```markdown
## As built

Built as planned. Small differences:

- <What differs, and why> (for example, a local name collided, so the list became `MemberList`).
- Phases: 1 `<short-sha>`, 2 `<short-sha>`, 3 `<short-sha>`.

Findings: [findings.md](findings.md). Screenshots: [screenshots/](screenshots/). Docs updated: [<doc>.md](../../../../../docs/<doc>.md), AGENTS.md rule 4.
```

"Built as planned" is fine when it's true. Every difference listed here is also listed in the findings file's "Where the build differs from the plan" section.

## Closing a phase

1. The orchestrator ticks every Goal in the phase file's `## Goals` against the real thing, or writes the waiver in As built with its reason.
2. The docs updater sets the phase's `Status: **implemented <date>**`, noting any waived Goals.
3. It writes the phase's `## As built`, and links the docs that changed.
4. The orchestrator completes its `## Phase NN` section in `findings.md`, Goals evidence included.
5. Commit the phase. **The phase file stays where it is.**

## Closing a plan

1. Every phase is implemented.
2. The orchestrator runs the README's Goals against the real thing, ticks them, and records the evidence in `findings.md`.
3. The docs updater sets the README's `Status: **implemented <date>**`, noting any user-changed decisions, and writes its `## As built` with the phase commits.
4. Update the plan's row in the index ([plans-index.md](plans-index.md)): Status with the date, plus any deviation ("implemented 2026-10-31, before plan 2").
5. `git mv .agents/plans/features/<name> .agents/plans/features/implemented/<name>` and fix the relative links to and from it. The docs link check catches any you miss.
6. Do this in the last phase's commit, not as a separate tidy-up later.
