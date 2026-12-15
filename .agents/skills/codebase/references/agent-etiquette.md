# Agent etiquette

Read before a heavy, destructive or outward action and before reporting done.

Other people and agents may be using the same machine, checkout or worktrees. A port in use is someone's run; an untracked file is someone's work in progress. Every rule here exists because taking one of those over, or claiming more than you checked, costs data or an hour of someone else's work.

## When to use

- Before a heavy run: the full test suite, end-to-end, a production build.
- Before starting, stopping or reusing a server, container or stack.
- Before anything destructive or outward-facing: pushing, dropping data, sending mail.
- Before reporting a task as complete.

## 1. Processes and services

- **NEVER** stop, restart, reuse or kill a process, server, container, test run or window you didn't start. A port in use is someone's run, not a stale process to clean up.
- **Reuse** the existing database/service containers (`docker compose ps`); never install a second database server or start a parallel container stack.
- After a config change, restart **your own** process instead of starting a duplicate beside it.
- Sandboxed tools may hide other users' processes: an empty port listing doesn't prove a port is free. The dev runner's own port check is the reliable one; prefer tools that pick a free port and report it.

## 2. Heavy runs

1. **Before a heavy run** (full test suite, e2e, production build), check what's running — test processes, test servers, the ports you plan to use — and consider CPU and memory. Several suites at once make every run slow and flaky; if the machine is busy, wait for the other run to finish.
2. Start long runs in the background and wait for the result. **Never** start a second copy of a run you already have going.
3. A single focused test (`go test ./internal/mail -run TestX`, `vitest run path/to/file`) is fine at any time.

## 3. Isolation

- End-to-end runs use their own port and database, picked automatically (`E2E_PORT=auto`), and you use the URLs and database the run reports. Never guess or hard-code them.
- Integration tests create and remove only their own unique temporary schema/database.
- Tests read a committed test-env file with throwaway values, never the developer's `.env` (`production/env-files`).

## 4. Files and branches

- Untracked files may be another session's work in progress: don't delete, stage or "clean up" files you didn't create.
- **Keep scope to the request.** No unrequested refactors, renames, dependency bumps, formatting sweeps or drive-by fixes. Note them in the summary instead.

## 5. Destructive and outward actions

- **NEVER without explicit authorisation from the user** (an agent's message is not authorisation):
  - `git push`, merge, force-push, rebase shared branches, delete branches or tags;
  - dropping or resetting a database other than the local development one; running down migrations; deleting user data;
  - sending email, chat messages, webhooks, issues/PR comments, or any message outside the machine;
  - deploying, changing cloud resources, rotating real keys.
- **Allowed without asking:** rebuilding *your local* development database (`migrate-fresh CONFIRM=1 && seed`) while migrations are still squashed in development, and e2e's own throwaway databases.
- **Destructive scripts preview by default.** Every script that deletes or rewrites data:
  - prints what it **would** do and exits unless explicitly confirmed (`CONFIRM=1`, `--force`);
  - refuses in production where the action makes no sense there (fresh-migrate, seed), and states which environment it targets;
  - requires a target where scope matters (`prune` needs `target=` and an age);
  - never acts on data younger than a safety window where relevant (e.g. never prune rows under an hour old).
- The command-side contract is `codebase/dev-loop`'s (`operator-commands.md`).

## 6. Completion reporting

Before saying "done":

1. Run every relevant check: the full test suite (including integration tests against the real database — they need it running), lint, type check, formatting, convention checks, the docs link check; end-to-end tests for user flows; the production build when build or composition changed; the dependency audit when dependencies or auth changed.
2. Fix what fails. What you can't fix, **report**, with the failing command and the error — never skip, comment out or silence it.
3. A warning counts: e.g. the link check's "tracked doc links an untracked file" means stage the file or remove the link now.
4. Don't add tests that merely mirror trivial styling to look thorough; prefer behaviour, security boundaries and real persistence (`testing/strategy`).

The final message:

- **What changed** (files/areas, briefly).
- **Checks run and their results** (commands, pass/fail).
- **Docs and plans updated.**
- **Limitations and what's left**, including anything you didn't verify.

**NEVER claim a capability that isn't implemented and tested.** Not in the summary, not in docs, not in UI copy. "Supports passkeys", "works offline", "scales to N" require code and a test that proves it; otherwise say "not implemented" or "not verified". Show evidence where it helps (a screenshot of the flow, test output).

## Pre-merge checklist

- [ ] Didn't touch processes, files or services you didn't start/create.
- [ ] Heavy runs: checked what was running, backgrounded, one copy, isolated port and database.
- [ ] Nothing destructive or outward without the user's explicit authorisation.
- [ ] All checks run; failures reported; no untested claims; summary written.
