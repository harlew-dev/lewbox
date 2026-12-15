---
name: realign
description: Run when the user says the agent has drifted from the skills mid-session. Covers re-reading the rules from disk, checking the change, doing what was missed and restating the rules in force.
argument-hint: "[--check] [--skip-code] [base]"
disable-model-invocation: true
---

# Realign

Puts a session back on the skills' rails. An agent that has drifted stopped updating rules, docs or plan bookkeeping, or ignored the rules for the files it touched. This re-reads every rule from disk, checks the change against all of them, does what was missed, and ends by restating the rules in force so they sit at the most recent point of its context for the rest of the session.

`$ARGUMENTS`:
- **Empty:** everything not yet on the default branch, plus uncommitted and untracked work (the same scope as `audit --changes`).
- **A base ref** (`main`, `HEAD`, a SHA): the change since that ref, plus uncommitted and untracked work. `HEAD` is uncommitted work only.
- **`--check`:** read-only. Report the checklist and write nothing.
- **`--skip-code`:** housekeeping only: skip the code checks, the code fixes and the project check run.

Flags combine (`/realign --check --skip-code main`).

## When to use

- Mid-session, when the agent has drifted: it stopped loading rules, updating the rules or docs, or keeping a plan's bookkeeping current.
- A weaker model, or a long context, has lost track of what the skills require of the files it is touching.
- Not `audit --changes` (heavy, pre-ship, verified issues, writes an audit folder) and not `map --check` (whole-project rule drift). This is a fast, in-session correction of one change.

## 1. Rules

1. **NEVER trust memory.** Re-derive everything from disk: `git status`, the diff against the base, added, moved and deleted folders, `.ai/rules/`, and the installed skills. The conversation's account of what was done or read is not evidence.
2. **Re-read the rules in full, again.** The managed block in `AGENTS.md`, `.ai/rules/index.md`, every rule whose globs cover the changed files (its managed block and its project notes), and every reference those rules name, even the ones you believe you already read.
3. **Without `.ai/rules/index.md`, stop** and say to run `map` (or `update-skills` when `.ai/skills.json` is missing). Never guess the routing.
4. **The conversation gives one input: lasting conventions the user stated** ("always…", "never…"). If the earlier conversation isn't visible, ask rather than guess. Never invent one.
5. **The checklist is fixed, and every row ends as one of: done, fixed now, not applicable, needs user**, with evidence (`file:line`, or a command and its result). A bare "all good" is not allowed.
6. **NEVER edit a managed block**, commit, push or change git state. `map` replaces managed blocks.
7. **Fix housekeeping directly.** Fix a code violation directly only when it is small, local to this change and needs no decision, with the same smallest-fix discipline as `fix` and a test where the reference requires one. Anything needing a design decision, a new table, endpoint family or dependency, a change users would notice, or work outside this change's diff is listed with `file:line` and pointed at `/fix`, `/plan` or `/audit --changes`.
8. **A security-sensitive code fix is listed, not fixed here.** Sign-in, permissions, tokens, limits, secrets or tenant scoping go to `/fix`, which has the blind review.
9. **This is not a bug hunt.** No hunts, no verifier, no audit folder, and no new files in `.agents/`; the only edits there are row 5's bookkeeping. It corrects drift from the skills; it does not look for bugs.
10. **`--check` writes nothing**, including housekeeping fixes.

## 2. Checklist

| # | Check | Outcome and evidence |
| --- | --- | --- |
| 1 | **Rules true:** new folders covered by a glob; moved or renamed folders' globs updated; the index rebuilt in the format the `AGENTS.md` managed block gives ("Keep the rules true") | the glob and the folder, or the rebuilt index |
| 2 | **User-stated conventions** recorded below the matching rule's managed block; proposed in the report if unsure it should last | `file:line` |
| 3 | **Internal and public docs** the diff made untrue updated (`codebase/docs`, `codebase/public-docs`); if a doc and the code disagree, stop and ask | the doc and the code |
| 4 | **Same-change companions:** a migration's factory, seeders and model; structure docs for layout changes; a convention-check exception's reason | `file:line` |
| 5 | **Plan and audit bookkeeping** when the work belongs to one: plan Status, index row and As built; findings file; audit issue status (`plan`, `build`, `audit`) | `file:line` |
| 6 | **The Always list** across the diff | `file:line` |
| 7 | **Each loaded reference's numbered rules and Pre-merge checklist** against the diff | `file:line` |
| 8 | **New behaviour has tests**, and no test was skipped, loosened or retried | test name and run |
| 9 | **The project's format, lint, type and test commands** run once (`codebase/dev-loop`; `codebase/agent-etiquette`), with exact counts | the command and its result |

Rows 6–9 are skipped with `--skip-code`.

## 3. Steps

1. **Load the rules** (rule 2): the `AGENTS.md` managed block, the index, each covering rule, each reference it names.
2. **Establish the change.** Resolve the base as `audit --changes` does, then collect `git diff --name-only <base>...HEAD` and `git status --porcelain` for staged, unstaged and untracked non-ignored files. Note every folder added, moved or deleted, for row 1. With no changed files, say so and stop.
3. **Check** every row in section 2, recording the evidence as you go. Name what is not applicable and why.
4. **Fix** what rules 7 and 8 allow, then re-check each fixed row. List the rest with `file:line` and the command that should take it.
5. **Checks.** Run the project's format, lint, type and test commands once, unless `--skip-code`. Report exact counts.
6. **Report** the checklist table, the files changed, the items left for the user, and the skills and references loaded. End with **Rules in force**.

**Rules in force** is at most about 12 lines, always last: the specific rules that apply to the files in scope, plus the Always items that apply, each with its `group/reference`, written as instructions for the rest of the session ("Bound SQL values; sort columns come from fixed maps. `backend/database`"). It is not a summary of the work.

## Pre-merge checklist

- [ ] Every checklist row ends done, fixed now, not applicable or needs user, with evidence.
- [ ] Everything was re-derived from disk, and every rule and reference in scope was re-read in full.
- [ ] Housekeeping fixes are in; code fixes are small and local to the change, or listed with `file:line` and a command.
- [ ] Security-sensitive fixes are listed for `/fix`, never fixed here.
- [ ] With `--check`, nothing was written; no new files in `.agents/`; no managed block was edited.
- [ ] Nothing was committed or pushed, and the report ends with a Rules in force block of at most about 12 lines.
