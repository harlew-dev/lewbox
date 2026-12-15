# Public page template

Read when writing or restructuring any public page: the frontmatter, the `_nav.md` entry, and the shape of each page type.

## Frontmatter

Every page begins with exactly these keys. No generator-specific extras.

```markdown
---
title: Invite a teammate
description: Add someone to your workspace and choose what they can do.
order: 3
section: Workspace
---
```

- `title`: used as the page heading and nav label. Sentence case, no trailing full stop.
- `description`: one sentence for search results and link previews. Say what the reader gets, not "This page is about …".
- `order`: integer, ascending within its section. `_nav.md` wins; `order` only breaks ties for generators that sort by it.
- `section` (optional): the group the page belongs to, matching a `##` heading in `_nav.md`. Omit it when the page stands alone.

## `_nav.md`

One file at the public docs root, and the only source of section order and page order. `##` headings are sections; each bullet is one page, in display order, with a relative link. Nothing else belongs in the file.

```markdown
# Documentation

## Getting started
- [Quickstart](getting-started/quickstart.md)
- [Install the CLI](getting-started/install-the-cli.md)

## Guides
- [Invite a teammate](guides/invite-a-teammate.md)
- [Rotate an API key](guides/rotate-an-api-key.md)

## Reference
- [API overview](reference/api.md)
- [Errors](reference/errors.md)

## Changelog
- [Release notes](changelog.md)
```

A page in the folder but not in `_nav.md` does not appear in the site nav. A page in `_nav.md` that doesn't exist is a broken link. Change both together.

## Page types

| Type | Answers | Shape |
| --- | --- | --- |
| Getting started | "How do I get to first success?" | Shortest path only, one happy path, links out to guides |
| Task guide | "How do I do X?" | Goal, prerequisites, numbered steps, result |
| Concept | "What is X and why does it work this way?" | Definition, why it exists, how it relates to the reader's tasks; no steps |
| API reference | "What can I call, with what, and what comes back?" | Endpoint, auth, request, response, errors; one endpoint per `##` |
| Changelog / release notes | "What changed, and does it affect me?" | Newest first, dated, grouped Added/Changed/Fixed/Removed |

## A task guide

```markdown
---
title: Invite a teammate
description: Add someone to your workspace and choose what they can do.
order: 3
section: Workspace
---

Invite a teammate so they can work in your workspace. You need the **Owner** or **Admin** role.

1. Open **Settings**, then **Members**.
2. Select **Invite member**.
3. Enter their email address and choose a role.
4. Select **Send invite**.

They receive an email with a link that expires in seven days. Until they accept, they appear as **Invited** in the member list.
```

- Goal in the first sentence; prerequisites before the steps; the result after them.
- Numbered steps, one action each, UI labels in bold exactly as shown.
- A screenshot goes in `assets/` with alt text describing what to notice; prefer text and tables, which don't go stale silently.

## API reference

One endpoint per `##`, in this order: method and path, a sentence on what it does, auth, parameters (table), a request example, a response example, then the errors the caller can handle (status, public code if any, what to do). Don't document an error the API doesn't return or a header it doesn't send. Request and response bodies follow the shapes in `backend/api`.

## Assets and links

- `assets/` beside the pages, referenced relatively: `![The Members table](assets/members-table.png)`.
- Alt text says what the reader should notice, not "screenshot".
- Every link is relative and resolves from the page's own folder; no absolute site URLs and no links into internal docs.
