# Dashboard web UI

The React app in `web/` is the Lewbox dashboard's web UI. Vite builds it into `web/dist`, and the Go binary embeds that folder, so `lewbox serve` serves the dashboard's web UI, the `/v0` API and the documentation from one origin. The user-facing guide is [Use the dashboard](../docs/platform/getting-started/use-the-dashboard.md); this page is for people changing the app.

**What words mean where.** The UI is the **dashboard**, with the **admin dashboard** at `/admin` and the **customer dashboard** at `/`. Code identifiers and comments still say `console` for the admin dashboard and `portal` for the customer dashboard: `ConsoleLayout`, `PortalLayout`, `src/pages/portal/`, `Console()`, `Portal()`, `PortalSandboxesTab`.

## Stack

| Piece | What it does |
|---|---|
| React 19 | The UI |
| `react-router` 7, declarative mode | `BrowserRouter` and `<Routes>` in `src/main.tsx` |
| Vite 6 | Dev server and production build (`web/vite.config.ts` is reused by Vitest) |
| Tailwind CSS v4 | Through `@tailwindcss/vite`; styles start in `src/styles/app.css` |
| `@harlew-dev/ui` | The component library, vendored as `web/vendor/*.tgz` |
| `@base-ui/react`, Heroicons, Motion | The library's primitives and the dashboard's icons and transitions |
| `react-markdown`, `remark-gfm`, `github-slugger` | Documentation pages |

The UI library is a local tarball rather than a registry dependency because the Docker build context is this repository only. A published package would need network access and a version to resolve at image-build time; the tarball is copied in with `web/vendor`.

## How it is served

`make` runs the Vite build, then the Go build. The pieces are:

- `web/vite.config.ts` writes the bundle to `web/dist` and puts back `web/dist/.gitkeep`, which keeps the folder embeddable before the first build.
- `web/embed.go` embeds `all:dist` into the binary. `web.DistFS()` returns the embedded folder.
- `internal/webui/webui.go` is the top-level HTTP handler. It sends `/v0` to the API, serves files from the bundle, and answers every other `GET` with `index.html` so the single-page app owns its routes. A missing file under `/assets/` is a 404 rather than the app, so an old hashed bundle does not turn into a script with the wrong MIME type.
- `LEWBOX_WEB_DIR` serves the dashboard's web UI from a folder on disk instead of the embedded copy. Restart the server after a build.

The handler also sets the security headers: `Content-Security-Policy` on HTML, `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin` and `X-Frame-Options: DENY`. Hashed assets get a one-year immutable cache; everything else is `no-cache`.

## Development

Run the dashboard and the Vite dev server in two terminals:

```bash
make run     # builds the web UI and binary, then serves on :8080
make dev     # Vite on :5173, proxying /v0 to 127.0.0.1:8080
```

Open `http://localhost:5173/`. The Vite server proxies `/v0` to the Go server, so sign-in, the API and the docs work in dev. The docs content still comes from the Go server: edit a markdown file and restart `make run`. `LEWBOX_DOCS_DIR` serves the docs from a folder on disk instead of the embedded copy, but still needs a restart after an edit.

`make dev` installs dependencies through the `deps` target first. The file target `web/node_modules/.package-lock.json` runs the install once and again only when `web/package.json` or `web/package-lock.json` changes.

## Authentication

The dashboard's web UI never holds a token. `POST /v0/auth/session` sets an `HttpOnly` cookie and returns the user and the expiry, never a token; every later request sends the cookie. `src/lib/api/client.ts` is the only place that calls `fetch`, and it always uses `credentials: 'same-origin'`. Sign-in, sign-up and `/v0/profile` return the session's CSRF token; `client.ts` keeps it in memory only (never in storage or a URL) and sends it as `X-CSRF-Token` on every non-GET request, and drops it at sign-out or on a `401`.

A `401` from an ordinary request dispatches `lewbox:unauthorized`. `AuthProvider` listens for it, clears the user, and `RequireAuth` sends the browser to `/login` with a `next` parameter. The sign-in, sign-up, sign-out and `/v0/profile` calls opt out of that redirect. `AuthProvider` also keeps the account's organizations from `/v0/profile`; `reloadOrganizations()` refreshes them after joining, leaving or renaming one.

