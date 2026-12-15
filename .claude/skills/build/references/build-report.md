# The findings file (a plan's build report)

Read when writing or updating the findings for a plan, a phase, or a batch of the user's notes.

Every plan built by agents gets `findings.md` in its plan folder, `.agents/plans/features/<plan>/findings.md`, beside the `README.md`, `phases/`, `screenshots/` and `read/` (`plan`). It is the plan's build report: what shipped, where the build differs, what the user must decide or configure, the Goals evidence, and the independent security review. The plan says what was intended. The findings file says what happened.

An audit's plan folder keeps its findings at the audit root as `FINDINGS.md`, with `screenshots/` beside it. The sections are the same, and the header links `plan/README.md`.

**Why a separate file and not just the plan:** the plan stays readable as a design. The findings file can be long, with commit tables, severity tables and exact check counts, and it keeps the reviewer's words apart from the builder's.

## Who writes what

| Section | Written by |
| --- | --- |
| Header, What shipped, Where the build differs, Decisions made while building, Stronger than the plan asked, Fixed without asking, What you must configure, Risks that remain, For later plans, Environment notes | Builder drafts, orchestrator checks against the diff |
| For you to decide | Orchestrator (also copied to `read/questions.md`) |
| Checks | Orchestrator, from runs it watched itself |
| Goals | Orchestrator, from checks it ran against the real thing |
| Security review | Pasted from the security reviewer's output, unedited apart from the Resolution column and Fix results |

A section with nothing in it is **left out**, unlike the plan, where every section is kept. "Checks", "Goals" and "Security review" are never left out.

## Sections, in order

```markdown
# Findings: <plan id>, <plan title>

Plan: [README.md](README.md). Built on the <line> worktree (`../app-<line>`, branch `run/<line>`)
[, with every recommendation in its Decisions table taken as accepted]. Screenshots are in [screenshots/](screenshots/).

## What shipped

A summary list or table of the user-visible result, then the commits:

| Commit | What |
| --- | --- |
| `<short-sha>` | Migrations `<n>` and `<n+1>`, factories, store, events |
| `<short-sha>` | The API and its enforcement |
| `<short-sha>` | Web: dialogs and the new page |
| `<short-sha>` | Docs; the plan implemented and moved |

Screenshot links, each described: [the dialog](screenshots/<dialog>.png), [on a phone](screenshots/<phone>.png).

## Where the build differs from the plan (recorded in the plan)

Every deviation, each with its reason. Each one is also in the plan's As built.

## Decisions made while building (worth your review)

Choices the plan didn't settle, which the orchestrator or builder made. Each with the alternative.

## Stronger than the plan asked

Extra protections added, so the user knows they exist and why. For example, "suspension also blocks new sessions, under the same row lock".

## For you to decide

Numbered. Each has the question, the default in place now, and the recommendation with its reason.

## Fixed without asking

Small defects found and fixed along the way. Each with what it was and the commit.

## What you must configure

Anything that changes deployment, in bold. For example, "**Production refuses to start unless `<CONFIG_VAR>` is set.** Add it before deploying."

## Risks that remain (accepted by the plan, or noted)

Known weaknesses that weren't fixed, each with why that's acceptable.

## For later plans

What the next builder must know: renamed APIs ("`paths.admin` is now `adminPaths`"), open questions handed on, and constraints.
Also correct the later plans' text if it uses the old names.

## Environment notes

Anything about this machine that affected the build (a missing browser path, a port held by another process).
Copy anything that isn't specific to this plan into `read/discoveries.md`.

## Checks

Exact commands and exact results, never "all green":
- `check`;
- `test`: `<n>` backend packages, `<n>` frontend tests;
- `build`;
- e2e: `<n>` of `<n>`.
Flakes are named: which test flaked, how often, and that it passed alone afterwards (for example, one flaky run of an untouched test that passed alone 3 of 3 times).

## Goals

The phase file's `## Goals`, copied item by item, each ticked with the evidence that it passes:

| # | Goal | Check | Result |
| --- | --- | --- | --- |
| 1 | <the Goal, as written in the phase file> | `<command>` / <the behaviour checked> | <result, count or screenshot link> |

