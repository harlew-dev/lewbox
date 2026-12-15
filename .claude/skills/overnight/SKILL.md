---
name: overnight
description: Run when the user says to build everything overnight or run plans in parallel. Covers recorded defaults for open decisions, the read/ hand-off and per-worktree parallel plans.
argument-hint: "[plan names or scope]"
disable-model-invocation: true
---

# Overnight

Stages 4 and 5–12 of the pipeline in `plan`, run unattended across plans and parallel lines. It runs `build`'s loop for each plan, records every default instead of asking, and leaves the `read/` folder as the user's hand-off. Commit is `ship`, and auto mode never authorises a push.

`$ARGUMENTS` may name the plans, the queue or the scope.

## When to use

- The user says "build every open plan while I sleep", "auto mode", or "recommendations accepted".
- Running more than one plan at a time, each in its own worktree.
- Starting or updating a run the user won't watch.

## References

| Reference | Read when |
| --- | --- |
| [references/read-folder.md](references/read-folder.md) | Starting a run the user won't watch, and whenever its state changes |
| [references/parallel-worktrees.md](references/parallel-worktrees.md) | Running more than one plan at a time, or giving a builder its own checkout |

## 5. Auto mode ("build everything overnight")

- **Switch to auto mode only when the user explicitly says so** ("build every open plan while I sleep, recommendations accepted"). **Record their words, with the date,** at the top of `read/questions.md`. Confirm before build is the default in `build`.
- **MUST, before any building in auto mode:**
  - every open question in every plan in scope has a **recorded default**, which is the plan's recommendation;
  - each Decisions heading reads `(confirmed <date>, as recommended)`;
  - each plan's Status and index row say so.
  
  A question with no default would block the run, or get answered by whichever agent hits it first.
- **A question that comes up during the build** gets the safest reversible default. It is built that way, and recorded at once in the findings ("For you to decide") and in `questions.md` (Question · Default now · Details). **Nothing blocks.**
- **Auto mode does not authorise:** pushing, PRs, merging into the default branch, deploying, sending anything outward, deleting branches or data, loosening a check, or adding an exception. Each needs its own explicit instruction (`codebase/agent-etiquette`). A new dependency is allowed only if the plan's confirmed recommendation includes it, and it is flagged in `questions.md`.
- **Pauses** (usage limits, crashes) are recorded in `progress.md` with times. Resumed agents continue from `read/` and the findings, so keep those current, not written at the end.
- **When the user returns,** point them to `read/questions.md` ("Start here").

## 7. The `read/` folder: the hand-off to the user

Three files, kept current **during** the run: [references/read-folder.md](references/read-folder.md).
- **`questions.md`, "Start here":** a numbered table (Question · Default now · Details link), "recommendations taken as accepted" with the user's instruction quoted, and "Fixed or decided without you (tell me if you disagree)". Things the user must configure go first.
- **`progress.md`:**
  - how each piece was built;
  - shipped plans (commit · checks · findings);
  - in progress, by phase;
  - pauses;
  - the parallel lines;
  - what's next, and what's not started.
  
  Also what's pushed (normally "nothing").
- **`discoveries.md`:** findings that belong to no single plan, split into "In the code" and "On this machine".

## 8. Parallel worktrees

Details: [references/parallel-worktrees.md](references/parallel-worktrees.md).
- **Parallelise by what plans touch, not by their size.** Plans that share files, tables or shared components go on one line, in order. A plan that would collide is deferred or cancelled explicitly, and the reason is recorded.
- **Each line gets its own:**
  - a sibling worktree and branch (`../app-ui`, `run/ui`);
  - **its own dev database** (`app_ui`);
  - **its own reserved migration-number range** (main 020–049, ui 050–059, events 060–069);
  - its own ports, dependencies and build output.
- **A shared heavy-run budget across all lines.** One orchestrator owns every line and the single `read/` folder.
- **Merge the integration branch into the line, run the full checks there, then merge back.** Re-run the link and convention checks after every merge. Leave worktrees and branches until the user says to remove them.

## Pre-merge checklist

- [ ] `read/questions.md` and `read/progress.md` are current, and progress says what's pushed.
- [ ] Parallel lines: own database, own migration range, the integration branch merged in and checked before merging back.
