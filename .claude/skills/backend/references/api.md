# API design

Read when adding or changing an endpoint, middleware or response shape.

The API is the only gate between untrusted input and the data. Every rule below exists because breaking it has caused a data leak, an enumeration oracle, a deadlock, a lost write or a migration outage somewhere. Follow them literally; where a rule says **Prefer**, deviate only with a written reason.

Names of routes, handlers, permissions, events and rate limits belong to `codebase/naming`. Auth and session, CSRF and origin, authorisation, API keys and token storage belong to `security/defaults`, `security/csrf-and-headers`, `security/authorisation` and `accounts/tokens`. Rate limits, quotas and CAPTCHA belong to `security/rate-limits`. Logging, metrics and timeouts at the server level belong to `production/observability`. Lists belong to `backend/api-lists`, persistence and migrations to `backend/database`, audit events and side effects to `backend/domain-events`. Test layout belongs to `testing/strategy` and `testing/api-tests`.

## When to use

- Adding or changing an endpoint, a middleware, or a response shape.
- Adding input validation, a public ID, a tenant scope or a capability field.
- Reviewing any of the above.

## References (read when the task touches them)

- [api/status-codes.md](api/status-codes.md) - the full status table, error bodies, 404-vs-403, 409-vs-422, when 202. Read before choosing any non-200 answer.
- [api/input-validation.md](api/input-validation.md) - body decoding, query allow-lists, the shared text validator, enums, public ID parsing, tokens. Read when writing a handler that takes input.

Lists are in `backend/api-lists`, persistence in `backend/database`, audit events in `backend/domain-events`.

## 1. Request flow

Every request passes the same pipeline, cheapest and most general rejection first. **MUST** keep this order; each step relies on the one before.

```
1  Request context   client IP (trusted-proxy rules), a server-generated request ID (X-Request-ID on every response)
2  Security          security headers, Cache-Control: no-store; request deadline (e.g. 10 s);
                     on mutations: exact Origin, Content-Type: application/json (else 415)
3  Panic recovery    any panic -> the generic 500 with requestId
4  Router            method + path; unknown path -> JSON 404; known path, wrong method -> 405
5  Authentication    session cookie or bearer credential -> user (else 401); CSRF on cookie mutations (403)
6  Tenant            {tenant} in the path -> the caller's membership row -> tenant + role (else 404)
7  Permission        role grants <resource>.<action>? (else 403)
8  Limits            per-user budget and per-feature limit (429 / 503); anonymous routes: per-IP limit right after routing
9  Handler           allow-list query params / decode body -> validate (400 / 422) -> call the data layer
10 Data layer        query scoped by the tenant's internal ID, inside the request deadline; events in the same transaction
11 Respond           JSON in the fixed shape
```

- **Tenant before permission.** A non-member must get 404 (the tenant "doesn't exist" for them); only a member learns that something exists and they lack the right (403). Checking permission first leaks existence.
- **Handlers never build queries**; the data layer never reads the request. The handler passes typed, validated values plus the tenant's internal ID.
- **ALWAYS** pass the request's context/deadline into every data-layer call so a cancelled or timed-out request stops its queries.
- **Middleware is the only place** that puts the user, the tenant and the role on the request, through keys handlers cannot forge (e.g. unexported context keys).
- **Unknown `/api/*` paths are the API's JSON 404**, never the web app's HTML shell; a client that typos a path must get a parseable error.

## 2. Response and error shape

- Responses are JSON, field names `camelCase`, timestamps RFC 3339 in UTC (`2026-10-30T12:00:00Z`), the record's public ID as `"id"`.
- **Errors are always** `{"error": "<human sentence>"}`, plus `"field": "<bodyKey>"` when exactly one input field is at fault:

  ```json
  {"error": "Name must be 1-100 characters.", "field": "name"}
  ```

  `field` is the exact JSON key the client sent, so the form can attach the message to its input.
- **A route may add documented, machine-readable extras** (`{"error": "...", "suspended": true}`, a list of the blocking records) - never free-form debug data.
- **A 500 answers only** `{"error": "Something went wrong. Please try again.", "requestId": "req_..."}`. The cause goes to the log under that ID. **NEVER** put an exception message, SQL, stack or upstream response in a body: it leaks schema and internals, and attackers mine it.
- The request ID is always the server's own, never echoed from the client or a proxy (a client-chosen ID could collide with or impersonate another request in the logs).
- Success: `store` 201 with the record, `update` 200 with the record, `destroy` 204 with no body, `show` 200 with the record, `index` 200 with the list envelope (see `backend/api-lists`).
- **Prefer** a PATCH body carrying the whole editable representation (all editable fields): one validator for create and update, no ambiguity between "absent" and "null".
- Lists inside a record are `[]` when empty, **NEVER** `null`. Clients then never need a null check before `.length` or a loop.

## 3. Status codes: one fixed meaning each

| Code | Means only |
| - | - |
| 200 / 201 / 204 | Read or update / created (with the record) / done, nothing to return |
| 202 | Accepted: the work happens later (an email from a listener), or the answer must be identical whatever exists (a reset request for any valid email) |
| 400 | The request can't be read: malformed JSON, unknown or mistyped field, oversized body, unknown/repeated/malformed query parameter, a cursor that isn't one of this list's rows |
| 401 | Not authenticated: no or expired session, wrong sign-in credentials |
| 403 | Authenticated and the target is visible, but not allowed: missing permission, bad Origin/CSRF, suspended account |
| 404 | Not found, not yours, or a malformed ID - one identical answer |
| 405 | Known path, wrong method |
| 409 | Input is fine but the current state forbids it (last owner leaving, already enabled, already taken) |
| 415 | A mutation without `Content-Type: application/json` (a body-less DELETE is exempt) |
| 422 | Parsed but invalid: a rule on a value (`field` set), or a quota reached (no `field`) |
| 429 | This caller is rate limited; `Retry-After` in seconds |
| 500 | Our fault; generic message + `requestId` |
| 503 | A dependency is down, a limit shared by everyone is reached, a feature is switched off, or the server is draining; `Retry-After` |