- **The orchestrator runs each one against the real thing**, not a dev shortcut, and pastes the command and its result.
- **An unticked Goal stays in the table**, with what is still needed. It is also in "For you to decide" and `read/questions.md`, with the exact command for the user.
- **A waived Goal** says so, with the date, the user's words and the reason. The phase's As built repeats it.
- The plan's own Goals are recorded the same way after the last phase.

## Security review

(the reviewer's output: see below)
```

**Phased plans** repeat the per-build sections under `## Phase 01`, `## Phase 02` and so on (`### What shipped`, `### Where the build differs`, `### Goals`, `### Security review`). A phase's review fixes get their own heading: `## Phase 01 fixes (\`<short-sha>\`..\`<short-sha>\`)`. A phase that leaves a Goal unticked says why there.

**Builds from the user's notes** (a batch of small items, not a plan) use a per-note table instead of What shipped:

```markdown
## Per note

| Note | Commit | What changed | Screenshot |
| --- | --- | --- | --- |
| "Forgot password" under the password input | `<short-sha>` | It's now the field's description, 12px below the input | [<the page>](screenshots/<page>.png) |
```

They add two sections (`triage`):
- **Where a note was adapted to a written rule**: the note, the rule, and what was built instead.
- **Corrected after your notes were misread**: what the builder first understood, what was done, and "tell me if you only wanted X".

**The builder's own account of security** may appear as its own section, but it must be labelled: `## How the security points are met (the builder's account; the independent review follows)`. The two must never be mixed.

## The Security review section

The reviewer's output has three parts, in this order.

**1. Confirmed sound.** A short list of what the reviewer probed and found correct, with how it checked:

> It probed `/files/` with an out-of-tree router test and found the refusals byte-identical to `GET /nowhere`: no pass, a bad pass, an unknown file, a directory, HEAD, and Range without a pass.

This is just as important as the findings. It tells the user (and a later reviewer) which guarantees were actually tested, not assumed.

**2. The severity table.**

```markdown
| # | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| 1 | **Medium** | **An old reset link still worked after the password changed.** A probe changed the password, then replayed the link from the inbox and was signed in | Changing a password now clears every outstanding reset link |
| 2 | Low | A redirect from the verification endpoint would have re-sent the secret | Redirects aren't followed |
| 3–5 | Nits | Wording; a plain-object lookup; docs on the shared budget | Fixed |
```

| Severity | Meaning |
| --- | --- |
| **High** | Exploitable now: an auth or authorisation bypass, data exposure across tenants, an account takeover, or one attacker denying a feature to everyone. Blocks the commit |
| **Medium** | Exploitable under realistic conditions, or the feature's security goal isn't met. Fixed before the commit unless the user accepts it |
| Low | Defence in depth, a configuration trap, a narrow timing or race window, misleading logs |
| Nit | Wording, style, harmless edge cases |

Rules for the table:
- **The Finding states the attack and the evidence**: "confirmed by a probe", "confirmed by SQL", "with 0 calls to the provider". A finding without evidence says "(likely)".
- **Qualifiers in the Severity column** are allowed and useful: `Medium (likely)`, `Medium (older)` (it predates this change, so it isn't a regression), `Low (dev only)`, `Low–medium`.
- **Bold the High and Medium rows**, and the first sentence of their Finding.
- **The Resolution column** is filled in by the orchestrator after the fixes: what changed, or "Left as is" or "Accepted" with the reason, or "**Your call**" (which is then also in `read/questions.md`).
- **Group nits** into one row (`7–10 | Nits`).

**3. Fix results.** A commit table for the fixes, then what the new tests replay (the reviewer's attack, now refused), then the full checks again with counts:

```markdown
**Fix results:**

| Commit | Fix |
| --- | --- |
| `<short-sha>` | Changing a password clears every outstanding reset link |

What the new tests replay: the reviewer's attack (an old link replayed after a password change) is now refused.
Each guard was shown to fail by planting the bypass, which was then reverted.
All checks passed: `check`, `test` (`<n>` frontend tests), `build`, e2e `<n>` of `<n>`.
```

**A second review** goes under its own heading, `### Second review of <the fix>`, with its own table. It is required whenever a fix adds new security logic (new counting, a new guard, a new token check), because fixes are written fast and under pressure. In one real run, the second review of a rate-limit fix found a **High** bypass that the fix itself had introduced.
