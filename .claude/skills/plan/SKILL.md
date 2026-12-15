---
name: plan
description: Run when the user asks for a plan or hands over a feature idea to scope. Covers plan folders with phases, Goals as the completion gate and the build queue.
argument-hint: "[feature name or request]"
disable-model-invocation: true
---

# Plan

Stages 2–3 of the pipeline, and the map for all five commands. Agents build fast and report confidently. The failures this workflow prevents come from that:
- **The wrong thing gets built**, because a decision was assumed: hence confirmed Decisions before code.
- **Work is graded by its own author**: hence the orchestrator reading the diff, and a reviewer who never sees the builder's summary.
- **The user comes back to 40 commits and no idea what was decided**: hence findings files and the `read/` folder.
- **Nobody can say when a phase is done**: hence **Goals** on every phase and on the plan, checked by the orchestrator.
- **Parallel lines collide**: hence worktrees with their own database, migration range and test budget.

Every rule in the five pipeline commands (`triage`, `plan`, `build`, `overnight`, `ship`) answers one of these.

It writes the plan folder and its index row, then puts the open questions to the user with a recommendation on each.

`$ARGUMENTS` may give the feature, the notes, or a plan name.

## When to use

- The user hands over a notes file, an idea, or "make a plan for X".
- Writing, confirming or closing a plan or one of its phases; picking the next plan to build.
- Adding a plan to the queue, or splitting a plan into phases.

## References

| Reference | Read when |
| --- | --- |
| [references/plan-template.md](references/plan-template.md) | Writing, confirming or closing a plan or phase: the folder layout, both templates, Writing good Goals, recording decisions, As built. |
| [references/plans-index.md](references/plans-index.md) | Adding a plan to the queue, choosing the next one, shaping the phases, or using `future/`. |
| [references/roles/planner.md](references/roles/planner.md) | Briefing the planner sub-agent, or holding the question conversation. |

## The pipeline at a glance

| # | Stage | Who | Output | Gate to the next stage |
| --- | --- | --- | --- | --- |
| 1 | Intake | planner | triage table: every note routed | every note accounted for |
| 2 | Plan | planner | `.agents/plans/features/<name>/README.md` and `phases/`, index row | every template section present, every phase ends in Goals |
| 3 | Questions | planner, with the user | Decisions with recommendations | **confirmed by the user**, or auto mode with every default recorded |
| 4 | Line | orchestrator | worktree, branch, dev DB, migration range | none of this shared with another line |
| 5 | Build | builder | code, tests, docs, screenshots, draft findings | the builder's own checks pass |
| 6 | Diff check | orchestrator | notes back to the builder | the diff matches the plan |
| 7 | Security review | security reviewer (blind) | severity table | none |
| 8 | Fixes | builder | fix commits, replay tests | every High and Medium fixed, or put to the user; re-review if new security logic |
| 9 | Checks and Goals | orchestrator | exact counts; every Goal ticked with evidence | full suite green, every Goal passed or waived |
| 10 | Docs and close | docs updater | docs true, phase or plan closed, links fixed | link check passes |
| 11 | Commit | committer | one commit per phase | packed securely |
| 12 | Report | orchestrator | findings complete, `read/` updated | none |
| 13 | Push, PR | committer | branch, PR URL | **only with the user's authorisation** |

This maps the user's own wishlist: a planning agent → a conversation that prompts with questions → confirm before build (or auto) → a new worktree → reviewer, security and docs-updater agents → secure commit packing and push → a PR. The "reviewer" in that list is stage 6, plus any extra blind reviewer you add.

The other skills name their stages: `triage` is stage 1, `build` is stages 5–10, `overnight` is stage 4 and the same loop across the queue, and `ship` is stages 11 and 13.

Owned elsewhere, and not repeated here:
- when a plan is required, reading docs first and recording decisions: `codebase/docs`;
- renames: `rename`;
- shared-machine etiquette, destructive actions and completion reports: `codebase/agent-etiquette`;
- test suites and e2e isolation: `testing/strategy`;
- the commands, env files and the local database: `codebase/dev-loop`, `production/env-files`, `testing/test-databases`;
- what the security reviewer checks against: `security/defaults`.

## 2. Plans: folders, phases and lifecycle

