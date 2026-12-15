# The internal docs sync pass

Read when running `/docs` or `/docs internal`, or when the user asks whether `docs/` still matches the code.

The pass compares what the code does with what the internal docs say, then fixes the gap. The code and its rules are the source of truth; a doc never invents an area or a rule to fill a hole.

## 1. Inventory the areas and the code

Start from `.ai/rules/index.md` and write down every area, its globs and its doc:

- **Areas**: each rule file's `paths:`, and the folders those globs cover.
- **Code**: for each area, the entry points and the things a doc records — routes, controllers, jobs, schema, config, checks, commands. Read the code; the doc is not evidence.
- **Docs**: `docs/README.md`, every doc it lists, and the table in `AGENTS.md` (or the agent guide). Read every doc in full.

Write it down as a flat list of areas, one line each, with the code folders and docs beside them.

## 2. Compare with the docs

Sort each difference into one list:

| List | Meaning | Example |
| --- | --- | --- |
| Missing | An area with no doc, or a doc absent from `docs/README.md` or the agent guide's table | `mail` has a rule file; no `docs/mail.md` |
| Stale | A doc statement the code contradicts: a name, path, command, rule, limit, table or flow | The doc says `POST /projects`; the route is `POST /workspaces/{id}/projects` |
| Orphaned | A doc, section or index row for code that no longer exists | `docs/export.md` for a removed feature |
| Dead link | A relative link or `#anchor` that does not resolve | `[naming](naming.md#web-app)` with no such heading |

A doc can appear in several lists; say so.

## 3. Ask when you can't tell

When the doc and the code disagree and you can't tell which is right, **do not pick a side**. Name the doc, the code (`file:line`) and what you would propose, and ask. Only the user knows whether the doc is stale or the code is wrong (`codebase/docs` section 1).

The same applies to a rule the code seems to follow only sometimes: report it, don't rewrite the doc to match the deviation.

## 4. Report before editing

Show the four lists as tables, with the docs you propose to add, edit or remove and the rows to add to `docs/README.md` and the agent guide's table. Say which areas you could not check and why. Wait for the OK.

## 5. Fix

- Add a per-area doc for each missing area, in the shape `docs-folder.md` defines: how it works, the rules, the pitfalls, the names and where they are checked, known issues.
- Correct stale sentences. `grep` the docs for every name, path, command and table you touched.
- Remove orphaned docs, sections and index rows; remove the agent guide's row for a doc that is gone.
- Fix dead links, and fix a tracked doc that links an untracked file (stage it or drop the link). Never add a link to the exception list without the user's agreement.
- Update `docs/README.md` and the agent guide's table for every add, move or delete, outside the `harrisonclewis/skills` managed block.
- Re-read the whole diff once: nothing unshipped, no invented rule, links and anchors resolving.

## 6. Close with a short report

Short, in the user's terms:

```markdown
## Internal docs sync

- **Added:** docs/mail.md — mail had a rule file and no doc.
- **Updated:** docs/api/endpoints.md — the project route changed.
- **Removed:** docs/export.md and its index row — export was removed.
- **Links fixed:** docs/ui/README.md — two anchors no longer resolved.
- **Already true:** docs/testing.md needed nothing.
- **Not verified:** the queue worker's retry settings aren't in the repo; left as written.
```

**Never invent an area, a rule or a feature to fill a gap.** State what you could not verify instead.

## Checklist

- [ ] The inventory comes from the rules, the code and the agent guide, not from the docs alone.
- [ ] Every difference is in stale, missing, orphaned or dead links (or noted in several).
- [ ] The user saw the report before edits; every doc/code disagreement left for their decision was asked, not guessed.
- [ ] Every edit is a correction to an existing fact or a new doc for an area that exists; nothing invented.
- [ ] The index, the agent guide's table and every link are updated; a final read finds nothing unshipped or untrue.
