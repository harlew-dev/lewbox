---
name: docs
description: Run when the user asks to set up or sync a project's internal and public docs. Covers the docs folder and index, per-area summaries, the sync passes, --check and the report.
argument-hint: "[internal|public] [--check]"
disable-model-invocation: true
---

# Docs

Sets up a project's docs and brings them back in line with the code: the internal record developers and agents read (`docs/`), and the pages users and API consumers read. One procedure covers both kinds and both jobs. It reports every difference and waits for an OK before writing; `--check` reports and stops.

`$ARGUMENTS`:
- **Empty:** internal and public docs, whichever the project has.
- **`internal`** or **`public`:** that kind only.
- **`--check`:** report every finding and write nothing.

## When to use

- The project has no `docs/` folder or index, or `AGENTS.md` has no doc table.
- The docs and the code have drifted: an area moved, a rule changed, a feature shipped without its page.
- After a large change or before a release, or when an agent finds a doc untrue.
- Not for: one feature's docs in an ordinary change (`codebase/docs`, `codebase/public-docs`), or writing a plan (`plan`).

## 1. Rules

1. **The knowledge stays in `codebase`.** This command orchestrates and does not restate their rules. For internal docs, load `codebase/docs` and read its sync pass (`references/docs/sync-pass.md` in the `codebase` skill); for public docs, load `codebase/public-docs` and read its sync pass (`references/public-docs/sync-pass.md`) and page template (`references/public-docs/page-template.md`), in the same skill.
2. **Report before editing, and wait for an OK.** Setup shows the file list; sync shows the finding lists, with what you propose to add, change or remove.
3. **Never document anything unshipped, and never invent a feature or a rule to fill a gap.** A missing doc beats a page describing what the code does not do.
4. **Never pick a side** in a doc/code disagreement. Say which doc, which code and what you propose, and ask (`codebase/docs` section 1).
5. **Never commit, push or deploy.** Report and stop; `ship` commits.
6. **`--check` writes nothing.**

## 2. Internal setup

When `docs/` or its index is missing, read the code before proposing anything:

1. List the areas from `.ai/rules/index.md` and read the code each area's globs cover.
2. Propose `docs/README.md`, the index: one row per doc and what it covers.
3. Propose one short per-area summary for each area the project has: how it works, the rules, the pitfalls, in the shape `codebase/docs`' `docs-folder.md` defines.
4. Propose the doc table for `AGENTS.md` (`Doc | Covers`), **outside** the `harrisonclewis/skills` managed block, keeping the project's own text intact.
5. Show the file list and the table, and wait for the OK. Then write, and check the new links resolve.

## 3. Internal sync

When `docs/` and its index exist, run the internal sync pass in `codebase/docs` (`references/docs/sync-pass.md`): inventory the areas and code, sort the differences into stale, missing, orphaned and dead links, report, wait for the OK, then fix. A disagreement you cannot settle is a question for the user, never a guess.

## 4. Public setup and sync

Both run the public sync pass in `codebase/public-docs` (`references/public-docs/sync-pass.md`), and every page follows its page template (`references/public-docs/page-template.md`) and `_nav.md`.

- The folder comes from `.ai/rules/public-docs.md`. With no rule or folder, ask where public docs should live, as `codebase/public-docs` section 1 says, and record the answer there. If the answer is none, skip public and say so.
- On the first run every shipped feature is missing; the pass adds the pages for the ones the app actually has. Never fill a gap by inventing a feature, and never put an internal page in the public folder.

## 5. The report

Close with a short report in the user's terms: what you added, changed and removed; what was already true; what you could not verify, and any feature left for the user to decide is public. `--check` reports the same lists as findings and writes nothing.

## Pre-merge checklist

- [ ] The command loaded `codebase/docs` and `codebase/public-docs` instead of restating them; no relative link crosses into another skill.
- [ ] The user saw the file list or the finding lists before any edit; `--check` wrote nothing.
- [ ] Every internal doc is a short per-area summary, indexed in `docs/README.md` and the `AGENTS.md` table outside the managed block.
- [ ] Every public page has its frontmatter, sits in the folder from `.ai/rules/public-docs.md`, appears in `_nav.md`, and is free of internals.
- [ ] Nothing unshipped is documented, no doc/code disagreement was settled by guessing, and nothing was committed.
