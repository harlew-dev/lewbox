# Tokens, codes, links and API keys

Read when creating a token, code, API key or emailed link, or a redirect that reads the URL.

Every bearer secret is generated from the OS CSPRNG, stored as a digest, compared in constant time, and shown once. Every emailed code or link is short-lived, single-use where possible and attempt-capped. The general "store digests" default is in `security/defaults`; key management needs a browser session and fresh proof from `security/authorisation`; the machine middleware branch is `security/csrf-and-headers`; mail templates and delivery are `production/email`; UI handling of a once-shown secret is `frontend/ui-secrets`.

## When to use

- Creating any random token, emailed link or short verification code.
- Adding API keys, personal access tokens, machine routes, scopes or idempotency keys.
- Building a link, a redirect, a `?next=` or a page that reads the URL.

## Reference files

| File | Read when |
| --- | --- |
| [tokens/api-keys.md](tokens/api-keys.md) | Adding API keys, personal access tokens, machine routes, scopes, or idempotency keys |
| [tokens/tokens-and-codes.md](tokens/tokens-and-codes.md) | Creating any random token, emailed link, short verification code, or deciding hash vs HMAC vs encryption for a stored secret |
| [tokens/links-and-redirects.md](tokens/links-and-redirects.md) | Building absolute links, the `?next=` allowlist, and showing text from the URL |

## 1. API keys and personal access tokens

- **Format:** `<app>_<kind>_<publicId>_<secret>` (e.g. `acme_pk_apk_8kQ2mZ1xT4bLwN_<43 base64url chars>`). The prefix makes leaked keys greppable by secret scanners; the public ID identifies the key in UIs and logs without revealing it.
- Store **SHA-256 of the complete credential** only; compare in constant time. Revocation clears the digest at once. No positive cache of valid keys.
- Sent only as `Authorization: Bearer <key>` over HTTPS. Never in URLs, bodies, cookies or a custom header alias.
- **Scopes** use the same permission names as roles; one key binds to one tenant; unknown scopes fail closed. A personal key's authority is **saved scopes intersected with the owner's live membership and role**, re-evaluated on every request.
- **The route decides** browser security (session + Origin + CSRF) or machine security (bearer + scope), never the presence of an `Authorization` header. Cookies have no authority on machine routes; keys have no authority on browser routes. Never fabricate a human session for a key.
- Key management is browser-session only, behind CSRF and fresh proof for creation/broadening. A key can never manage keys.
- **Expiry is explicit** at creation (finite or "never", never omitted); it can be shortened, never extended. **Quotas** on live keys per tenant and per user. Rotation is create, deploy, revoke.
- **Idempotency-Key** on creates: caller-generated, validated (e.g. 16-128 safe chars), scoped to credential + tenant + operation, kept 24 h, stored as a digest. Same input = replay the original response; different input = 409. Never log it.
- Writes re-authorise inside their transaction; revocation or demotion that commits first wins.

Detail: [tokens/api-keys.md](tokens/api-keys.md).

## 2. Emailed codes and links

- **Codes** (email verification, email change): 6 digits from the CSPRNG, **HMAC-SHA256 under a key derived from the app key**, 15-minute lifetime, 5 wrong tries then the code dies. Bound to the browser/session that started the flow (found by a cookie, never by email). Never in a URL, event or log; shown in the email as text, not a link.
- **Link tokens** (password reset, invitation, unsubscribe/block): 256-bit, SHA-256 digest stored, short life (reset: **30 minutes**, single use; invitation: 7 days, single use), the newest replaces the older one.
- A link token may appear in **its own page's path** (and in a `?next=` pointing at that page). It travels to the API **only in a JSON body**, never an API URL. Pages that hold one load nothing third-party and send a strict referrer policy.
- **Possession of a link proves possession of the link, not of the inbox.** Invitation links never verify an email.
- Send email from a background job after the response, so delivery work and timing never leak account existence.

Detail: [tokens/tokens-and-codes.md](tokens/tokens-and-codes.md).

## 3. Links, redirects and notices

- **Build every absolute link** (emails, redirects, OAuth callbacks) from the **configured app origin**, NEVER the request's `Host`/`X-Forwarded-Host`. A poisoned Host header otherwise mails your users a reset link to the attacker's domain.
- **`?next=` is an allowlist**, not a blocklist: accept only a path that starts with a single `/` (reject `//host`, `/\host`, anything with a scheme), stays on our origin after URL parsing, and matches a known signed-in route pattern with well-formed IDs. Everything else falls back to the default page. Use it only for navigation, never to submit anything.
- **Nothing from the URL is ever displayed.** A `?notice=` key maps to a fixed message in code (`account-exists` -> "You already have an account..."); unknown keys show nothing. Never render `?error=`, `?message=` or a name from the query.
- Pass state between auth pages (a typed email) in navigation state or the body, not the query string.
- Signed-out requests to signed-in pages redirect to login **before any HTML is sent**.

Detail and the allowlist pseudocode: [tokens/links-and-redirects.md](tokens/links-and-redirects.md).

## Pre-merge checklist

- [ ] New tokens: CSPRNG, >= 256 bits, digest stored, constant-time compare, expiry, single use. Short codes: HMAC, attempt cap.
- [ ] Links built from the configured origin; `?next=` through the allowlist; nothing from the URL rendered.