## Page URLs, data and list state

Every page URL is built by `src/lib/routes.ts` (`routes.admin.workspace(slug)`, `routes.docs(path)`), never by string concatenation in a component. Add the builder there when you add a page. The route registry itself stays in `src/app.tsx`.

Reads go through `useLoad(key, loader)`: the key includes everything the loader reads (the workspace, an ID, a filter) and the signed-in user is added by the hook. Answers are cached per key, so a revisit shows the last answer at once and revalidates it; a new key keeps the previous answer on screen (dimmed with `aria-busy`) until the next one arrives. The result also has `loading`, `refreshing`, `stale`, `missing` (404), `error`, `reload()` and `refresh()`. `every` takes milliseconds or `(data) => milliseconds`, so poll only while something is pending.

Every paged list uses the same state and table pieces:

- `src/lib/list-query.ts` parses and writes a list's URL state (`page`, `q`, `sort` and one comma-separated parameter per filter). Parsing drops unknown values and falls back to defaults, so a hand-edited URL never causes a 400; writing leaves defaults out and keeps the page's other parameters (`tab`, `org`). Changing a filter, the search or the sort resets to page 1, and a header click toggles between `name` and `-name`. `src/lib/use-list.ts` is the hook around it: every change is a navigation, except search, which replaces the entry after `SearchField`'s 300 ms debounce.
- The API's paged functions under `src/lib/api/` take a typed query (`src/types/list.ts`) and return the library's `Page<T>`, mapping the API's `per_page` to `perPage`. A caller that only needs a count asks for `per_page: 1` and reads `pages.items`.
- `src/components/list.tsx` holds the sortable `SortHeader`, the two empty states (`NoRecords` for an empty list, `NoMatches` with Clear filters) and the loading placeholder.
- A list page renders `SearchField` as the filter bar's `leading`, then `FilterBar` from `src/components/filter-bar.tsx`, then `PaginatedTable`. Filter options are fixed values, the unpaged region and plan lists, or `src/lib/list-options.ts` loaders that search and page the API (workspaces, accounts).
- The audit trail keeps cursor paging. Its filters and range live in the URL too, and `from`/`to` are built from the range badge at request time.

## Two sides: customer dashboard and admin dashboard

The app has two sides, routed in `src/app.tsx` (`src/main.tsx` only mounts it):

- the **customer dashboard** at `/` for customers: Home, Sandboxes (with Snapshots as a second tab), and a **Manage** group with API keys, Usage and Plan & Billing (`/plan`), in `src/pages/portal/`. The sidebar header is the workspace switcher (`src/components/workspace-switcher.tsx`): Workspace settings, every workspace the member belongs to (a check on the current one), New workspace… and, for instance admins, **Admin dashboard**. Workspace settings live under `/settings` in `src/pages/portal/settings/`, with General, Members and API keys (`/settings/api-keys`, only for those who may manage keys); `/team` redirects to `/settings/members`. Customers see region names, never slugs, and a workspace has exactly one region, so customer dashboard pages have no region selectors. `PortalRoute` loads the current organization, shows the pending or suspended banner, and hands `{org, can, reload}` to the pages through `usePortalOrg()`. The current organization is the one picked in the switcher (remembered in `localStorage`), otherwise the first.
- the **admin dashboard** at `/admin` for instance admins: Home (the Overview page), Workspaces and Users, then the groups **Compute** (Sandboxes, Servers) and **Manage** (Plans, Settings), in `src/pages/admin/`, `src/pages/servers/` and `src/pages/users/`. Workspaces replaced the old Customers pages (`/admin/workspaces`, `/admin/workspaces/:org`); `/admin/customers…` redirects there. `RequireAdmin` shows anyone else the not-found page.

Instance admins land on `/admin`; one who belongs to no organization is sent there from `/` too. Everyone else with no workspace is sent to `/onboarding`, where they create one; a user who has a workspace and opens `/onboarding` goes to `/`. The old admin paths (`/servers…`, `/clusters…`, `/nodes`, `/users…`, `/organizations…`) redirect under `/admin` for admins. Customers never see the words cluster, node or server: clusters are **regions**. People read **workspace** wherever the API and code say organization (`/v0/organizations`, `api.Organization`, `org`). A workspace has one plan in one region (a subscription the operator assigns); with none, the customer dashboard says the provider will enable one. There is no billing anywhere: usage is shown in vCPU-hours, GiB-hours and sandbox-hours only, and Plan & Billing just names the plan and its limits.

