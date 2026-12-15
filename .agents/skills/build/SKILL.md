---
name: build
description: Run when the user says "build this plan" or a confirmed plan is ready. Covers builder, diff check, blind security review, fixes, docs, checks, the phase's Goals and the findings file.
argument-hint: "[plan or phase name, number or path]"
disable-model-invocation: true
---

# Build

Stages 5–10 of the pipeline in `plan`, plus the report in stage 12. The orchestrator is the main session. It owns the user conversation, the diff check, the Goals, decisions taken without the user, edits to the agent guide, merges and the `read/` folder. It delegates building, reviewing, docs and commits to roles, and it never delegates judging whether the result is right.

`$ARGUMENTS` may give the plan, a phase, or a path (an audit's `plan/README.md`, for example).

## When to use

- "Build this plan", or a plan's decisions are confirmed and it is next in the queue.
- Building one phase of a plan, or a batch of the user's notes.
- Briefing a builder, a security reviewer or a docs updater.
- Writing or completing a plan's findings file.

## References

| Reference | Read when |
| --- | --- |
| [references/build-report.md](references/build-report.md) | Writing or updating a plan's findings file (its fixed sections, the Goals evidence and the severity table) |
| [references/roles/builder.md](references/roles/builder.md) | Briefing the builder, or sending it a fix round |
| [references/roles/security-reviewer.md](references/roles/security-reviewer.md) | Briefing the blind security reviewer |
| [references/roles/docs-updater.md](references/roles/docs-updater.md) | Briefing the docs updater |

## 1. The build loop

The orchestrator is the main session. It owns the user conversation, the diff check, the Goals, decisions taken without the user, edits to the agent guide, merges and the `read/` folder. It delegates building, reviewing, docs and commits to roles, and it never delegates judging whether the result is right.

1. **The builder implements** one phase (or a notes batch) in its line's worktree. It reads the agent guide, the plan's README, its phase file and every doc it touches, in full, and delivers code, tests, docs, screenshots and a draft findings file. Brief: [roles/builder.md](references/roles/builder.md).
2. **The orchestrator reads the diff, not the summary.** It checks the diff against the plan's phase MVP and Decisions, the naming doc and the docs, and runs focused checks. A builder summary that says "all tests pass" is a claim. The diff and a test run are evidence. Mismatches go back to the builder.
3. **A security reviewer sees only the diff and the plan.** **NEVER** give it the builder's summary, the builder's account in the findings file, or your own opinion of the code. A summary frames the review: the reviewer checks the claims it lists and misses what it left out. The reviewer probes with throwaway out-of-tree tests and reports "confirmed sound", plus a severity table. Brief: [roles/security-reviewer.md](references/roles/security-reviewer.md).
4. **Fixes.** The reviewer's table goes **verbatim** to the same builder (continued, so it keeps its context), with your call on each row: fix, accept with a reason, or ask the user. Every High and Medium is fixed before the commit, unless the user accepts it. Each fix gets a test that replays the attack.
   - **A fix that adds new security logic gets a second blind review** of the fix alone. Fixes are written fast. In one real run, a second review found a High-severity bypass that the fix had introduced.
5. **Full checks, one heavy run at a time:** check, test, build and e2e. Never two heavy runs on one line. Across parallel lines, stay within the machine's budget. Record exact counts, and name flakes ("341, after one flaky run of an untouched test that passed alone 3 of 3 times"). Etiquette for heavy runs: `codebase/agent-etiquette`.
6. **The orchestrator runs the phase's Goals itself**, and after the last phase the README's Goals too. Every item in the phase file's `## Goals`, against the real thing (the real install, the real app, its real database and config), not a dev shortcut. It ticks each item in the phase file and records the evidence in the findings file's Goals section: the command, its result, the count or the screenshot. A Goal it can't check where the build runs (a fresh VM, real DNS, a paid account) stays unticked, and goes to `read/questions.md` and "For you to decide" with exactly what to run.
   - **A phase is implemented only when every Goal is ticked or the user waived it.** A waiver is written in the phase's As built with its reason.
   - **NEVER tick a Goal on the builder's say-so**, or from a test that proves a different thing. The Goal asks what a user or client sees.
7. **The docs updater** makes every affected doc true and closes the phase (its Status, As built and Goals already ticked), or the plan after its last phase (README Goals, As built, `git mv`). Brief: [roles/docs-updater.md](references/roles/docs-updater.md).
8. **One commit per phase**, packed securely. Brief and packing rules: `ship`.
9. **Report.** Complete the findings file, then update `read/progress.md` and `read/questions.md` (`overnight`).

- **MUST** brief every sub-agent with the files to read, the line's facts (worktree, database, migration range, ports) and what to return. A sub-agent knows only its brief.
- **NEVER** let one agent both build and security-review the same change.
- **Prefer** continuing the same builder for fixes, and a fresh reviewer for each review.
- **The plan is implemented when every phase is, and the README's Goals pass.** Run those the same way after the last phase, then close the plan.

## 2. Confirm before build

- **Confirm before build is the default.** Code is not written until the user has confirmed the Decisions. Before a phase is built, the README's `## Decisions that span every phase` and that phase's `## Decisions` are confirmed and dated; later phases' Decisions can be confirmed later.
- An unattended run that takes the recommendations as accepted is auto mode, owned by `overnight`.

## 3. The findings file per plan

- Every plan built by agents gets `findings.md` in its folder, with one `## Phase NN` section per phase: [references/build-report.md](references/build-report.md). An audit's plan folder keeps its findings at the audit root as `FINDINGS.md`, with `screenshots/` beside it.
- **Fixed sections, in order** (empty ones left out, apart from Checks, Goals and Security review):
  - What shipped (with a commit table);
  - Where the build differs from the plan (recorded in the plan too);
  - Decisions made while building;
  - Stronger than the plan asked;
  - For you to decide;
  - Fixed without asking;
  - What you must configure;
  - Risks that remain;
  - For later plans;
  - Environment notes;
  - Checks (exact counts);
  - Goals (every item, ticked, with its evidence);
  - Security review.
- **A phase's Goals carry the evidence that it is done:** each item copied from the phase file, ticked or left unticked, with the command, its result, the count or the screenshot link. The same evidence is what makes the plan closed at the end.
- **The Security review is the reviewer's output:**
  - "confirmed sound" (what was probed, and how);
  - the table **`#` · Severity (High / Medium / Low / Nit, with qualifiers like "(likely)" or "(older)") · Finding (attack plus evidence) · Resolution**;
  - Fix results, with commits and replayed attacks.
- The builder's own security claims stay in a section labelled as the builder's account. They are never mixed with the review.

## 4. Screenshot evidence

- **Every visible change gets screenshots,** saved to `.agents/plans/features/<plan>/screenshots/` (or the audit's `screenshots/`) and linked from the findings ("What shipped", the Goals or the per-note table) and from `progress.md`.
- **Descriptive file names** that say the screen, state, theme and device: `suspend-dialog.png`, `events-charts-badges-dark.png`, `ips-phone.png`. Prefix them with the note's number in a notes batch: `3-didnt-receive-dialog-phone.png`.
- **Capture light and dark, desktop and phone** for new screens and dialogs, plus the important states (empty, error, cancelled, the "before" when the note was about a defect).
- Let the e2e specs copy their review screenshots to a folder given by an env var (for example, `E2E_SCREENSHOTS`). How to capture them is in `testing/strategy`.
- **NEVER capture a real secret or personal data.** Use seeded data, and keep one-time values masked (`frontend/ui-secrets`). The committer checks screenshots before staging them.

## 5. Agent roles

| Role | Gets | Produces | Never |
| --- | --- | --- | --- |
| Planner (`plan`) | the user's words, the index, the docs | plan folder, index row, questions | writes production code; marks decisions confirmed; edits the notes |
| [Builder](references/roles/builder.md) | the confirmed plan and phase, the docs, the line's facts | code, tests, docs, screenshots, draft findings | changes a decision silently; builds unapproved scope; loosens checks; ticks a Goal; pushes |
| Orchestrator (main session) | everything | diff check, Goals evidence, decisions without the user, merges, `read/` | delegates judging the result; lets a builder review itself or tick its own Goals |
| [Security reviewer](references/roles/security-reviewer.md) | **the diff and the plan only** | confirmed-sound list, severity table | sees the builder's summary; edits code; leaves probes; probes production |
| [Docs updater](references/roles/docs-updater.md) | the final diff, plan, findings | true docs, closed phase or plan, fixed links | changes code; documents unbuilt behaviour; rewrites history |
| Committer (`ship`) | the phase's files, check results, push authorisation | one commit per phase; PR when authorised | `git add -A`; commits secrets or others' files; pushes without authorisation; `--no-verify` |

The role files can also be saved as sub-agent definitions (for example `.claude/agents/<role>.md`, or your tool's equivalent), with the "Must never" list as the agent's standing instructions.

## Pre-merge checklist

- [ ] The builder built the phase's MVP and the approved Optional items only. Every deviation is in As built and the findings.
- [ ] The orchestrator read the diff and ran the checks itself.
- [ ] The orchestrator ran every Goal of the phase against the real thing, ticked each in the phase file, and recorded the evidence in the findings. Each unticked Goal is in `read/questions.md` with what to run.
- [ ] A security reviewer that never saw the builder's summary reviewed the diff and the plan. Every High and Medium is fixed or accepted by the user, and new security logic in a fix was reviewed again.
- [ ] Full checks passed with exact counts, one heavy run at a time.
- [ ] Docs are true, and the link check passes. The phase is closed (Status, As built, Goals), or the plan is (README Goals, As built, index row, `git mv`, links).
- [ ] The findings file is complete: Checks, Goals, the Security review table, What you must configure, For later plans.
- [ ] Screenshots are saved and linked, with no secrets in them.
