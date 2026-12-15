---
name: frontend
description: "Use when building a page that loads or changes data, a form, dialog, button, list, table, route or secret display. Covers data hooks, forms, lists, routing and sensitive values."
---

# Frontend

How pages load and change data, place actions, show lists and route, in any single-page app. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `frontend/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [ui-data](references/ui-data.md) | A page loads API data or runs a mutation |
| [ui-forms](references/ui-forms.md) | Placing a button or building a form, dialog or confirmation |
| [ui-lists](references/ui-lists.md) | Building a table, list, search, filter or pagination |
| [ui-routing](references/ui-routing.md) | Adding a page, route, layout, tab or redirect |
| [ui-secrets](references/ui-secrets.md) | Showing a secret, a sensitive value or a Copy button |

## Always

- Display data comes through the one cached resource hook keyed by path and user; mutations through the one action hook.
- List state lives in the URL.
- One primary action per group; labels are verb and object; submit is `type="submit"` in a `<form>`.
- Secrets stay out of the DOM until revealed, and out of URLs and browser storage.
