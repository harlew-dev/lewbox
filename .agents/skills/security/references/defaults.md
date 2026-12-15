# Security defaults

Read before any endpoint or flow change.

These are defaults, not features: they apply to every endpoint, page and job without anyone asking. Most rules exist because an attacker only needs the one place you forgot.

Out of scope here (see the named skills): rate limits and quotas, CAPTCHA/challenges (`security/rate-limits`); admin dashboards and admin step-up (`security/admin-console`); monitoring and alerting (`production/observability`, `production/alerting`); privacy, retention and compliance (`security/privacy`); email delivery (`production/email`); serving the web app and CSP hashes (`production/web-delivery`). Naming of permissions and events is owned by `codebase/naming`; status codes and error bodies by `backend/api`; how to test these rules by `testing/strategy` and `testing/security-tests`.

## When to use

- Adding or changing any endpoint, especially a mutation or anything signed out.
- Writing SQL, HTML/email templates, log lines, error messages or caches.
- Adding a config variable or a production default.
- Writing docs or a PR description that says the app "has" a security feature.

Sessions, passwords and second factors are `accounts/sign-in`; CSRF, Origin, headers and CSP are `security/csrf-and-headers`; roles, permissions and fresh proof are `security/authorisation`; API keys, emailed codes, link tokens and redirects are `accounts/tokens`; existence and state leaks are `accounts/enumeration`.

## Reference files

| File | Read when |
| --- | --- |
| [defaults/output-logging-and-caching.md](defaults/output-logging-and-caching.md) | Writing SQL, HTML/email templates, log lines, error handling, or client/server caches |
| `security/csrf-and-headers` | Writing the request security middleware, the API client's CSRF handling, response headers, CSP, or request size/time caps |
| `security/authorisation` | Adding a role, permission, tenant-scoped route, membership change, or any write that depends on who may do it |
| `accounts/tokens` | Creating any random token, emailed link, short verification code, API key, or deciding hash vs HMAC vs encryption for a stored secret; links and redirects |
| `accounts/enumeration` | Any signed-out endpoint that takes an email/username/ID, or any response that could differ for "exists" vs "doesn't" |
| `accounts/sign-in` | Sessions, login/logout, password storage, password change/reset, second factors, email change |

## 1. Secrets at rest: store digests, compare in constant time

- **ALWAYS** generate tokens from the OS CSPRNG (`crypto/rand`, `secrets`, `crypto.randomBytes`, `random_bytes`), at least **256 bits**, encoded base64url. NEVER `Math.random`, UUIDv1/v4-as-secret, timestamps or incrementing IDs.
- **NEVER** store a bearer secret (session token, reset/invite link token, API key) in plaintext. Store **SHA-256 of the whole token** and look up by digest. A database leak then yields nothing usable.
- **Short codes** (6-digit email codes, recovery codes) MUST be stored as **HMAC-SHA256 under a server key**, not a plain hash: there are only 10^6 six-digit codes, so a plain hash is reversed instantly. See `accounts/tokens` (`tokens-and-codes.md`).
- **Secrets you must read back** (TOTP seeds) MUST be encrypted (AES-256-GCM) under a key derived from the app key, with the owning row's internal ID as associated data, so a value copied to another row fails to decrypt.
- **ALWAYS** compare secrets, digests and codes in constant time (`hmac.Equal`, `crypto.timingSafeEqual`, `hash_equals`, `secrets.compare_digest`). NEVER `==`.
- Every secret and code is **single-use where possible, short-lived, and attempt-capped** (e.g. 5 wrong tries, then the code/challenge is deleted).

## 2. Injection and XSS basics

