---
name: fix
description: Run when the user reports one bug to fix, or names an audit issue file. Covers the failing repro, root cause, smallest fix, sibling sweep and regression test.
argument-hint: "<bug description, or an audit issue file path>"
disable-model-invocation: true
---

# Fix

One bug, end to end: reproduce it, find the cause, fix the cause, and prove it with a test that fails before the fix and passes after. It is not a feature and not a plan's phase; a bug whose fix is a new table, a new endpoint family or a design decision goes through `plan`, and this command stops and says so.

`$ARGUMENTS`:
- **A bug description:** the symptom, with the steps or URL the user gave.
- **An audit issue file** (`.agents/audits/<date>/issues/<nn>-<slug>.md`): its evidence is the starting repro, and its status is updated at the end.
- **Empty:** ask for the bug and how it shows. Do not go looking for something to fix.

## When to use

- The user reports one bug, or hands over one found while auditing or building.
- An audit issue file's fix is wanted on its own, outside `/audit --fix`.
- Not for: a feature, a plan's phase, a live security incident (`incident`), or a bug whose fix needs a decision the user owns (stop and propose `plan`).

## 1. Rules

1. **Reproduce before touching anything.** A failing test at the lowest tier that shows the bug (`testing/strategy`: unit for pure logic, integration when the path needs the router, middleware or DB, frontend unit for a component, e2e only when no lower tier shows it). When no test can show it (a proxy, a third party, deployment, a purely visual defect), write exact repro steps and the reason instead.
2. **Find the root cause, not where it surfaced.** Trace the path to the invariant that failed: the missing check, the wrong branch, the unbound value. Fixing the line that crashed while the cause is upstream hides the symptom and leaves the cause in place.
3. **Make the smallest fix.** No refactor, rename, dependency, reformat or drive-by cleanup in the same change. Someone reads this diff to decide whether to backport it.
4. **Sweep the siblings.** Grep for the same cause across the code (the same query, check, branch, cast or copy). Fix the small repeats in this change, each with its own repro. List the rest with `file:line` and a suggested fix; never leave a silent repeat behind.
5. **The regression test fails before the fix and passes after.** Name it in the report. Never skip, loosen, retry or `.only` a test to make it pass. If an existing test asserted the bug, stop and ask which behaviour is right.
6. **Update the docs the fix made untrue**, in the same change (`codebase/docs`). When the code and a doc disagree, stop and ask rather than picking a side.
7. **NEVER commit, push, deploy or change git state.** Report and stop; `ship` commits.
8. **NEVER expand scope.** Stop and propose `plan` with the question when the fix needs a new table, a new endpoint family, a dependency, a design decision, or a change users would notice beyond the bug.
9. **A security fix gets a blind review.** If the bug touches sign-in, permissions, tokens, limits, secrets or tenant scoping, get a blind security review of the diff using `build`'s security reviewer role: the reviewer sees the diff and the repro, never your account of the cause or your opinion of the fix.
10. **One bug per run.** A second bug found on the way is fixed only when it shares this root cause; otherwise it is listed under siblings or reported, not fixed here.

## 2. Steps

1. **Load the rules.** Read `.ai/rules/index.md`, open every rule whose globs cover the files in scope, and load everything those rules name. Then read the docs for each area touched, in full.
2. **Establish the repro.** For an audit issue file, start from its evidence and `file:line`, then confirm it still reproduces on the current tree. Write the failing test at the lowest tier that shows it, run it, and quote the failure.
3. **Name the cause.** Trace the data and control flow to the invariant that fails, and state it in one sentence before editing: "X returns/stores/sends Y because Z never ran".
4. **Fix and sweep.** Make the smallest change, then grep the siblings of the same cause (rule 4).
5. **Prove it.** The new test fails on the old code and passes on the fix; walk the user's original repro again. Check the fix changes nothing outside the bug.
6. **Checks.** Run the project's format, lint, type and test commands as it defines them (`codebase/dev-loop`; `codebase/agent-etiquette` before a heavy run). Report exact counts, and name any failure with your evidence that it is unrelated.
7. **Docs and review.** Update the docs the fix made untrue; run the blind review when the bug is security-sensitive (rule 9). For an audit issue file, set its status to `fixed` and name the regression test.
8. **Report** the cause, the fix, the regression test, the siblings found (fixed or listed), the check results with exact counts, and the skills and references loaded. Then suggest `/audit --changes` and `/ship`.

## Pre-merge checklist

- [ ] The repro failed before the fix and the regression test passes after it.
- [ ] The cause is named, and the fix is the smallest change that addresses it.
- [ ] Sibling code with the same cause is fixed here or listed with `file:line`.
- [ ] Docs the fix made untrue are updated; checks pass with exact counts, and no test was loosened or skipped.
- [ ] Security-sensitive fixes have a blind review of the diff.
- [ ] An audit issue file's status is `fixed` with its regression test named; nothing was committed or pushed.
