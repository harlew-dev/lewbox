---
name: map
description: Run when the user asks to map the project's rules, after update-skills, or to repair drift. Covers .ai/rules areas and index, the AGENTS.md block, Claude Code wiring and --check.
argument-hint: "[--check]"
disable-model-invocation: true
---

# Map

Writes the project side of the skills: the area rules in `.ai/rules/`, their index, the managed block in `AGENTS.md`, and the Claude Code import and symlink. One procedure serves all three jobs: the first map after install, a re-map after an update, and a drift repair on demand. It reads only what the install wrote to disk, so it works offline.

`$ARGUMENTS`:
- **Empty:** map the project. Mechanical drift is fixed directly; changes to the map itself are one diff that waits for your OK.
- **`--check`:** read-only. Report every finding and write nothing; `audit` runs it this way.

## When to use

- `update-skills` just copied the skills (the first map).
- An update changed an area, or added, removed or renamed a skill or reference.
- An agent finds `.ai/rules` untrue: a new folder with no glob, a folder that moved, a block from an older version.

## References

| File | Read when |
| --- | --- |
| [assets/base.md](assets/base.md) | Every run: the text that becomes the managed block in `AGENTS.md`, filtered as in section 3. |
| [references/areas.md](references/areas.md) | Every run: the areas, what to look for, and the rule text each one writes. |

## 1. Rules

1. **Never commit**, and never write outside `.ai/rules/`, the managed blocks and the wiring in section 2.
2. **`.ai/skills.json` decides agents, scope, bundles and installed skills.** Read it first; without it, stop and say to run `update-skills`.
3. **Never change text outside our markers** in `AGENTS.md`, `CLAUDE.md` or a rule file. Project notes are the project's; keep them byte for byte.
4. **Never drop a glob the project added.** In a rule file without our markers (Boost or the project wrote it), change only its `paths:` (merge the globs) and add our block below the frontmatter.
5. **Never write a lasting convention yourself.** Propose it in the report; a person records it below the matching rule's managed block.
6. **`--check` writes nothing**, including mechanical fixes.

## 2. What map writes

| Path | Content |
| --- | --- |
| `.ai/rules/<area>.md` | One file per area the project has, from `references/areas.md` (section 3). |
| `.ai/rules/index.md` | Rebuilt from the `paths:` frontmatter of every `.ai/rules/*.md` and `.ai/rules/boost/*.md`, in `assets/base.md`'s format. |
| `AGENTS.md` | `assets/base.md`, with every Always line dropped when none of its references belongs to an installed skill, between `<!-- harrisonclewis/skills:start -->` and `<!-- harrisonclewis/skills:end -->`, replacing that block if it exists and appending it if not. |
| `CLAUDE.md` | Only when `.ai/skills.json` lists `claude-code`: create it with `@AGENTS.md` when missing; when it exists without importing `@AGENTS.md`, put the same block in it. |
| `.claude/rules/ai-rules` | Same condition: a relative symlink to `../../.ai/rules`, skipped where symlinks aren't possible. |

Nothing else: not `.gitignore`, not the skills, not the project's code.

## 3. How to map

- Match on what the project actually contains, in any stack. A `Look for:` line lists common clues, not a complete list; a monorepo repeats them per app (`apps/web/src/components/**`).
- Globs are relative to the repository root, gitignore-style (`**` crosses folders, `*` doesn't), and as narrow as the project allows (`app/Http/Controllers/**`, not `app/**`). A glob may name a single file (`internal/store/schema.go`).
- Skip generated and gitignored folders, and any area the project doesn't have. When one folder holds two areas, give it to both rules; every matching rule loads.
- Every source folder ends up covered. Anything no specific area fits goes to `core`.
- A rule file is:

  ```markdown
  ---
  paths:
    - <glob>
  ---

  <!-- harrisonclewis/skills:start -->
  <everything in the area below its Look for line, verbatim>
  <!-- harrisonclewis/skills:end -->

  <the project's own notes, if any>
  ```

- A rule file without our markers: add our block below its frontmatter and merge the globs. On a re-map, replace only the block and add new globs; never drop a glob the project added.
- **Filter the Always lines.** Drop one only when none of the references it names belongs to an installed skill. The `--check` comparison of the block uses that same filtered text.
- **A skill from an uninstalled bundle is expected.** A rule or reference naming one is not a finding. A skill `.ai/skills.json` lists from the foundation or a selected bundle but that isn't on disk is still a finding.
- **An area from an uninstalled bundle still gets its rule file.** Write it as normal, then in the report name the bundle (`update-skills`'s Bundles table has the mapping) and suggest running `/update-skills` and adding it.

## 4. Steps

1. **Read the install facts.** `.ai/skills.json` gives `agents`, `scope`, `bundles` and `skills` (no `bundles` key means All); the skills live where they say (project `.claude/skills` or `.agents/skills`, home `~/.claude/skills` or `~/.agents/skills`). A skill it lists that isn't on disk is a finding, not a reason to stop.
2. **List the source.** `git ls-files`, minus generated and gitignored paths, grouped into folders. Without a repository, ask what the source is; say the globs were not checked against files.
3. **Check.** Compare that list and the installed skills against the rules, the index, the blocks and the wiring:
   - a source folder no glob covers;
   - a glob that matches no tracked file, usually a folder that moved or was renamed;
   - a folder routed to `core` or a broad glob that now fits a specific area;
   - an index out of sync with the `paths:` frontmatter;
   - a managed block whose text differs from this version's `assets/base.md` filtered to the installed skills or from an area's text;
   - a rule naming a skill from the foundation or a selected bundle that isn't installed (one from an uninstalled bundle is expected);
   - a missing `AGENTS.md` block, or, for Claude Code, a missing `CLAUDE.md` import or `.claude/rules/ai-rules` symlink;
   - a lasting convention in a plan's Decisions, a findings "Decisions made while building", or an audit's accepted deviation that isn't below the matching rule's managed block. Propose these; never write them.

   With `--check`, report these and any uninstalled-bundle suggestions, and stop.
4. **Show the mapping changes as one diff and wait for an OK.** A new area file, or a glob added, moved or removed, changes what agents load, so it is not a mechanical fix. On the first map the whole map is that diff: ask once, in one message, whether the map (areas, globs, skills) is right, and, if the project has no public docs folder, where public docs go (suggest `docs/public/`, or none). Wait for the answer.
5. **Apply.** Write the approved map (or leave it as it was), then the mechanical fixes directly, with no second question: rebuild the index, refresh a managed block that differs (filtered as in section 3), add missing wiring.
6. **Report** the files changed, the conventions proposed, any text outside our markers in `AGENTS.md` that covers the same ground (its own skills list or routing), and anything left for the user: a dead glob with no obvious owner, a listed skill missing from disk, a map change they declined. For an area whose skills belong to an uninstalled bundle, name the bundle and suggest `/update-skills` with that bundle added.

## Pre-merge checklist

- [ ] Every source folder is covered by a glob, no glob matches nothing, and the index is rebuilt from the frontmatter.
- [ ] No text outside our markers changed, no project glob was dropped, and project notes are intact.
- [ ] Managed blocks match `assets/base.md` filtered to the installed skills and `references/areas.md`; Claude Code wiring exists only when `.ai/skills.json` lists it.
- [ ] Every Always line without an installed reference was dropped, and areas from uninstalled bundles were written and reported with their bundle.
- [ ] Mapping changes were shown as one diff and approved; `--check` wrote nothing; nothing was committed.
