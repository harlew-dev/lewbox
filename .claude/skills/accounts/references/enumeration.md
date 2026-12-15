# Enumeration resistance and hidden resources

Read when building or reviewing a signed-out flow taking an email, ID, token or key.

**The principle:** nothing an outsider can observe ever reveals whether an account, address or hidden resource exists, or what state it is in, until they have proven ownership: the password, the password plus a second factor, a code or link from the inbox, or a live session. "Observe" means **status, body, headers, cookies, timing, emails sent, rate-limit counters and `Retry-After`, CAPTCHA appearance, DB writes, events, UI copy and redirects.** Every channel is a separate oracle; a flow is only as private as its leakiest channel.

Why: a list of which emails have accounts feeds credential stuffing and targeted phishing; a list of account states (no MFA, suspended, locked) tells attackers where to aim; for some products having an account at all is sensitive; and "this address is blocked" tells a harasser a person reads it.

Related skills: `accounts/tokens` (token/code storage, API key format), `security/csrf-and-headers` (CSRF middleware, headers), `security/authorisation` (permissions), `accounts/sign-in` (sessions, passwords, MFA, fresh proof), `security/rate-limits` (rate-limit and CAPTCHA mechanics), `security/admin-console` (privileged console), `security/privacy` (erasure), `backend/api` (status codes, error bodies), `testing/strategy` and `testing/security-tests` (race tests, fakes), `codebase/naming` (permission, event and limit names).

The flow-by-flow designs live in the other auth skills: `accounts/sign-up`, `accounts/sign-in`, `accounts/account-changes`, `accounts/invitations`. This skill is the principle and the toolbox they all use, plus the hidden-resource failures.

## When to use

- Designing or reviewing any flow that takes an email, username, ID, token or key from someone not yet proven.
- Adding any endpoint reachable signed out.
- Adding a tenant-scoped route, a bearer-authenticated route or a privileged console.
- Reviewing a PR that claims "the responses are identical".

## Reference files

| File | Read when |
| --- | --- |
| [enumeration/enumeration-resistance.md](enumeration/enumeration-resistance.md) | Designing any flow: the threat model, every channel, the four patterns, the techniques catalogue, accepted leaks |
| [enumeration/hidden-resources.md](enumeration/hidden-resources.md) | Bearer/API key failures, the hidden admin door, tenant and child-resource 404s |
| [enumeration/known-pitfalls.md](enumeration/known-pitfalls.md) | Reviewing a design or PR: twelve weaknesses a previous implementation had, and their fixes |
| [enumeration/testing-auth.md](enumeration/testing-auth.md) | Writing the byte-for-byte, tables-touched and dummy-hash tests |

## 1. The four patterns (name the one you're using)

1. **Same front door for every input.** Same status, body, headers, cookies, rows and tables touched. Branching happens in an **asynchronous listener** after the response (usually "send mail"), where only the inbox sees it.
2. **Fall through to the real unknown handler**, never imitate it. A wrong admin key is served by the `/nowhere` handler; a key on another tenant's path gets the unknown-route 404.
3. **Reveal only after proof.** States and conflicts are told to whoever proved ownership, when they can act on it.
4. **The truth goes to the audit trail.** `auth.login_attempted {result}` records `unknown_account`, `wrong_password`, `suspended`, `locked`; only operators read it.

- **MUST** validate from the body alone (422) **before** any lookup or per-email limit, so validation errors can't correlate with existence.
- **MUST** shape-check IDs and tokens before any query; malformed answers exactly like unknown.
- **NEVER** read `users`, the block list or any account state in a request whose answer must not depend on it. Record an intent event, answer, and let the listener look.
- **NEVER** add "helpful" branches: "this email is already registered", a different redirect, help text that changes per address.

## 2. Hidden resources

- **Bearer failures:** one `401 {"error": "Invalid API credential."}` + `WWW-Authenticate: Bearer` for missing, malformed, unknown, wrong, revoked, expired and ineligible-owner keys, with a dummy constant-time compare when there's nothing to compare. A valid key on another tenant's path → the unknown-route 404, without querying that tenant. **Scope before permission** (404 before 403).
- **Hidden admin door:** a wrong, near-miss or missing key, admin disabled, or the right key from outside the allowlist → **exactly** `/nowhere`, served by the same handler. A catch-all `/api/admin/` route behind the gate prevents 405 leaks. Constant-time comparison against all configured keys, no early exit. No admin code in the public bundle.
- **Tenant 404s:** look the tenant up **through the caller's membership in one query**; non-member, missing and malformed are one 404; child IDs are always `WHERE public_id = ? AND tenant_id = ?`.
- **Records:** missing, malformed ID, another tenant's, and "not a member" are the **same 404**, with no query for a malformed ID. 403 is only for "you are a member but your role lacks this permission". Test byte for byte, not status only.
- Detail: [enumeration/hidden-resources.md](enumeration/hidden-resources.md).

## 3. Races and errors

- **MUST** map every store error a race can produce to its documented status (a used link → 422, a claimed address → 409, suspended mid-flight → 401). An unmapped error reaching 500 is a bug.
- A refused proof or limit leaves earlier state usable (a pending change, an unused code).

## 4. Testing

- **ALWAYS** assert "same answer" with `sameAnswer`: status, **body bytes**, every header except the request ID, with explicit substitution of values that legitimately differ. **NEVER** key sets, parsed JSON or status only.
- **ALWAYS** assert the **tables touched** via a query hook instead of timing, and that `users` isn't among them where the design says so.
- **ALWAYS** test the dummy-hash path with a counting verifier.
- One comparison test per flow, named after the property. List: [enumeration/testing-auth.md](enumeration/testing-auth.md).

## Pre-merge checklist

- [ ] For every unproven input this change accepts, I listed what each caller sees, and the paths converge on status, body, headers, cookies, rows and tables.
- [ ] No request-time read of `users`, blocks or account state where the answer must not depend on it; the branching is in a listener.
- [ ] Body-only validation runs before lookups and per-email limits; malformed IDs and tokens answer as unknown with no query.
- [ ] Account-specific caps are in listeners. Mail has no requester-typed text.
- [ ] Every race maps to its documented status, never 500.
- [ ] Missing, malformed, other-tenant and non-member are the same 404; no response differs for "exists" vs "doesn't".
- [ ] Byte-for-byte, tables-touched and dummy-hash tests added for the flow; accepted leaks documented.
