# Data loading and mutations

Read when a page loads API data or runs a mutation.

How a page reads display data and how every create, update, delete and named action runs, in any framework. Page and route structure is `frontend/ui-routing`; list state in the URL is `frontend/ui-lists`; forms and dialogs are `frontend/ui-forms`; CSRF and sessions are `security/csrf-and-headers`.

## When to use

- Anything that displays API data, polls, or must refresh after a change.
- Any create/update/delete/action button, and where its error and success go.
- Writing effects, subscriptions or timers; "it only happens in dev" bugs.

## Reference files

| Read | When |
| --- | --- |
| [ui-data/data-loading.md](ui-data/data-loading.md) | Anything that displays API data, polls, or must refresh after a change |
| [ui-data/mutations.md](ui-data/mutations.md) | Any create/update/delete/action button, where its error and success go |
| [ui-data/dev-double-render.md](ui-data/dev-double-render.md) | Writing effects, subscriptions, timers; "it only happens in dev" bugs |

## 1. Data loading

- **ALWAYS read display data through one cached resource hook/composable** keyed by `[path, userId]` (the user ID stops one account seeing another's cache). Its contract:

  | Field | Meaning | Render |
  | --- | --- | --- |
  | `data` | last loaded data, **kept while a new path loads and if the new request fails** | the content |
  | `loading` | nothing loaded for this path yet | skeleton |
  | `error` | the load failed (API message) | error notice with **Retry**, beside the kept data |
  | `missing` | the API answered 404 | "not found" |
  | `refreshing` | revalidating in the background | nothing (or dim if the key changed) |
  | `refresh()` | reload | Retry, after a mutation |

- **On a key change, keep the previous data visible, dimmed, with `aria-busy`**, never blank the page.
- **NEVER add a Refresh button.** Data refreshes on window focus, after a mutation, and by polling **only while something is pending** (an interval function returning 0 once nothing is "Sending…"). The only reload button is Retry on a failed load.
- **Retry automatically only server errors and network failures** (twice). **NEVER retry a 4xx**: a 403/404 won't change and a 429 spends more of the rate limit.
- **NEVER fetch in a lifecycle effect** (`useEffect`, `onMounted`, `onMount`). It races (a slow old response overwrites a newer one), duplicates under dev double-mount, has no cache, dedupe or focus refresh.
- **After a mutation revalidate every cached key of that resource** (lists, counts, single records): one change can move a record between pages and filters. **After a delete** drop the record's `show` key without refetching (Back shows "not found", not stale data), then revalidate the lists. **After sign-out or account deletion** navigate away first, then clear the whole cache, infinite lists included.

## 2. Mutations

- **ALWAYS run mutations through one action hook** returning a result union, never hand-written `try/catch/finally`:

  ```
  save = useAction(input => api.projects(tenantId).store(input))
  result = await save.run(form)   // { ok: true, value } | { ok: false }; never throws
  save.busy     // true at once, until settled         -> logic (refuse to close the dialog)
  save.loading  // true once busy lasts 200 ms, then shown >= 400 ms -> spinner, disabled fields
  save.error    // last failure, with the request ID    -> inline error notice
  ```

- **`run` ignores calls while one is in flight** (double click = one request) and **awaits everything the action awaits, including the navigation that ends it**, so the button keeps spinning until the next page has loaded.
- **Where errors go:** form → error notice below its action row; error naming a field (`error.field`) → under that field; button with no fields → error toast; failed load → notice with Retry beside kept data; inside a dialog → stays in the dialog with the typed values; 401 → login with `?next=`.
- **Every success is a toast** ("Project created."), not a `done` state or inline banner. A frequent, reversible action (archive, move, delete into a trash) runs at once and its toast offers **Undo**; irreversible, shared or bulk actions confirm first. If the action navigates out of the layout that hosts the toaster, pass the message in navigation state and show it on arrival.
- **A 5xx shows its request ID** ("Reference: req_…", selectable) under the error, so a user can quote it and support can find the log lines.

## 3. Dev double-render discipline

- **Rendering is pure; every effect cleans up what it set up** (listeners, timers, observers, subscriptions) and **never assumes it runs once**. Dev modes mount → unmount → mount (React StrictMode), HMR and keep-alive remount components. Keep strict mode on; judge timing and animation on the production build.

## Pre-merge checklist

- [ ] No fetch in an effect; data reads go through the resource hook.
- [ ] Every async UI handles pending, success, failure (with Retry or inline error) and empty.
- [ ] Previous data stays visible (dimmed) on key change and on refresh failure.
- [ ] No Refresh button; polling stops when nothing is pending; 4xx not retried.
- [ ] Mutations go through the action hook; double submit impossible; caches revalidated (delete drops `show`; sign-out clears all).
- [ ] Success toast; error in the right place; 5xx shows its reference.
- [ ] Effects clean up; works under dev double-mount.
