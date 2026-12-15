# Rate limits and quotas

Read when adding an endpoint that creates rows, sends mail or checks a secret, or changing any limit or quota.

A rate limit slows how fast something happens; a quota caps how many rows can exist. Both are metered by default, counted after the CSRF/Origin check and before any side effect, and never reveal whether an account exists.

Related skills: `security/defaults` (input validation and the CSRF/Origin check that runs first), `codebase/naming` (the `<feature>:<counted-by>` vocabulary), `backend/api` (error shapes and status codes), `testing/strategy` (how the limit tests are written).

## When to use

- Adding an endpoint that **creates rows, sends email, checks a password or code, or is reachable signed out**.
- Adding, changing or removing a rate limit, a quota or a CAPTCHA challenge.

## Reference files

| File | Read when |
| --- | --- |
| `references/rate-limits-and-quotas.md` | Adding or changing any limit or quota. It has the full order, response shapes, storage, starting values and a step-by-step recipe. |
| `references/captcha-and-bot-defence.md` | Wiring a provider, a 428 flow, the client widget or edge bot rules. |

## 1. Rate limits and quotas

Four layers:

- a **budget** on every signed-in request (applied automatically by the session middleware);
- **feature limits** on routes that create rows, send mail or check secrets;
- **quotas** on how many rows can exist;
- **concurrency caps** on CPU-heavy work such as password hashing.

Page floods belong to the edge.

- **MUST** name limits `<feature>:<counted-by>` (`auth:per-ip`, `project:per-user`, `register:global`) and declare them in one registry, checked by a test.
- **MUST** count signed-in traffic by **user**, signed-out traffic by **IP** (IPv6 by its **/64**), mail triggers by **email**, and floods by `global`. NEVER count signed-in users by IP, because one office would lock itself out.
- **MUST** count **after** the CSRF/Origin check (so other sites can't spend a victim's budget) and **before** any side effect (so a 428/429 changed nothing). Per-subject limits come before shared ones, and a request stops at the first refusal.
- **MUST** count email-keyed limits for every address alike, registered or not, so a 429 never reveals an account.
- **MUST** write levels as `Above(n)` or `Never`, never a bare number. The challenge level (428, CAPTCHA) is always below the block level (429, or 503 "busy" for shared limits). Unsolved requests must never push a shared limit to block.
- **ALWAYS** send `Retry-After` (time left in the window). Record **one** `rate_limit.reached` event per limit per level per window, and increment a metric for **every** refusal.
- **Metered by default.** Opting a route out needs a written reason (recovery routes, self-reporting endpoints) and its own limits.
- **Quotas** are checked inside the insert's transaction **under a row lock** on the parent and answered with **422** and no field.
- **Operator spend is a limited resource.** Anything that costs money or shared capacity per request — paid APIs, LLM tokens, SMS, outbound email, heavy exports — gets a per-user or per-tenant budget and a global cap, checked before the call. Failures retry a bounded number of times, never without limit.
- Store security counters in the database or Redis (exact across servers). Keep in-memory counters for reads only. Key them `<name>:<HMAC-SHA256(rateLimitKey, subject)>` with a key derived from the app key, so the table holds nothing reversible (a plain SHA-256 of an email or IP is reversed by hashing candidates).

## 2. CAPTCHA and bot defence

CAPTCHA is a pressure valve on a rate limit, not a gate on every form.

- **MUST** challenge only above a limit's challenge level, below its block level, and only on routes that opt in with an action (login, sign-up, reset request, invitation).
- **NEVER** challenge a page with a token in its URL (reset, invite, block links), because the third-party script would read it. Never challenge GETs, the admin door or the machine API.
- **MUST** verify server-side:
  - check `success`, that `hostname` equals your origin's host, and that `action` equals the route's action;
  - use a 5 s timeout, no redirects, and a capped response read;
  - verify one token per request, before any side effect.
- **MUST fail closed:** while the provider is unreachable, requests above the challenge level get 503. Below the level, the provider is never contacted.
- **Provider-agnostic interface** (Turnstile, hCaptcha, reCAPTCHA): `siteKey`, `verify(token, action, ip)`, `cspOrigins`. Load the widget lazily on a 428 only.
- **Production MUST refuse published test keys.** `CAPTCHA_PROVIDER` must be set explicitly, to a provider or `off`.
- Floods, scraping and page abuse go to the edge (WAF, bot rules). Lock the origin to the CDN, and exclude the machine API from challenges.

## Pre-merge checklist

- [ ] Every signed-in route is metered by default. Each unmetered route has a written reason and its own limits.
- [ ] Every route that creates rows, sends mail or checks a secret has a `<feature>:<counted-by>` limit, counted after CSRF and before side effects.
- [ ] Email-keyed limits treat every address alike. No response or timing reveals whether an account exists.
- [ ] Every unbounded table has a quota checked under a row lock (422).
- [ ] Anything costing money or shared capacity per request has a per-user/tenant budget and a global cap checked before the call, with bounded retries.
- [ ] 429/503 carry `Retry-After`. `rate_limit.reached` is written once per window, and a refusal metric is counted.
- [ ] CAPTCHA is wired with server-side verification (hostname + action), fails closed, never appears on token pages, and production refuses test keys.
- [ ] Edge protection covers page floods. The origin is locked to the CDN, and the machine API is excluded from challenges.