`InstanceProvider` (`src/lib/instance.tsx`) loads `/v0/instance` once: the name in the sidebar and whether sign-up is open (the `/signup` page and the link on `/login`).

## Onboarding and setup links

Sign-up creates only the account: `/signup` sends the new user to `/onboarding` with no workspace. Onboarding (`src/pages/onboarding/`) is outside the customer dashboard layout and uses the library's `CenteredLayout` with the logo and an account menu (signed in as, sign out). Its form creates the first workspace and opens the short `/onboarding/getting-started` carousel (`src/components/carousel.tsx`). When sign-up is closed and the visitor has no setup link, onboarding only says to ask the operator for one.

A setup link is a public page at `/setup/<token>` (`src/pages/setup.tsx`): it asks `POST /v0/setup-links/check` with the token in the body for the plan and region names, then signs the visitor up with the token (or lets a signed-in visitor continue). Onboarding receives the token in router state, never in the URL or `sessionStorage`, and passes it as `setup_token` when creating the workspace; a reload of onboarding loses it. Instance admins create and revoke links on the Workspaces page's **Setup links** tab (`src/pages/admin/setup-links.tsx`); the full URL is shown once, in a `SecretReveal`.

## Content Security Policy

The policy is `default-src 'self'`, with scripts, connections, images and fonts limited to this origin. In practice:

- no inline `<script>`, and no scripts from a CDN;
- `connect-src 'self'`, so the app can only call its own `/v0` API;
- fonts and other assets are bundled (`@fontsource-variable/inter` is imported from CSS), not fetched from a third party;
- inline `style` attributes are allowed, but style sheets and scripts from elsewhere are not.

Adding a third-party origin means changing the policy in `internal/webui/webui.go` and explaining why. Prefer bundling the asset.

## Documentation rendering

The Go server parses the two embedded documentation books at startup and exposes:

- the customer book: `GET /v0/docs` (nav) and `GET /v0/docs/<path>` (one page);
- the platform book: `GET /v0/platform` (nav) and `GET /v0/platform/<path>` (one page).

Each nav is built from that book's `_nav.md`, and each page has a title, description, markdown, previous and next. `src/pages/docs.tsx` is parametrized by book (`DocsPage` for the customer book, `PlatformDocsPage` for the platform book) and renders pages with `react-markdown` and `remark-gfm`. There is no `rehype-raw`, so raw HTML in markdown is not rendered as HTML. `src/lib/docs-markdown.tsx` supplies the heading ids (one `github-slugger` per page, the ids GitHub would produce), the headings for the `On this page` list, code blocks (the library's `CodeBlock`, with a copy button), GitHub-style alert blocks, and the link component. The typography, the page list and the `On this page` list are library components: `Prose`, `SideNav` and `TableOfContents`. `src/lib/docs-links.ts` resolves a relative markdown link against its book: a page under `docs/consumer/` becomes `/docs/...`, one under `docs/platform/` becomes `/platform/...`, a file elsewhere in the repository (such as `docs/design/`) becomes a GitHub link, and a URL stays external.

Both routes are outside `RequireAuth`, so the books are public. They use the library's `DocsLayout` (a header bar, the page list on the left, no inset card), not the admin dashboard's `SidebarLayout`; `src/components/docs-layout.tsx` is parametrized by book too, shows "Docs" or "Platform docs" in the header, and gives an instance admin a link to the other book. The customer dashboard's Docs link opens `/docs`; the admin dashboard's opens `/platform`.

## Add a page

