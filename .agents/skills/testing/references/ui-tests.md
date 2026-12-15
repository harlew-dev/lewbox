# UI tests

Read when testing a component, page, hook or the API client, or setting up the frontend or e2e harness.

A component test proves what a role can see and which requests a page sends; an end-to-end run proves the built product, its headers and its whole flow work together. Both fail silently in different ways: a component test that queries by text passes while the control is unreachable by keyboard, and an e2e run against the dev server never sees the CSP.

## When to use

- Writing or reviewing component, page, hook or API-client tests, or building the frontend harness for a new stack.
- Writing or debugging a browser test for a user flow, or setting up the e2e harness.
- Adding a page state, a role-specific view, a form, a dialog or a list that must behave.
- A failing or flaky frontend or e2e test.

Read `testing/strategy` first for what is worth testing. Isolating e2e ports and databases: `testing/test-databases`.

## References

| File | Read when |
| --- | --- |
| [ui-tests/frontend-unit.md](ui-tests/frontend-unit.md) | Layout and setup, the API stub table, queries by role, what every component and page test covers, fake timers |
| [ui-tests/e2e.md](ui-tests/e2e.md) | The server under test, test data, mail, waiting, screenshots, what the suite covers, running it |

## 1. Frontend unit tests

- Tests sit beside the code and run in a DOM environment. Shared setup cleans up after each test.
- **One API stub table** keyed by `"METHOD url"` (exact URL, then path without query, then `"*"`). A list of replies is used in order, last repeating. A reply can wait on a `gate()` (to assert pending states) or fail as a network error. **Unmatched requests get a 404 naming the missing stub.** The stub records what was sent (method, URL, body, CSRF token).
- **Query by role and accessible name** (`getByRole("button", { name: "Save" })`). Assert behaviour (text, `aria-*`, disabled, focus, navigation, requests sent), never styling.
- Pure helpers get table-driven tests. The typed API client gets **type-level tests** asserting wrong paths and queries fail to compile (`// @ts-expect-error` or the language's equivalent).
- **Fake timers** for debounces, delays, minimum spinner times and toasts. NEVER real sleeps.
- **Render each page per role:** what a role may not do is absent, and **no request is made** for data it may not read.
- **User-supplied text renders as text:** a `<script>` or `<h1>` in a name shows literally.
- Every data view covers **pending, empty, failure with Retry, and retry success**. Every mutation covers pending (one request however many clicks), refusal kept in the form with its field error, and success.

A client-side copy of a server allow-list gets its own test that reads the server's source: `testing/api-tests` (contract drift).

## 2. End-to-end tests

- **Run against the real built server** (production build, same binary and asset pipeline) on **its own port and its own database**, rebuilt from scratch at each run's start. Never against the dev server: it lacks the production headers, CSP and page gating.
- **Concurrent runs MUST be isolated:** a port lock is taken before building, the database is named after the port (`app_test_<port>`), and `E2E_PORT=auto` picks a free one. Two runs in one checkout share build output, so each agent uses its own worktree.
- **Unique users and data per test** (`e2e-<timestamp>-<n>@app.test`). No reliance on seed data. Clean up what you created.
- **A real mail catcher** (e.g. Mailpit) receives real SMTP; tests read codes and links through its API, finding their mail by their unique recipient.
- **Any page error or CSP violation fails the run.**
- **Wait on conditions** (URL, element, network response, retrying assertion). NEVER `sleep`.
- Save **desktop and mobile screenshots** of key screens as artifacts.

The port lock, the preflight and the per-port database are `testing/test-databases`'; the test-side detail is in [ui-tests/e2e.md](ui-tests/e2e.md).

## Pre-merge checklist

- [ ] Frontend: role, pending, empty, failure and retry states. No request without permission. User text renders as text. Absence assertions inside collapsed UI open it first.
- [ ] User flow: e2e on an isolated port and DB, no page errors or CSP violations, screenshots saved.
