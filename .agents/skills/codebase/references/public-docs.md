# Public docs

Read when a change alters what users see or do (UI, behaviour, API, limits users hit, error messages), or the user asks to sync the docs.

The app's user-facing documentation — getting started, task guides, concepts, API reference, changelog — is part of what ships. It is the only part of the product someone reads before signing up, and the only part an API consumer has. A page describing last month's app is worse than no page. Every page must also be plain enough that a docs site (VitePress, Starlight, Docusaurus) can build it with little more than a config file.

`codebase/docs` owns the internal record: per-area summaries for developers and agents, plans and decisions. This skill owns everything written for the app's users and API consumers. Voice is `design/ux-copy`'s; what may be claimed is `security/defaults`'s (claims); endpoint shapes and error bodies are `backend/api`'s.

## When to use

- Any change users can see: UI, behaviour, an API shape, a limit they hit, an error message they read.
- Writing a getting-started page, task guide, concept, API reference or release note.
- The user runs `/docs public` to bring the docs up to date with the app.
- Reviewing a public page before merge.

## References

| File | Read when |
| --- | --- |
| [public-docs/page-template.md](public-docs/page-template.md) | Writing or restructuring any public page: frontmatter, nav entry, page types |
| [public-docs/sync-pass.md](public-docs/sync-pass.md) | Running `/docs public`: inventorying features, comparing, reporting and fixing |

## 1. Where public docs live

- The project's `.ai/rules/public-docs.md` records the folder in its `paths:`. Read it before writing; that folder is the only place public pages go.
- If there is no rule or folder, **STOP and ask the user** where public docs should live. Suggest `docs/public/` beside `docs/internal/`, or a top-level `site/`. Record the answer as `.ai/rules/public-docs.md`, with the folder as its `paths:`, and rebuild `.ai/rules/index.md`.
- **NEVER** put a public page inside the internal docs folder, and never link a public page to an internal one. The two have different readers and different rules.

## 2. Generator-neutral Markdown

- Every page starts with frontmatter: `title`, `description`, `order` (integer), and optionally `section`. Nothing generator-specific.
- Exactly one `_nav.md` at the folder root is **authoritative for sections and order**. `order` frontmatter only breaks ties for generators that sort by it; a page missing from `_nav.md` does not appear in the site nav. Format in [public-docs/page-template.md](public-docs/page-template.md).
- Relative links only, from the page's own folder. Images live in an `assets/` folder beside the pages, are referenced relatively, and always carry alt text.
- **NEVER** use MDX, shortcodes or a generator's components. Plain Markdown (headings, lists, tables, code fences, links) is the contract; VitePress, Starlight and Docusaurus all build it with a little glue.

## 3. Keep the docs true, in the same change

- A change users can see **MUST** update the public docs in the same change (same commit/PR): the page that describes the screen, the endpoint, the limit or the message.
- A removed feature is **removed** from the docs, its `_nav.md` entry and any page written only for it. Don't leave a tombstone.
- **NEVER document anything that isn't shipped and tested.** A feature in a plan or behind a flag isn't public. This is the claims rule in `security/defaults`, applied to user docs.
- When the app and a public page disagree and you can't tell which is right, stop and ask. Don't quietly rewrite the page to match a bug.

## 4. Never expose internals

Public docs are readable by anyone, including attackers. **NEVER** include:

- Admin paths, staff-only screens, internal keys or feature flags.
- Internal hostnames, service names, table names, queue names or internal IDs.
- Security mechanics: lock thresholds, rate-limit numbers beyond what the API returns in headers, enumeration defences, how tokens are stored.
- How the app is deployed, what it runs on, or which vendors it uses, unless the user asked for it.

When a limit or error is user-facing, describe what the user experiences ("you can try again in a minute"), not the mechanism behind it.

## 5. Written for the user

- Organise by **task**, not by code area: "Invite a teammate", not "Membership endpoints". A reader arrives with a goal, not a folder name.
- Second person ("you"), sentence-case headings, the voice in `design/ux-copy`. Quote UI labels exactly as the app shows them, in bold ("Select **Save changes**").
- Every guide has a **goal** (what you'll end up with), numbered **steps**, and the **result** (what the screen shows when it worked). See [public-docs/page-template.md](public-docs/page-template.md).
- Prefer a short page that answers one question. Split a page when it grows two goals.
- Numbers, dates and plurals follow `design/ux-copy`; API examples are copy-pasteable and use the shapes in `backend/api`.

## The `/docs public` run

Run as `/docs public` on demand; the full checklist is [public-docs/sync-pass.md](public-docs/sync-pass.md).

1. **Inventory what users can do**: routes and pages in the app, and the API's public endpoints and errors. That list is the source of truth; docs never invent beyond it.
2. **Compare** it with the pages: **missing** (a shipped feature with no page), **stale** (a page describing behaviour that changed), **leaked** (internals from section 4).
3. **Report** the lists to the user before editing, with the pages you will add, change or remove.
4. **Fix** missing and stale pages, remove leaked detail (and any page that exists only to expose it), update `_nav.md`, then re-read the diff for claims and internals.
5. **Close with a short report**: what changed, what was already true, what you could not verify, and any feature the user must decide is public. **Never fill a gap by inventing a feature.**

## Pre-merge checklist

- [ ] Public docs live in the folder named by `.ai/rules/public-docs.md`; no public page in the internal folder.
- [ ] Every page has `title`, `description`, `order`; `_nav.md` lists it in the right section and order; links and images are relative.
- [ ] The change users can see is reflected in the same change; removed features are gone; nothing unshipped is documented.
- [ ] No admin paths, hostnames, internal IDs, table or service names, or security mechanics.
- [ ] Task-organised, second person, sentence case, UI labels exact, each guide has goal, steps and result.
