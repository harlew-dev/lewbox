---
name: ship
description: Run when the user says to commit, push or open a PR. Covers one secure commit per plan, hooks, and a PR opened only with authorisation.
argument-hint: "[plan name]"
disable-model-invocation: true
---

# Ship

Stages 11 and 13 of the pipeline in `plan`: one secure commit per plan, then a push and PR only when the user has authorised them. The commit waits for green checks and a resolved review.

`$ARGUMENTS` may name the plan.

## When to use

- A plan's checks pass and its findings are resolved; commit it.
- The user says "push", "open a PR", "commit this plan".
- Briefing the committer sub-agent.

## References

| Reference | Read when |
| --- | --- |
| [references/roles/committer.md](references/roles/committer.md) | Briefing the committer, or packing the commit and opening the PR |

## 11. Commit, push and PR

- **One commit per plan** (or phase, or note). It never mixes two plans. Review fixes may be follow-up commits, listed in Fix results.
- **Secure packing:** stage explicit paths only, never `git add -A`, `git add .` or `git commit -a`. Check every staged file belongs to the plan. Scan the staged diff for secrets. Never stage env files, probes, build output or other sessions' untracked files. Never use `--no-verify`.
- **Push and PR only with the user's explicit authorisation for this run.** The PR body links the plan, the findings and the screenshots, and lists the checks, the review summary, "What you must configure" and the open questions.

## Pre-merge checklist

- [ ] One commit per plan, explicit paths only, no secrets, no other session's files, hooks run.
- [ ] Nothing pushed, merged into the default branch or deleted without the user's explicit authorisation.
