# Sign-in, sessions, the account lock and MFA

Read when building sign-in, sessions, MFA, the account lock or a step-up check.

Sign-in is where an outsider first gets to guess. It must answer the same way to an unknown address, a wrong password and a malformed one, and it must reveal an account's state only after the caller has proved the password (and the second factor when one is on). The full principle and every observable channel are in `accounts/enumeration`.

Token and code storage is `accounts/tokens`; CSRF/Origin middleware and headers are `security/csrf-and-headers`; rate-limit and CAPTCHA mechanics are `security/rate-limits`; permission names are `codebase/naming`; mail delivery is `production/email`.

## When to use

- Building or changing sign-in, the second-factor step, MFA setup, recovery codes or sign-out.
- Adding or changing a session, a flow cookie or a step-up check.
- Adding the account lock or a rate limit on sign-in.
- Reviewing any flow that reveals whether an account is suspended, locked or unverified.

## Reference files

| File | Read when |
| --- | --- |
| [sign-in/sign-in-mfa-and-lock.md](sign-in/sign-in-mfa-and-lock.md) | Password storage, sign-in, the MFA step, revealing states, the account lock, TOTP, recovery codes, fresh proof |
| [sign-in/sessions.md](sign-in/sessions.md) | Session storage, cookies, CSRF token storage, rotation and revocation |

## 1. Passwords

Password storage is in [sign-in/sign-in-mfa-and-lock.md](sign-in/sign-in-mfa-and-lock.md): Argon2id parameters, length rules, the dummy hash, rehashing, hashing concurrency. Two rules that apply beyond sign-in:

- **NEVER** log, store, echo or put in an event a plaintext password, even a wrong one.
- A wrong *current* password while signed in is **422 with `field`**, never 401: clients treat 401 as "session expired" and sign the user out.

## 2. Sessions

- **MUST** be opaque server-side sessions: 32 random bytes, only the SHA-256 digest stored; `__Host-` cookie, `HttpOnly`, `Secure`, `Path=/`, `SameSite=Lax` (flow and admin cookies `Strict`); 30 min idle, 24 h absolute; at most ~5 per user under the user lock.
- **No JWTs for browser sessions:** they can't be revoked, and every rule below revokes.
- **NEVER** store the CSRF token in plaintext: derive it as `HMAC(csrfKey, rawSessionToken)` (preferred) or store a digest.
- **Rotate** on sign-in, MFA sign-in, sign-up completion, password change and email change. **Revoke every other session** on password change/reset, email change and MFA enable; all of them on suspension and deletion. Logout deletes the row, not just the cookie.
- **NEVER** put session or CSRF tokens in `localStorage`, `sessionStorage`, URLs, logs or analytics.
- Recovery routes (logout, sign out others, change password, MFA off, new recovery codes) skip the per-user write budget; "sign out others" is limited **per session**.

Detail: [sign-in/sessions.md](sign-in/sessions.md).

## 3. Sign-in, the MFA step, and states

- **MUST** answer unknown email, wrong password, malformed email and an over-long password with the **same 401** "Email or password is incorrect."
- **MUST** run one full password hash on every attempt: unknown addresses verify against a **dummy hash** made at startup with the same function and current parameters.
- **MUST** fetch only the hash before verifying, with one fixed-shape query. MFA, suspension, lock, verification and admin role are read **after** the password is right.
- **ALWAYS** record `auth.login_attempted` on every path with the same insert shape.
- **ALWAYS** rehash on a successful sign-in when the stored parameters are below current.
- MFA on: the right password creates **no session**, only a challenge (256-bit, digest stored, 5 min, 5 tries, `Strict` cookie) and `{mfaRequired: true}` (an accepted leak: the password was right). The code step creates the session.
- **States are revealed only after full proof** (password, plus code if MFA is on), in this order: suspended → 403 `{suspended: true}`; locked → 403 `{locked: true}` + owner notice; unverified (required mode) → a session that every non-allow-listed route answers 403 `{verificationRequired: true}`.
- `createSession` refuses suspended users under the user lock as a backstop; the session lookup excludes them too.

