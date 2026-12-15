---
name: codebase
description: "Use when creating or moving files, adding a script, CI step or check, changing docs, or before heavy or destructive runs. Covers naming, structure, checks, dev loop, CI, docs and etiquette."
---

# Codebase

Keeping a codebase's names, structure and record true, and working well on a shared machine. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `codebase/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [structure](references/structure.md) | Creating, moving or splitting a file or module, or where code goes |
| [naming](references/naming.md) | Before adding or renaming an API route, handler, page, client call, permission, event or rate limit |
| [convention-checks](references/convention-checks.md) | Adding or changing a check, a check fails, or you write declarations and comments |
| [dev-loop](references/dev-loop.md) | Adding a target or script, or running the dev server or checks |
| [ci](references/ci.md) | Writing or changing a workflow or debugging a CI-only failure |
| [docs](references/docs.md) | Before changing an area, or when adding a doc or plan or a doc and the code disagree |
| [public-docs](references/public-docs.md) | A change alters what users see or do (UI, behaviour, API, limits users hit, error messages), or the user asks to sync the docs |
| [agent-etiquette](references/agent-etiquette.md) | Before a heavy, destructive or outward action and before reporting done |

## Always

- New code goes where `codebase/structure` says; extend a module before adding one.
- Names come from the one vocabulary in `codebase/naming`; look a name up before inventing one.
- Laptops and CI run the same commands; a failing check is fixed in the code, not the check.
- Update the docs your change makes untrue in the same change, public docs included.
- Never stop processes you didn't start, and never push, deploy or delete data without the user's say-so.
