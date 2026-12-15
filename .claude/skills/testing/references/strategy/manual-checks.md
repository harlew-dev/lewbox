# Manual demo and failure checks

Read this when you finish a user-visible change and need to walk it by hand, or when you write the project's manual testing doc.

Keep a **numbered manual demo** in the project's testing doc. Walk the relevant steps for every user-visible change and capture screenshots for the handover. A generic skeleton:

1. Sign in with the demo account. You land on the newest tenant's dashboard, with correct counts.
2. Create a record: the button shows a spinner and blocks double submits, and the new record shows first.
3. On the list: search, filter, sort by column headers, page through (seed volume data first). The URL keeps the state. Reload and back/forward restore it.
4. Open a record, edit it, reload: the change persisted.
5. Account settings: change your name (the account menu updates), sign out other sessions, sign out.
6. Create a second tenant (it opens empty) and switch between them.
7. Register another account through the emailed code. It can't see the first account's tenant (its URL shows not found). Signing up again with the same email shows the same page, and the inbox gets "you already have an account" instead of a code.
8. Signed out, open a signed-in URL: you land on login and return there after signing in.
9. At 390 px: navigation, search, paging and editing all work.
10. Any feature-specific flows (admin actions, CAPTCHA with the provider's test keys, feature flags on and off).

**Failure checks** (also in the doc, walked when touching data loading, errors or sessions):

- Run the API and frontend separately, then stop only the API. A signed-in reload shows the "can't reach the server" retry screen. Restart the API and Retry recovers.
- A 500 shows "Reference: req_…" in the UI, and the same ID appears on the server's failure log line and access line.
- During a background refresh failure, the page keeps its data and shows an error with Retry.
- An expired session redirects to sign-in, then back.
- Slow navigation shows a progress bar, lists show skeletons, and mutations show spinners with submission disabled.

**Volume check** for pages over growing tables: seed at volume, `EXPLAIN ANALYZE` the page's queries, and record the timings against the budget ([fakes-and-budgets.md#volume-checks-with-a-budget](fakes-and-budgets.md#volume-checks-with-a-budget)).