- **SQL:** every value through placeholders/bound parameters (`?`, `$1`) via the query builder. NEVER concatenate or interpolate input into SQL text. Identifiers that vary (sort columns, directions) come from a fixed map keyed by an allowlisted input value. `LIKE` input escapes `%`, `_` and `\`. See `backend/database`.
- **HTML:** use the framework's autoescaping templates/JSX. **NEVER cast to "safe"**: `dangerouslySetInnerHTML`, `v-html`, `{@html}`, `innerHTML`, `template.HTML`, `|safe`, `{!! !!}`, `mark_safe`. If rich text is a product need, sanitise server-side with an allowlist sanitiser and test it.
- **Email:** HTML templates with autoescaping (e.g. Go `html/template`, never `text/template` for HTML); escape every name; **never put user data in mail headers** (header injection; misleading subjects). Fixed subjects.
- **URLs in output:** only `https:`/relative links you built; never render a user-supplied URL as `href` without scheme validation.
- **Strict input:** reject unknown JSON fields (400), validate lengths, trim, and reject invisible/control/bidi formatting characters in names that other people will see.
- No shell, `eval`, or dynamic `require/import` with input.

## 3. Logging and errors

- **NEVER log request contents**: path, query string, headers, cookies or body. They hold link tokens, CSRF tokens, API keys, searches and emails. The access log records the **matched route pattern** (`/api/projects/{project}`) or a fixed page label, never the raw path.
- **Errors are scrubbed** before logging or storing: database and SMTP errors quote typed values and emails. Log through one helper that scrubs (`errorAttr(err)`), never the raw error. Scrubbing is a backstop: NEVER build an error or panic message from a secret.
- Public 500s say only "Something went wrong" plus the request ID. The request ID is always server-generated, never taken from the request.
- Never log or emit in events: passwords, hashes, tokens, codes, keys, TOTP seeds, recovery codes, Idempotency-Keys.
- Client-side error reports send the route pattern, never `location.href`.

Detail: [defaults/output-logging-and-caching.md](defaults/output-logging-and-caching.md).

## 4. Server-rendered and cached data

- **No user data in server-rendered or prerendered HTML** unless that response is `no-store` and per-user. Prerendered/static pages are built without a session.
- **NEVER cache user data in module-level/global variables** on the server or the client. A module-level variable in a server process is shared by every request; in an SPA it outlives sign-out.
- **Every client cache key includes the user ID** (e.g. SWR/TanStack Query key `[path, userId]`), so one account never sees another's cached data on a shared browser.
- On sign-out or account deletion, navigate away then **clear the whole client cache**.
- API responses and the app shell are `no-store`. CDN/proxy caches never cache authenticated responses.

## 5. Production configuration: refuse to start when insecure

The server validates config at boot and **exits with a message naming the setting** when production is insecure. Never "warn and continue". Examples:

- App origin not `https://`; database TLS not verifying the certificate (`sslmode=verify-full`); missing or short app key.
- SMTP without TLS; a dev/log mailbox (it stores working links); debug or demo seed enabled.
- Placeholder legal/template content still marked as boilerplate.
- A feature that depends on another that is off (e.g. email verification on with mail off).
- Destructive dev commands (`migrate-fresh`, reset) refuse when the environment is production.

Secrets come from the environment/secret store, never the repo. Never log config values that are secrets, or their digests. See `production/config`.

## 6. Dependency hygiene

- **NEVER silence the type checker** with `any`, `as unknown as T`, `@ts-ignore`, `# type: ignore`, `interface{}` casts or equivalent to make a dependency "work". Fix the version or the types; types are part of the security boundary (they're what stops a raw ID or unsanitised string from reaching a sink).
- **Preserve lockfiles**; commit them; never delete and regenerate one to dodge a conflict.
- Run the dependency audit on any dependency or auth change. Every compatibility override (`overrides`, `resolutions`, `replace`) is written down with why.
- New dependencies on the request path or in auth need a reason; prefer the standard library for crypto.

## 7. Claims

- **Don't claim a security feature exists until it is implemented and tested.** No "supports SSO", "encrypted at rest" or "passkeys" in docs, UI copy, PRs or README until the code exists and a test proves the boundary.
- Keep a short "Not implemented" list in the security docs (e.g. passkeys, OIDC, staff overrides), so readers don't assume.
- Each rule above that a regression could silently break gets a test named after the property (e.g. `TestSignUpLooksTheSameForATakenEmail`, `TestEveryMutationNamesAPermission`). See `testing/strategy`.

## Pre-merge checklist

- [ ] SQL uses placeholders; no "safe" casts in templates; unknown JSON fields rejected; caps on body/headers/time.
- [ ] No request contents or raw errors in logs; 500s are generic with the request ID.
- [ ] No user data in prerendered/server-rendered output or module-level variables; cache keys include the user.
- [ ] New config validated at boot; production refuses insecure values.
- [ ] No `any`/unsafe casts added; lockfiles intact; audit run.
- [ ] Docs updated; nothing claimed that isn't tested. Rate limits for the new route checked against `security/rate-limits`.
