---
name: audit
description: Run when the user asks to audit the app against the installed skills, or a recent change before /ship. Covers verified issues, coverage, a phased plan, --changes and --fix.
argument-hint: "[--fix] [--changes [base]] [area or skill name]"
disable-model-invocation: true
---

# Audit

Checks an existing codebase against the skills its `.ai/rules/` route to, hunts for the bugs no checklist names, writes each verified gap up as an issue, and turns the issues into a phased plan that `build` can work through. Installing the skills changes how agents write new code; it doesn't fix the code already there. An audit finds that code, and a later audit finds where the project has drifted.

`$ARGUMENTS`:
- **Empty:** audit the whole project, then stop at the plan.
- **An area** (a rule file, e.g. `http`) or **a skill** (e.g. `accounts/enumeration`, meaning every area whose rule names it): audit only that.
- **`--fix`**, alone or before a scope (`/audit --fix`, `/audit --fix http`): audit, accept every recommendation, and build the plan unattended (section 4). Only the exact flag `--fix` switches this on; an area or skill name never does.
- **`--changes [base]`**, alone or with `--fix` (`/audit --changes`, `/audit --fix --changes`, `/audit --changes main`): audit only what changed since `base` (section 5) instead of the whole project or one area. Without a ref, `base` is everything not yet on the default branch; `--changes HEAD` is uncommitted work only.

## When to use

- The skills and rules were just installed in an existing app.
- Checking for drift: before a release, after a large merge, or every few weeks. One pass never finds everything; repeat audits find more.
- One area or one skill after it changed (`/audit http`, `/audit accessibility`).
- A quick pass over one recent change: before `/ship`, after a chat-driven change, or around `/ui-verify` (`/audit --changes`).

## References

| File | Read when |
| --- | --- |
| [references/audit-report.md](references/audit-report.md) | Writing the audit's README (whole, area or `--changes`), an issue file, the coverage table or the drift section, or briefing a reviewer or verifier |
| [references/hunts.md](references/hunts.md) | Step 5: the sweeps and hunts that go beyond the skills' checklists |

## 1. Rules

