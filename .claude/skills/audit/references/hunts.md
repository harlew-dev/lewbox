# Hunts beyond the checklists

Read at step 5 of an audit. The skills' checklists catch code that breaks a stated rule. These hunts catch what no rule names: logic that's wrong for this product, features used against their purpose, and harmless pieces that combine into a breach. Every lead they produce goes through the same outcomes, breach chain and verification as any other.

Each hunt is one row in the coverage table. On a large project, each can go to its own read-only reviewer, briefed with the map from step 3 and the section below.

## Obvious things (always)

A literal sweep, not a creative one. Check every item and record the result, then trace each hit before reporting it: a flag is not an issue until you know what it exposes.

- Secrets committed: grep for `password`, `secret`, `api_key`, `apikey`, `token`, `Bearer `, `-----BEGIN`, and for `.env`, `*.pem`, `*.key`, `credentials.json` in tracked files. Check `.gitignore` covers secrets, uploads and local config. Committed-then-removed secrets are still in history.
- Comments that admit a gap: `TODO`, `FIXME`, `HACK`, `XXX` near auth, validation, permissions or limits.
- Debug or dev behaviour reachable in production: a debug flag, verbose errors, a dev-only route, a seed or test credential that works outside development.
- Unprotected operational routes: `/debug`, `/admin`, `/test`, `/metrics`, `/env`, `/config`, `/health` returning more than a status.
- Dynamic execution with input: `eval`, `exec`, `Function(`, shell calls, dynamic `import()` or `require`.
- CORS that allows any origin with credentials; session cookies without `HttpOnly`, `Secure` or `SameSite` (`security/csrf-and-headers`).
- Open redirects: `next`, `return`, `redirect`, `url`, `goto`, `continue` parameters reaching a redirect (`accounts/tokens`).
- Error responses with stack traces, SQL or internal paths (`backend/api`, `production/observability`).
- Dependencies: lockfile present and committed, the project's audit command clean or its findings explained (`security/defaults`).

## Business logic

For each workflow that changes something users care about (sign-up, invitations, billing, approvals, deletion, anything with a quota):

- **Steps:** can a step be skipped, repeated, replayed after completion, or done out of order by calling the API directly?
- **Partial failure:** if step 2 of 3 fails, is step 1 undone, or does the system stay in a state the UI can't reach?
- **Races:** two concurrent requests that each pass a check-then-act (double redeem, double approve, two last owners leaving). `backend/database` and `testing/security-tests` cover the lock; this hunt finds where one is missing.
- **Numbers:** negative, zero, huge, fractional or string-typed quantities; rounding; limits checked on one path and not another.
- **Time:** expiry exactly at the boundary, clock skew between components, time zones, a window that resets on retry.
- **Defaults:** what happens when a setting is missing, a feature flag is off, a dependency is down, or a migration is half done. Does it fail closed?

## Feature abuse

Legitimate features used for what they weren't meant to do:

- **Export, backup, report:** can a lower-privileged user export rows above their access, deleted or draft records, or another tenant's data? Does every copy (cache, search index, export file, log) apply the same access check as the original (`security/privacy`)?
- **Import, restore, bulk:** does it skip the validation and per-item permission checks the normal path applies (`security/authorisation`)?
- **Search, filter, sort, count:** can they reveal records, fields or statuses the user can't open directly? Does sorting by a hidden field leak its values?
- **Existence through side effects:** different status, body, timing, size or mail for "exists" and "doesn't" (`accounts/enumeration`).
- **Previews, share links, signed URLs:** scoped to one item and one action, with an expiry, and revoked when access changes (`accounts/tokens`)?
- **URLs the server fetches:** webhooks, callback URLs, avatars by URL, link previews, imports from URL. Are internal addresses blocked, after redirects too (`production/alerting`)?
- **Paid or shared capacity:** anything a user can trigger that costs the operator money or shared capacity (paid APIs, AI tokens, SMS, heavy exports) without a per-user budget (`security/rate-limits`).

## Chained weaknesses

Individually acceptable behaviour that becomes a breach when another part relies on a stronger guarantee:

- **Handoffs:** component A validates and passes to B. Compare exactly what A guarantees with what B assumes: truncation, case, encoding, type, tenant scope.
- **Second-order use:** data stored safely and later used somewhere dangerous: a name rendered raw in an admin page or email, a slug used as a path, a stored URL fetched by the server, a field name used as a query key.
- **Capability growth:** a token, API key, role or AI tool that gains scope after refresh, delegation, caching or a role change.
- **Revocation lag:** removal, suspension, password change or key revocation that leaves a session, cache, queued job or share link working.
- **Restore and undo:** undelete, rollback or restore that brings back access the current rules wouldn't grant.

Connect only concrete outputs to later decisions. If a link in the chain isn't established, the lead is needs validation or rejected, not confirmed.

## Wildcard

No category. Read the code that looks boring or bolted on:

- API calls the frontend never makes, and parameters it never sends. The UI constrains users; the API doesn't.
- Half-finished, experimental, legacy or compatibility features, and code named `temp`, `hack`, `legacy` or `old`.
- Comments that explain why something is safe: verify the explanation.
- Features that weren't designed to meet: imports with webhooks, impersonation with API keys, caching with per-user pages.
- What the tests don't cover: compare the cases the tests exercise with the cases the code accepts.
- Git history: reverted security fixes and commented-out checks.

Pursue an anomaly until you can say whether it's safe, within the audit's scope.