1. Add the route in `src/app.tsx`: inside the `Portal` route for a customer dashboard page, inside the `/admin` route for an admin dashboard page. Public pages (like the docs) go outside `RequireAuth`. Add its URL builder to `src/lib/routes.ts` and use that everywhere. Import the page directly: pages are in the entry bundle, so moving between them never waits for a download, and a page draws its header straight away while only its data shows a placeholder. Keep a page's `PageHeader`, tabs and section headings outside its loading state, as `src/pages/portal/keys.tsx` does. The documentation is the one page loaded on demand (`React.lazy` in `src/app.tsx`), because its markdown renderer is large.
2. Add a sidebar item in `src/components/portal-layout.tsx` or `src/components/console-layout.tsx`. Both fill in `AppShell` (`src/components/app-shell.tsx`), which holds the logo, Docs and the account menu.
   Build the page from `@harlew-dev/ui` components (`PageHeader`, `Table`, `Stat`, `ErrorNotice onRetry`, charts from `@harlew-dev/ui/chart`, …). If a piece is missing, add it to the library and re-vendor it (below) rather than writing a component in this app: `src/components/` only holds Lewbox's own wiring (layouts filled in, the account menu, status badges, the sandbox and key tables, the key expiry picker, limit meters, the usage chart).
3. Add a typed function to the resource's module under `src/lib/api/` (`src/lib/api/client.ts` is the only module that calls `fetch`); its request and response types live in `src/types/`. Return the existing interfaces or add one there. Routes that act on one workspace take it as a workspace argument and build `/v0/organizations/${ref(org)}/...`; workspace-less calls use the operator all-workspace routes where one exists. Delete calls return `Promise<void>`: the API answers `204` with no body, so a page refreshes its list after one instead of reading the response.
4. Use `useLoad(key, loader)` for reads (`every` polls in the background only while something is pending; `refresh()` reloads without dropping the data) and `useAction` from `@harlew-dev/ui` for changes. They handle loading, errors and toasts. Keep a list's state in the URL with `useListState` (`src/lib/use-list.ts`) and `src/lib/list-query.ts`, and give it `FilterBar`, `SearchField` and `PaginatedTable` as above.
5. Add a test next to the page. `src/test/render.tsx` has `stubAPI` (a routed `fetch` stub that records each call and its URL; it answers `/v0/profile` with the given user and organizations and `/v0/instance` with a closed instance), `renderAt` (the app's providers around your routes) and `renderApp` (the whole app at a path). `src/pages/portal/keys.test.tsx` uses them. `src/lib/api.test.ts` covers the client itself.
6. If the page is documentation, add it to the right book's `_nav.md` (`docs/consumer/` or `docs/platform/`) so it appears in that nav, set its `order` and `section` front matter, and link it with a relative `.md` path.

## Tests

```bash
make test
```

This runs `gofmt`, `go vet`, the Go tests under the race detector, the web typecheck (`tsc --noEmit`), ESLint and the Vitest suite. `make check` runs only the static checks (`gofmt`, `go vet`, the typecheck, ESLint). ESLint enforces the boundaries this page describes: `fetch` only in `src/lib/api/client.ts`, page paths only from `src/lib/routes.ts`, and the React hooks rules. The web tests run in jsdom with Testing Library; test files sit next to the code as `*.test.ts` or `*.test.tsx`. `make test` installs dependencies first and does not need a production dashboard web UI build.

## Browser smoke tests

`web/e2e/` holds a small Playwright suite that runs against the real production build. It signs in as a bootstrap admin, visits the admin dashboard pages, creates a workspace through the UI and opens its customer dashboard home, then signs out; any page error, console error or CSP violation fails the test.

```bash
cd web && npx playwright install chromium   # once, into Playwright's own cache
make e2e-web
```

`make e2e-web` builds `bin/lewbox` (with the embedded dashboard web UI) and runs `npm --prefix web run test:e2e`, which starts its own server on a free loopback port with a fresh temporary database and stops it afterwards. Every run gets a new temporary directory and port, so two runs can happen side by side; it never reuses a server already listening. Nothing is installed by the target: run the `playwright install` line once per machine. Chromium is the only browser; there is no screenshot or trace unless a test fails (they land in `web/test-results/` and `web/playwright-report/`, both ignored). The suite is not part of `make test`, because it needs a browser.

## Update the component library

When you change the sibling UI checkout, re-vendor it:

```bash
make update-ui                 # UI_DIR defaults to ../ui
make update-ui UI_DIR=/path/to/ui
```

It builds the UI package, packs it into `web/vendor/harlew-dev-ui-<version>.tgz`, removes the old tarball, and runs the install that points `web/package.json` and the lockfile (including the integrity hash) at the new file. Commit the new tarball with the manifest and lockfile changes.
