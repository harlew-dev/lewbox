---
name: update-skills
description: Run when the user pastes the README prompt or asks to update the skills, and for a first install. Covers bundles, agents and scope, copying skills, .ai/skills.json, map and the report.
disable-model-invocation: true
---

# Update skills

Installs the skills and rules in a project from https://github.com/harrisonclewis/skills, or updates them to the latest version. It installs the always-present foundation plus the optional bundles the user selects. The README's prompt and `/update-skills` run this one procedure: both start by cloning the repository, so every run follows the newest copy of this file, and the commit it installs is recorded in `.ai/skills.json`. It never commits.

## 1. Rules

1. **Never commit**, and never write outside the chosen skills folders, `.ai/skills.json` and what `map` writes.
2. **Follow the clone's copy of this file**, not the installed one, so a newer procedure is never skipped (section 2).
3. **Never touch other skills** in those folders, and keep any skill that is a symlink into another of them.
4. **On update, `.ai/skills.json` decides** agents, scope, bundles and installed skills. On a first install, the user's answers do. An install with no `bundles` key counts as All.

## 2. Start from the newest copy

If this file was not read from a fresh clone of https://github.com/harrisonclewis/skills, shallow-clone that repository to a temp folder and follow `skills/update-skills/SKILL.md` from the clone instead of the installed copy. Note the clone's commit SHA as the version. Check whether these skills are also installed another way (a `skills-lock.json` from `npx skills`, the Claude Code `skills` plugin per `claude plugin list`, or symlinks into another checkout).

## 3. Choose agents, scope and bundles

Bundles decide which skills are copied. The foundation is always installed; the others are optional:

| Bundle | Skills | Detected by areas |
| --- | --- | --- |
| foundation (always) | `codebase`, `security`, `production`, `testing`, and every command (a skill with `disable-model-invocation: true`) | — |
| Backend and API (`backend`) | `backend`, `accounts` | migrations, data-layer, http, middleware, auth, permissions, admin, tokens, events, backend-tests |
| UI (`ui`) | `frontend`, `design` | ui-components, pages, styles, ui-tests |
| AI features (`ai-features`) | `ai-features` | ai |

**All** means `backend`, `ui` and `ai-features`. This table is the only place the bundles are defined; everything else refers to it.

- **Update** (`.ai/skills.json` exists): reuse its `agents`, `scope` and `bundles`; without a `bundles` key, use All. Ask "Do you want to install any additional skills?" as a multi-select of the three bundles with every installed bundle ticked, and add or remove whatever the user changes; if the user just confirms, keep the existing selection. If all three are installed, skip the question and say so in the report. If another install method turned up, show it and wait for the user's OK.
- **First install:** ask once, in one message: which coding agents they use (always offer Claude Code, Codex and OpenCode, plus any other agent found installed on this machine), whether skills go in this project or their home folder, which bundles to install (a multi-select with a detected bundle pre-ticked and All pre-ticked for an empty or new repository), and whether to switch from any other install method found. A bundle is detected when one of its "Detected by areas" areas matches the project's files by its `Look for:` clues in `skills/map/references/areas.md`. Wait for the answers.

## 4. Copy the skills

Copy the foundation and every selected bundle's skills, and nothing else. Copy each `skills/<name>/` folder into each chosen agent's skills folder: Claude Code `.claude/skills`, Codex and OpenCode `.agents/skills` (home: `~/.claude/skills`, `~/.agents/skills`). For any other agent, use its documented skills folder, or ask the user if you can't find one. Where a skill is a symlink into another of those folders, keep the link. On update, replace the folders of the selected skills and install any skill newly added upstream to the foundation or a selected bundle. Remove a skill folder only when `.ai/skills.json` lists it and it is no longer selected or no longer exists upstream; never touch any other skill.

## 5. Record the version

Write `.ai/skills.json`, e.g. `{"source": "harrisonclewis/skills", "version": "<commit SHA>", "agents": ["claude-code", "codex", "opencode"], "scope": "project", "bundles": ["ui", "ai-features"], "skills": ["codebase", "..."]}`, keeping any other keys already there. `bundles` lists the selected optional bundles, and All writes all three; `skills` lists every installed skill.

## 6. Map

Follow `skills/map/SKILL.md` from the clone to map this project, then delete the clone.

## 7. Report

Report every file created or changed, and warn the user about any that git ignores here (teammates won't get them). On update, also list the bundles and skills added, removed or changed compared with what was installed. On a first install, name the bundles installed and end by suggesting the user run `/audit`.

## Pre-merge checklist

- [ ] The procedure came from a fresh clone, the installed skills are the foundation plus the selected bundles and match its `skills/` folders, and `.ai/skills.json` records its commit SHA with `bundles` and the other keys kept.
- [ ] The bundle question was asked with the detected or installed bundles pre-ticked, and only skills no longer selected were removed.
- [ ] No other skill was touched, and no skill from a selected bundle that no longer exists upstream is still installed.
- [ ] The clone is deleted, the report lists every changed file and any gitignored one, and nothing was committed.
