# The `/docs public` sync pass

Read when running `/docs public`, or when the user asks whether the public docs still match the app.

The pass compares what the app lets users do with what the public docs say, then fixes the gap. The app is the source of truth; docs never invent a feature to fill a hole.

## 1. Inventory the app

List what a user or API consumer can actually do, from the code:

- **Pages and routes**: the route registry, router config or page folder. Exclude admin, staff and internal-only routes.
- **API**: the public endpoint list with methods, auth and user-facing errors. The internal endpoint doc is a shortcut; re-check it against the routes.
- **Limits and messages** users hit: validation messages, quota errors, empty states.

Write it down as a flat list of features, one line each ("Invite a member", "Rotate an API key", "List projects").

## 2. Compare with the pages

Read `_nav.md` and every page it lists. Sort each difference into one list:

| List | Meaning | Example |
| --- | --- | --- |
| Missing | A shipped, user-visible feature with no page or section | Members shipped; no invite guide |
| Stale | A page describes behaviour, a label, a limit or a response that changed | Guide says **Save**, app says **Save changes** |
| Leaked | A page exposes internals (admin path, hostname, table name, threshold, internal ID) | "Retries are capped at 5 per 15 minutes" when the API doesn't say so |
| Orphaned | A page, nav entry or asset for a feature that no longer exists | A page for the removed export feature |

A page can appear in several lists; say so.

## 3. Report before editing

Show the user the four lists as tables, with the pages you propose to add, edit or delete. Ask about anything that might not be public: a feature behind a flag, a beta, a staff tool, or a capability you can't confirm is tested. Don't get past an unshipped feature by guessing.

## 4. Fix

- Add a page for each missing feature, in the right section and style ([page-template.md](page-template.md)).
- Correct stale sentences, labels, limits, errors and examples. Search the docs for every name, label and endpoint you changed.
- Remove leaked detail. If a page exists only to describe internals, delete it and its `_nav.md` line.
- Remove orphaned pages, nav entries and unused assets.
- Update `_nav.md` for every add, move or delete.
- Re-read the whole diff once: nothing unshipped, nothing internal, links and images relative and resolving.

## 5. Close with a short report

Short, in the user's terms:

```markdown
## Public docs sync

- **Added:** guides/invite-a-teammate.md — Members shipped without a guide.
- **Updated:** getting-started/quickstart.md — the button is now **Save changes**.
- **Removed:** guides/export.md and its nav line — export was removed.
- **Leaked in, now removed:** a retry threshold on the API page.
- **Not covered:** webhooks exist in code but aren't tested; left out, needs your call.
```

**Never invent a feature to fill a gap**, and never document a behaviour you could not find in the app. State what you could not verify instead.

## Checklist

- [ ] Inventory covers pages and routes, the public API, and the limits and messages users hit; admin and staff surfaces excluded.
- [ ] Every difference is in missing, stale, leaked or orphaned (or noted in several).
- [ ] The user saw the report before edits; unshipped features are left for their decision, not guessed.
- [ ] Every edit is a correction to an existing fact or a new page for a shipped feature; nothing invented.
- [ ] `_nav.md`, relative links and assets updated; a final read finds nothing internal or unshipped.
