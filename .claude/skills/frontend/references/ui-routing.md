# Routing and pages

Read when adding a page, route, layout, tab or redirect.

The rules for pages, URLs and navigation in a single-page app talking to a JSON API. Framework names (React, Vue, Svelte) and helper names are illustrations: build the same contract with whatever the stack offers. Page file and route naming is owned by `codebase/naming`; where code lives by `codebase/structure`; loading data by `frontend/ui-data`; how to test UI by `testing/ui-tests`; CSRF, sessions and headers by `security/csrf-and-headers`.

## When to use

- Adding a page, route, layout, tab or redirect.
- Reading an ID, a tab or a return path from the URL.
- Adding a signed-in page that needs the `?next=` allowlist and route-pattern catalogue.
- Building links, status pages or public pages.

## Reference files

| Read | When |
| --- | --- |
| [ui-routing/routing.md](ui-routing/routing.md) | Adding a page, layout, tab, loader, redirect, `?next=` or reading an ID from the URL |

## 1. Routing and pages

- **MUST register every page in one explicit route registry** (URL → page file), not file-system routing. One file to review, one place to derive the route patterns used by error reporting and `?next=` allowlists. File and folder names follow `codebase/naming`.
- **MUST build URLs with typed helpers** (`routes.project.show(tenantId, projectId)`), never by string concatenation in components. API paths live only in the API client module; nothing else calls `fetch` or writes `/api/...`.
- **Pages render on the first frame and fetch their own data**, showing skeletons until it arrives. Moving between pages never waits on the network. **NEVER add a data loader to a page** just to fetch its content.
- **Route loaders (pre-render guards) do only two things:** load the session once for the signed-in area, and redirect (signed out → login with `?next=`, no tenant → onboarding, signed in on a guest page → app). API down → a "service unavailable" page with the error's reference.
- **Layouts persist.** Signed-in pages render inside one layout route that stays mounted between pages (sidebar, menus, indicators keep their state). A page renders only its content.
- **Tabs:** tabs that are separate pages are child routes of a layout that renders the heading and tab bar; tabs on a record page use `?tab=` (first tab = no param).
- **MUST validate an ID from the URL by the API's own rule** (`parsePublicId("prj", value)`: prefix + exact length/alphabet) before fetching. Invalid → render "not found", send no request. A 404 from the API also renders "not found" inside the layout.
- **Transient data travels in navigation state, not the URL:** a typed email handed from login to "forgot password", a "Project deleted." message for the next page, a cursor stack. URLs end up in history, logs, referrers and screenshots.
- **Navigation is a link** (`<a href>` rendered by the router), never a button with `onClick={navigate}`: middle-click, open-in-new-tab and the status-bar preview must work.
- **A route change sets `document.title` and moves focus to the new page's `<h1>`**: client-side navigation resets neither, so screen-reader users hear nothing.
- **NEVER keep the session or current tenant in module-level variables.** Read them from context; they change on sign-out and tenant switch.

## Pre-merge checklist

- [ ] New page is in the route registry, named per `codebase/naming`, with typed URL helpers; return-path allowlist and route-pattern lists updated.
- [ ] Page renders instantly with a skeleton; no page data loader.
- [ ] URL IDs validated by the API's rule; invalid or 404 → "not found".
- [ ] Navigation uses links; transient data is in navigation state, not the URL.
- [ ] Route change sets the title and moves focus to the new `<h1>`.
- [ ] Tests per `testing/ui-tests`.
