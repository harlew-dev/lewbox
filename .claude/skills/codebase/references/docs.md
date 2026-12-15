# Docs and plans

Read before changing an area, or when adding a doc or plan or a doc and the code disagree.

A codebase stays consistent only if its rules are **written down** (docs) and **changed deliberately** (plans and recorded decisions). Every rule here exists because the alternative — conventions held in someone's head — decays with every change, and a stale doc or a guessed decision gets copied by the next person (or agent) who reads it.

What the names *are* is owned by `codebase/naming`; where code *lives* by `codebase/structure`; whether the rules hold is `codebase/convention-checks`'s. This skill owns the written record.

## When to use

- Starting any change: find which docs and plans cover the areas you'll touch.
- Adding or updating a doc.
- A doc and the code disagree.
- A feature, table, package, endpoint family or dependency is about to be built (does it need a plan?), or a plan is being confirmed or closed.
- Recording a decision, or the user overrides your recommendation.

## References

| File | Read when |
| --- | --- |
| [docs/docs-folder.md](docs/docs-folder.md) | Setting up `docs/`, adding a doc, or unsure what a doc should contain |
| [docs/sync-pass.md](docs/sync-pass.md) | Running `/docs` or `/docs internal`: inventorying areas, comparing, reporting and fixing |

## 1. Read the docs before changing an area

- **ALWAYS**, before the first edit, list every area the change touches and read each area's doc **in full**. Most changes touch several: a new endpoint touches endpoints, auth, rate limits, database and API testing docs, plus the frontend API-client doc if the UI calls it. A new component touches design and UI-kit docs. This applies to subagents too — brief them to read the docs.
- If the work has a plan (open or implemented), read it. **Its confirmed decisions override your defaults.**
- **Follow the docs over your own habits.** The docs hold what the code alone doesn't show: naming, patterns, security rules, known pitfalls.
- **When a doc and the code disagree, or a doc's rule doesn't fit the task: STOP and tell the user.** Say which doc, which code, and what you'd propose. **NEVER** silently pick one side.
  - Why: either the doc is stale (and the next reader will be misled) or the code is wrong (and your change would copy the bug). Only the user knows which.

## 2. Keep the docs true, in the same change

- **MUST** update every doc whose summary your change makes untrue, **in the same change** (same commit/PR). Not "later", not a follow-up ticket.
- A new doc gets a row in the docs index (`docs/README.md`) and in the agent guide's doc table (`AGENTS.md` or equivalent).
- Docs are **short per-area summaries** (how it works, the rules, the pitfalls), not tutorials or code dumps. See [docs/docs-folder.md](docs/docs-folder.md).
- A link checker runs in `check`: every relative link and `#anchor` in tracked markdown must resolve. **Fix a dead link; never ignore it.** The check itself is `codebase/convention-checks`'s.
- When you rename something, `grep` the old name across code, docs and **open** plans and update every mention. Implemented plans are historical records and keep the old names.

## 3. Plans before architectural changes

- **MUST** write a plan folder in `.agents/plans/features/<name>/` (a `README.md` and one file per phase in `phases/`), and have the user confirm its decisions, **before writing code**, for: a new feature; a new table, package, event, listener or endpoint family; a new dependency; any change to auth, security, rate limits, or how layers fit together; a convention change (renaming across layers, or moving files by a new rule). Bug fixes and changes within an existing design don't need a plan, and small items from the user's notes can be built as one batch without one (`triage`).
- The template, the folder layout, the lifecycle (draft → confirmed → phase built with its Goals ticked → As built → the folder `git mv`-ed to `implemented/` after the last phase), the plans index and the build loop are owned by `plan`.

## 4. Record decisions with dates and overrides

- Every decision is recorded where it applies (the plan's Decisions table), with the **date confirmed**: `## Decisions (confirmed 2026-11-01)`.
- When the user overrides your recommendation, record **both**: the decision, and `(Original recommendation — <what you proposed> — replaced.)` Mark it in the Status line too: `implemented 2026-11-02 (decisions 1 and 3 changed by the user)`.
  - Why: a future reader (or you, next month) needs to know a rule was chosen deliberately against the obvious alternative, so they don't "fix" it back.
- A plan written against a snapshot says so: "As of 2026-11-01 … recheck the tree for anything added since before starting."

## Pre-merge checklist

- [ ] Read every doc (and plan) for each area touched before the first edit.
- [ ] No unresolved doc/code disagreement — or the user was told and decided.
- [ ] Every doc the change made untrue updated in this change; new docs indexed; doc links pass.
- [ ] Architectural change? A plan folder exists with confirmed, dated decisions and a phase that ends in Goals; on completion: Status, As built, Goals ticked, and the folder moved to `implemented/` after the last phase.