1. **The audit itself is read-only.** NEVER edit code, tests, docs or rules while auditing. Fixing happens afterwards, through `build` (or directly with `--fix --changes`), and only with `--fix` or the user's go-ahead.
2. **Run code only where it's safe.** You may run the project's own checks once (`codebase/agent-etiquette` for heavy runs) and small probes in a temp folder outside the repo, against local instances with dummy data. NEVER touch a deployed system, a shared service, real credentials or production data, and stop at the smallest effect that settles the question. If a question can't be settled safely, the lead is **needs validation**.
3. **Every lead ends in one of three outcomes:**
   - **Confirmed**: the code path is traced end to end with `file:line` evidence, and nothing visible prevents it. Only confirmed issues get a severity.
   - **Needs validation**: the trace is real but one decisive fact is out of reach (a proxy, header, cloud or identity setting not in the repo; a behaviour you couldn't run safely). It names that exact fact and a safe check the owner can do. It has no severity and is never a parking place for a hunch.
   - **Rejected**: the code or a visible control disproves it. Listed in the README with the reason, so the next audit doesn't raise it again.
4. **A skill deviation is not automatically a vulnerability.** A security issue names who the attacker is, what they send or do, the control that should stop them, what they get past, and who or what is affected. Without that chain, a deviation is a consistency issue (Low). If another layer already prevents the attack, a missing second layer is hardening (Low), and the issue names the layer that holds.
5. **Don't guess about deployment.** Proxy behaviour, headers set outside the app, cloud policy and identity settings are real controls. If one is decisive and not in the repo, don't assume it's present or absent: needs validation.
6. **The project's own conventions win.** Text below a rule's managed block, decisions in its docs and plans, and `AGENTS.md` outside the managed block are not issues when the code follows them. The exception is a convention that weakens a security rule: report it as **Your call**, never accept it silently.
7. **Group repeats; don't pad.** Fourteen handlers concatenating SQL is one issue with a count and three examples. A checklist item that can't apply is not applicable. A clean area has zero issues; never invent Lows to fill it.
8. **Recommend the smallest effective fix:** the invariant the code must enforce, the last point where it can be enforced with full context, and the regression test that proves it.

## 2. Where audits are saved

Each audit is one folder: `.agents/audits/<YYYY-MM-DD>/` (`-2`, `-3` for a second run the same day), holding `README.md`, `issues/<nn>-<slug>.md` (one file per confirmed or needs-validation issue) and a phased fix plan in `plan/README.md` with `plan/phases/NN-<slug>.md`. A `--changes` audit writes `.agents/audits/<YYYY-MM-DD>-changes/` (`-changes-2`, `-changes-3` for repeats) with `README.md` and `issues/`, and no plan. Everything an audit writes, including what `--fix` writes while building, stays in that folder. Format: [references/audit-report.md](references/audit-report.md).

Issue files describe exploitable bugs in detail. If `.agents/audits/` isn't gitignored, say so in the report and recommend ignoring it in a public repository; don't change `.gitignore` yourself.

## 3. Steps

1. **Scope.** Read `.ai/rules/index.md`. If it's missing, stop and ask the user to run `map`: the audit needs its area map. Narrow to the area or skill in `$ARGUMENTS`, if any. A scoped audit says it is partial.
2. **Previous audit.** Read the newest audit folder, if any, and match its issues by **fingerprint**, not number:
   - A confirmed issue whose code is unchanged carries forward (and is re-verified in step 7); if its code changed, check it again from scratch.
   - Its needs-validation issues and any deferred coverage are current work, not covered.
   - A rejected lead suppresses only that exact claim on unchanged code.
3. **Map.** List the entry points (routes, pages, jobs, webhooks, uploads, CLI commands, AI tools), who can reach each (signed out, member, admin, another service) and the control that guards it. Seed the **coverage table**: one row per area × reference, plus one per hunt in step 5. Every row ends as checked, issue, blocked, deferred or not applicable; none may be silently skipped.
4. **Each area.** Read the rule file (both parts), load every skill and reference it names, then read the area's code. Check it against each reference's numbered rules and its **Pre-merge checklist**. On a large project, give each area to a read-only reviewer in parallel, briefed as in the reference, told to report rather than fix.
5. **Hunts.** Run the sweeps in [references/hunts.md](references/hunts.md): the obvious-things sweep always; business logic, feature abuse, chained weaknesses and the wildcard on a whole-project audit, or where they touch the scope.
6. **Across the project.** Check:
   - The Always list in `AGENTS.md`'s managed block, across every area.
   - Rules coverage: run `map --check`'s checks and report what they find as issues against the rules; the fix is running `map`.
   - Internal docs against the code (`codebase/docs`), and public docs against what users can do (`codebase/public-docs`), if the project has them.
   - Tests for the security boundaries the code has (`testing/security-tests`): a lock, quota or limit without its test is an issue.
7. **Verify.** Give every Critical, High and Medium lead to a fresh reviewer that didn't find it, with only the claim, its evidence and the files, told to **try to disprove it** and return confirmed, needs validation or rejected. It never sees the finder's reasoning, the same rule as `build`'s blind review. Without sub-agents, re-read each one yourself, adversarially, and mark it "self-verified".
8. **Coverage critic** (whole-project audits). One fresh read-only reviewer gets the map and the coverage table and looks only for gaps: entry points nobody checked, sibling paths to the same effect, a skill an area needs but its rule doesn't name. Check what it finds; record anything left as deferred.
9. **Write** the issue files (numbered across the audit, each with its fingerprint) and the audit's `README.md`.
10. **Write the plan** as `plan/README.md` plus `plan/phases/NN-<slug>.md` in the audit folder, with the `plan` templates. It needs no plans-index row; `/build <path to plan/README.md>` builds it, and its findings and screenshots go at the audit folder's root (`FINDINGS.md`, `screenshots/`):
    - **Skills:** every skill an issue names.
    - **Phases**, each one reviewable commit, in this order: Critical and High; Medium security; Medium correctness and data; UI, copy and accessibility; tests, docs and rules coverage (that phase tells the user to run `map`, never edits globs). Split a phase that would touch more than one area heavily. Each phase links its issue files.
    - **Goals per phase**, in the `plan` format: for each fixed issue, its reproduction no longer works and its replay test passes; plus the checks that the phase's UI, docs or rules coverage landed. They cover every issue in the phase, and the plan's own Goals check the audit's scope end to end.
    - **Checks for you:** each needs-validation issue's check, so the owner can settle it. These are not Goals: the audit can't run them.
    - **Decisions:** every Your call, with your recommendation (fix it, or accept the deviation and record it).
11. **Report** to the user: counts by severity, the five issues that matter most, what drifted since the last audit, what the coverage table left deferred or blocked, the checks and Decisions waiting for them, and the audit and plan folders. Without `--fix`, stop here.

When the user accepts a deviation, record it below the managed block of the matching rule, with the date and reason ("Accepted 2026-12-02: list endpoints return bare arrays; the mobile app depends on it"), and set that issue's status to `accepted`. Later audits skip it.

## 4. `--fix`: build it unattended

`--fix` is the user's explicit instruction to run this audit's plan in auto mode with every recommendation accepted. Nothing else is authorised.

1. Record the user's words and the date at the top of `read/questions.md` in the audit folder (`overnight`'s format).
2. Confirm every Decision as recommended, including each Your call. An accepted deviation is recorded in its rule as above.
3. Build the plan phase by phase with `build`'s loop, including the blind security review and the phase's Goals, run by you against the local app and recorded in `FINDINGS.md`. A Goal you can't check goes to `read/questions.md` with the exact command. Commit each phase per `ship`. With `--changes`, see section 5: the fixes stay in the working tree and nothing is committed. **Never push**, open a PR, deploy, delete data, run a destructive migration on a database that holds data that matters, or loosen a check: `overnight`'s limits apply in full.
4. Fix confirmed issues only. Needs-validation issues stay open with their check in `read/questions.md`. An issue that can't be fixed safely without the user (a breaking API change for existing clients, a data migration) gets the safest reversible default or is left `open`, and goes in `read/questions.md`. Set each fixed issue's status to `fixed` with the commit.
5. Re-audit the scope once at the end and report what's fixed, what's still open, and the questions waiting in the audit folder's `read/questions.md`.