- **NEVER** reuse a code for a different meaning (e.g. 401 for "wrong current password" while signed in - the client would treat the session as dead and sign the user out; that is 422 with `field: "currentPassword"`).
- Full decision rules, edge cases and body examples: [api/status-codes.md](api/status-codes.md).

## 4. The same-answer 404

**MUST** answer a missing record, another tenant's record and a malformed ID with the **same status, body and headers**: `404 {"error": "Not found."}`.

- Different answers ("forbidden" vs "not found") let anyone probe which IDs exist in other tenants.
- Scope the lookup itself (`WHERE public_id = ? AND tenant_id = ?`), so "not yours" is literally "no row". **NEVER** fetch by ID and then compare the owner in code - one forgotten comparison is a cross-tenant leak.
- A record of another tenant **you also belong to** is still 404 under this tenant's path.

## 5. Strict input

- **Bodies:** cap the size (**Prefer** 16 KiB; raise per route only with a reason), require exactly one JSON object (no trailing data, no array), **reject unknown fields** (400). Unknown fields are how mass-assignment bugs start (`"role": "owner"`, `"tenantId": ...`), and rejecting them catches client typos instead of silently ignoring them.
- **Query parameters:** each handler names the parameters it accepts; anything else, a repeat, or a malformed value is 400.
- **Nothing is coerced.** `"2"` is not `2`, `+2`, ` 2` and `1e3` are not page numbers, `"true"` is not `true`. Coercion hides client bugs and creates parser differentials.
- **One shared text validator** for every human-typed string: trim, length in characters (not bytes), valid UTF-8, no control characters, no invisible formatting characters (bidi overrides, zero-width), line breaks and tabs only in multi-line fields. A new field can't forget a rule it gets for free.
- **Enums** are closed sets checked server-side (`status` in `Planned | In progress | Completed`); unknown is 422 with `field`.
- **The tenant comes from the path**, never the body; the server never accepts an ID it can derive.
- **Tokens (invitation, reset, verification links) go in the JSON body, NEVER the URL path or query.** URLs end up in access logs, proxy logs, browser history, analytics and `Referer` headers. A link token is checked by a named action: `POST /api/invitations/check {"token": "..."}`.
- Details and the validator's exact rules: [api/input-validation.md](api/input-validation.md).

## 6. Public IDs, tenancy and capabilities

### Public IDs

- Every record a user can open, link or search has a **public ID**: a type prefix + `_` + 14 base62 characters (`prj_j292s2S2j7Qx4B`, about 83 random bits). Internal numeric IDs stay inside the server (joins, foreign keys, sort tie-breaks) and **NEVER** appear in a request or response: sequential IDs reveal volume and invite guessing.
- **The database generates it** (a column default calling a `public_id('prj')` function), with a `CHECK` on the format. Application code never generates IDs, so every insert path (API, factories, seeders, manual SQL) gets one the same way. Inserts read it back (`RETURNING`).
- **Shape is checked before any query**: wrong prefix or shape is the 404 from section 4 without touching the database.
- Prefixes are 3 lowercase letters, unique per type; the catalogue lives with `codebase/naming`.

### Tenant scoping through membership

- A tenant (workspace, organisation, team) is read **only** through the caller's membership row: `JOIN memberships m ON m.tenant_id = t.id AND m.user_id = ?`. No membership, no row, 404.
- Child data is scoped by the tenant's **internal** ID handed down by the tenant middleware: `WHERE p.public_id = ? AND p.tenant_id = ?`.
- Cross-tenant reads (an operator dashboard) are a separate, explicitly named set of queries reachable only behind operator authentication. **NEVER** add an "unscoped" flag to a normal query.

### Permissions and capabilities in responses

- Permissions are `<resource>.<action>` (see `codebase/naming`), granted by role in one server-side table.
- Every tenant response (the list included) carries what the caller may do, computed from the role at no extra query cost:

  ```json
  {"id": "wsp_2yEHYLwiwPVhLW", "name": "Acme", "role": "admin",
   "permissions": ["project.destroy", "project.store", "project.update"],
   "assignableRoles": ["member", "viewer"], "canLeave": true}
  ```

- `permissions` sorted, lists `[]` for none. A derived capability that needs data (`canLeave`: false for the only owner) is read **in the same query** as the role.
- The UI shows, hides and disables from these fields and never re-implements role logic. The server still enforces every permission on every request; capabilities are a hint, not a gate.

## Pre-merge checklist

Endpoint
- [ ] Route, handler, permission and event names follow `codebase/naming`; the route is in the one route registry.
- [ ] Middleware order: auth -> tenant (404) -> permission (403) -> limits -> handler. Creating rows has a per-user limit; anything unbounded has a quota.
- [ ] Body capped, unknown fields 400, query params allow-listed, nothing coerced; text through the shared validator; enums closed.
- [ ] No token, secret or personal data in a path or query string.
- [ ] Path IDs are public IDs, shape-checked before any query; missing / not yours / malformed give one identical 404.
- [ ] Errors are `{error, field?}`; 500 carries only the generic message and `requestId`; every status code matches its single meaning.
- [ ] Tenant responses carry `permissions` and capabilities; every list field is `[]`, never `null`.

Tests (see `testing/strategy` and `testing/api-tests`)
- [ ] Success, validation (422 with `field`), 401, non-member (404), another tenant's record (404), each role allowed/denied, and the event written.