- **Every plan is a folder:** `.agents/plans/features/<name>/README.md` plus `phases/NN-<slug>.md`. A small plan is one phase; there is no single-file plan. Findings (`findings.md`) and `screenshots/` live in the same folder.
- **The README is the plan.** It holds the Overview (the user's words quoted and dated, then a restatement), the shared design, the Phases table and a **Next:** line, the rules every phase keeps, the plan-level Decisions, the end state, the plan-level **Goals**, and As built when closed.
- **Each phase file is one reviewable commit.** It keeps the full section set, starts with `Part of: [<plan>](../README.md)`, and ends with **`## Goals`**.
- **Lifecycle:** draft → questions asked → decisions confirmed (dated) → building (phase n of m) → each phase implemented with its As built and ticked Goals → the plan implemented with its As built and ticked Goals → `git mv` to `implemented/`. The README and each phase carry their own Status line. Phase files never move.
- **MUST** use the full templates: [references/plan-template.md](references/plan-template.md). Between them they keep the user's own scope sections (**Overview** in their words, **Features**, **MVP**, **Optional**, **Future features**, **Security** with their notes quoted) alongside the engineering sections (**Why**, **Design**, **API and data changes**, **Tests**, **Docs**, **Decisions**, **Not included**).
- **Every section is present.** An empty one says `None.` and gives the reason, so "considered" can be told apart from "forgotten".
- **MVP is the cut line.** The builder builds the MVP plus any Optional items a Decision approved, and nothing else. Future features name where they'll go. Not included says what won't be built, and why.
- **Every Decision has a recommendation, its reason, and what the user would notice.** The user's own asks are marked "Decided (your note)", not asked again.
- **Every phase, and the plan, ends in Goals someone other than the builder can check.** They cover every MVP feature and every Security risk's control, name a command or behaviour and its expected result, and run against the real thing. Guidance: [references/plan-template.md](references/plan-template.md#writing-good-goals).
- **NEVER write code before the decisions are confirmed**, except in auto mode (`overnight`). Before a phase is built, the README's Decisions and that phase's Decisions are confirmed and dated; later phases can wait.
- **One phase, one reviewable commit.** Split a phase that would touch more than one area heavily, and order them so each builds on the last and leaves the app working.
- **Re-read the plan, and recheck the tree, before building a phase.** A plan describes the tree on the day it was written.
- **A phase is implemented only when every Goal is ticked or the user waived it.** The plan is implemented when every phase is and the README's Goals pass. A Goal that can't be checked where the build runs is handed to the user with its exact command.
- **Implemented plans, findings and `read/` notes are history.** Never rewrite them for later renames.

## 3. The plans index is the build queue

- `.agents/plans/README.md` holds one table: **`#` · Plan (link to its README + a one-line summary naming the new tables, env vars, events and components) · Needs (plan numbers) · Status**.
- **The next plan to build** is the first row whose Needs have all shipped and whose decisions are confirmed.
- **One row per plan.** The plan's own Phases table lists its phases; the index never repeats them. A building row reads `building (phase 02 of 05)`.
- **Later plans are written with the names earlier plans introduce.** "How the open plans fit together" names the shared locks, components, payload owners and naming sources.
- Numbers never change, and shipped rows stay, with their date and any deviation ("implemented 2026-10-31, before plan 2").
- `.agents/plans/future/<plan>/README.md` holds bigger directions, with a **Starts after** column. A future plan moves into `features/` (and gets a number and a `phases/` folder) once its decisions are confirmed and it's next.
- A large plan is a plan with many phases: its own Phases table and its "Rules every phase keeps" live in its README. Large and small plans use the same folder format.
- Details: [references/plans-index.md](references/plans-index.md).

## Pre-merge checklist

- [ ] The plan is a folder: a README and `phases/NN-<slug>.md`, each with every template section (`None.` with a reason where empty), and its index row has Needs and Status.
- [ ] Every phase, and the plan, ends in **Goals** that say when it is done and how to check it, covering every MVP feature and every Security risk's control.
- [ ] Decisions were confirmed by the user and dated, or, in auto mode, each has a recorded default and the user's instruction is quoted in `questions.md`.
- [ ] Each finished phase has Status implemented, As built, and every Goal ticked or waived with the reason.
- [ ] A closed plan has its README's Goals ticked, its As built, and its folder `git mv`-ed to `implemented/` with the links fixed.