Detail: [sign-in/sign-in-mfa-and-lock.md](sign-in/sign-in-mfa-and-lock.md).

## 4. The account lock

- After too many failures for a typed address (e.g. 20 in 24 h), sign-in is locked. **The attacker keeps seeing the normal 401**, before, during and after.
- **MUST** count failures for **every** typed address with the same upsert into a table keyed by `HMAC(key, email)`, so known and unknown addresses do identical work and `users` isn't touched.
- **MUST** check the lock **after the password hash** (and after the code when MFA is on). Only then answer 403: "This account has been blocked due to repeated failed login attempts. Check your email to unblock."
- That successful-but-locked sign-in triggers, **from a listener**, an owner email: **[Unblock account]** (256-bit single-use link; unblocks on a button `POST`, never on GET) / **[Reset password]** (a real reset link), recommending two-factor authentication. **MUST** cap that notice **inside the listener** (e.g. 3/day), silently.
- A completed **password reset clears the lock** (inbox proof); so do the unblock link, a signed-in password change, an operator, and the lock's own expiry.
- **Persistent lockout is the residual risk:** anyone can relock an address daily. Bound it with a CAPTCHA challenge level on `login:per-email` (counted for every address alike) before failures count, a hard expiry per lock, one-click recovery, and an alert on mass locking. **NEVER** bound it by revealing the lock early or by "trusted device" cookies.

Detail and tests: [sign-in/sign-in-mfa-and-lock.md](sign-in/sign-in-mfa-and-lock.md#the-account-lock-brute-force-defence-that-is-not-an-oracle).

## 5. MFA (TOTP) and fresh proof

- TOTP RFC 6238; replay blocked by `last_used_step` under the row lock. The secret is **sealed with AES-256-GCM** under an HKDF subkey of the app key, with the owner's internal ID as associated data.
- 10 recovery codes (~50 bits each), **HMAC-stored**, single use, shown once.
- Setup needs the password; enabling revokes other sessions; disabling and new recovery codes need password **and** code; reset and password change leave MFA on.
- **Fresh proof is chosen by the server from the locked account row**, never by the request: password when MFA is off, a code when it's on, for every sensitive action (password, email, deletion, export, API keys). Wrong proof is **422 on the field**, never 401.

Detail: [sign-in/sign-in-mfa-and-lock.md](sign-in/sign-in-mfa-and-lock.md).

## 6. Rate limits and CAPTCHA in auth flows

- **MUST** count every per-email limit for **every typed address alike, before any lookup**, keyed by **`HMAC(rateLimitKey, subject)`**, never a plain SHA-256.
- **MUST** use **separate counters per flow**: `login:per-email` (anonymous sign-in), `register:per-email` (sign-up), `password-check:per-user` and `mfa:per-account` (by user ID), and so on. No signed-in action moves an anonymous-visible counter; sign-up spam can't lock anyone out of sign-in.
- **Prefer** aligned windows for anonymous per-email limits so `Retry-After` doesn't reveal when the first hit happened; keep 429 text generic.
- Account-specific caps (account-exists notices, lock notices) live **in the listener**, never on the request.
- CAPTCHA challenges depend only on counts that treat every address alike. **NEVER** let the CAPTCHA script load on a page whose URL, including `?next=`, holds a token: server-side CSP omission plus a client guard plus a test.

Mechanics: `security/rate-limits` (limits and quotas, CAPTCHA and bot defence).

## Pre-merge checklist

- [ ] Sign-in: one 401 message, dummy hash on current parameters, hash-only lookup before verify, rehash on success, attempt event on every path.
- [ ] States (suspended, locked, unverified, blocked, taken) are revealed only after the proof that lets the owner act.
- [ ] Lock: failures counted for every address alike; checked after the hash; notice from a capped listener; reset clears it.
- [ ] Per-email limits are HMAC-keyed, counted for every address, and not shared across flows or with signed-in actions.
- [ ] Sensitive actions take fresh proof chosen from the locked row; MFA on means a code.
- [ ] Sessions rotate and revoke per the table; CSRF token not stored in plaintext; no token in storage or URLs.
- [ ] No token page (path or `?next=`) can load the CAPTCHA script.