## 5. `--changes [base]`: audit the change

A quick pass over what one change touched, not the project. Run it before `/ship`, after a chat-driven change or around `/ui-verify`. It keeps section 1's rules, the three outcomes, the severity table, grouping repeats and the blind verify; it drops previous-audit matching, the coverage critic and the plan folder.

1. **Base.** With no ref, everything not yet on the default branch: the merge base of `HEAD` and the default branch's upstream (`git symbolic-ref refs/remotes/origin/HEAD`; falling back to `origin/main`, `origin/master`, then local `main` or `master`), plus uncommitted and untracked non-ignored files. `--changes HEAD` is uncommitted work only; any other ref is the base. Resolve it to a commit and keep its SHA for the README. If no default branch resolves, stop and ask for a base.
2. **Files.** Collect the changed paths: `git diff --name-only <base>...HEAD` plus `git status --porcelain` for staged, unstaged and untracked non-ignored files. A deletion is part of the change: read what it removed. With no changed files, say so and stop.
3. **Areas.** Map the files through `.ai/rules/index.md` and load only those areas' rule files, skills and references. A changed file no glob covers is a Low (fix: run `map`), but don't check the rest of the map.
4. **Read the change and one hop.** Read the diff, then the direct callers and callees of the changed code and the entry points that expose it. A finding must involve the changed lines or what they newly expose. A pre-existing problem seen nearby goes in **Seen outside the change** as a lead for a full audit, never as an issue.
5. **Check.** Check the change against each loaded reference's numbered rules and **Pre-merge checklist** and the Always list, and run the obvious-things sweep from [references/hunts.md](references/hunts.md) over the change. Run `map --check`'s checks only for folders the change added or moved.
6. **Verify.** Give every Critical, High and Medium lead the blind verify of section 3's step 7, or mark it self-verified.
7. **Write** to `.agents/audits/<YYYY-MM-DD>-changes/` (`-changes-2`… for repeats) in [references/audit-report.md](references/audit-report.md)'s formats: `README.md`, `issues/`, no plan folder. The README states the base, its SHA and the file count, covers only the touched areas, and lists the leads outside the change.
8. **Report** the issues by severity, each with `file:line` and the recommended fix, then the leads outside the change, then suggest `/audit --fix --changes` or fixing and re-running.

**`--fix --changes`.** The limits in section 4 apply. There is no plan: fix the confirmed issues in the working tree and commit nothing, because the change isn't shipped yet; each fix carries a regression test. A fix that adds security logic gets a blind review of the fix alone, briefed as `build`'s security reviewer role and told only the diff. Re-check the scope once, then report what's fixed and what's still open. Never push, deploy or loosen a check.

## 6. Severity

Confirmed issues only. Rate likelihood and impact from what the evidence shows; the overall severity never exceeds the demonstrated impact. If you can't state the concrete damage, it is lower than it feels.

| Severity | Meaning |
| --- | --- |
| **Critical** | A signed-out attacker runs code, reads or writes the whole data store, or takes over any account |
| **High** | An explicit control is fully defeated with real consequences: an authentication or authorisation bypass, reading or writing another tenant's data, stored script running for other users, secrets in logs or the repo, or data loss |
| **Medium** | A real boundary is weakened but not fully defeated (narrow reach, uncommon preconditions), a skill's core goal is unmet (a mutation without a permission, a signed-out flow that reveals accounts), or a bug users will hit |
| Low | Hardening where another layer holds, an inconsistency with the skills (status codes, error shape, naming), a missing test, docs drift, a folder no rule covers |
| Nit | Wording and harmless edge cases. One grouped issue |

High or Medium: does the result fully defeat a control for an action with real consequences, or only weaken it?

## Pre-merge checklist

- [ ] The audit changed nothing outside its folder in `.agents/audits/` (`git status`).
- [ ] Every Critical, High and Medium was verified by a reviewer that didn't find it, or marked self-verified.
- [ ] Every confirmed security issue names the attacker, the control and what's affected; deviations without that chain are Low.
- [ ] Every needs-validation issue names the exact missing fact and a safe check, and has no severity.
- [ ] Every coverage row is checked, issue, blocked, deferred or not applicable; a partial audit says so.
- [ ] With `--changes`: every finding involves the changed lines or what they expose, nearby pre-existing problems are under "Seen outside the change", and the README names the base, its SHA and the file count.
- [ ] The project's own conventions and accepted deviations produced no issues.
- [ ] The plan folder's phases cover every confirmed issue except Nits, every needs-validation issue is under Checks for you, and every Your call is a Decision.
- [ ] Every phase ends in **Goals** that prove its issues' reproductions no longer work and their replay tests pass; a Goal the build couldn't check is in `read/questions.md`.
- [ ] With `--fix` on a plan: nothing pushed, every phase committed separately, every issue's status current.
- [ ] With `--fix --changes`: nothing committed, pushed or deployed, every fix has a regression test, and new security logic in a fix had a blind review of the fix.
