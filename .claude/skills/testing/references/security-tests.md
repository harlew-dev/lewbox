# Security tests

Read when a change adds a lock, quota, secret-bearing field or limit.

A lock, a permission check, a same-answer promise and a rate limit are all guesses until a test makes them fail. These tests are slow, repetitive and occasionally flaky by design: they fire the same operations at the same moment, or compare raw bytes, because that is the only way to see the bug they guard against.

## When to use

- A change adds a lock, a uniqueness or quota guarantee, or a "same answer for everyone" promise.
- A new secret-bearing field, log line, event payload, export, alert or metric.
- A new or changed rate limit, challenge level or CAPTCHA.
- A token, code, key or emailed link that must be used once, expire, or stay out of URLs.

What to protect and how is owned by `security/defaults` (`accounts/enumeration`, `accounts/tokens`, `security/authorisation`) and `production/observability`; this skill is how you prove it. Which parts of the test belong to an endpoint's coverage: `testing/api-tests`.

## References

| File | Read when |
| --- | --- |
| [security-tests/security-tests.md](security-tests/security-tests.md) | Writing any of the tests below: full patterns, the sink table, the limiter keying rules |

## 1. Race tests

- **Race tests MUST fail without the lock.** Fire the conflicting operations at the same time (two owners demoting each other, two final creates at quota − 1, block racing sign-up), repeat 5+ times, and assert the invariant: exactly one wins, one owner remains, the quota is exact. Comment out the lock once locally and confirm it goes red. Add a one-connection-pool test for code that might nest pool checkouts (deadlock).
- The full pattern (barrier, separate connections, deadlock checks, the authority recheck after waiting) is in [security-tests/security-tests.md#race-tests](security-tests/security-tests.md#race-tests).

## 2. Enumeration

- **Enumeration comparisons are byte for byte.** For taken vs free email, known vs unknown account, wrong key vs unknown route: compare status, body, cookies and headers (ignoring only per-request values such as the request ID and date), and that the same tables were written. Only the inbox may differ.
- Timing is part of the answer. Test that the expensive path runs, not wall-clock time.

## 3. Nothing secret in the logs

- **Nothing secret in the logs:** capture every log line while driving flows that carry passwords, tokens, codes, cookies, CSRF tokens, API keys and emails in queries, then assert none of those raw values appears. Do the same for event payloads, error reports, exports and alerts.

## 4. Metrics cardinality

- **Metrics cardinality:** labels come from fixed sets (route pattern, never the raw path). A test sends random paths, methods and headers and asserts no new series appears.
- `/metrics` matches a golden file and refuses a wrong or missing token (`testing/strategy`, golden files).

## 5. Tokens

- **Tokens:** stored as a digest only, used once (also under concurrency), expire, travel in bodies never URLs.

## 6. Rate limits

- **Test limits by pre-filling the counter** (a factory for the counter row, keyed exactly like the limiter: per IP, per IPv6 /64, per account, per email) to its threshold, then send **one** request. Assert 429, a rounded-up `Retry-After`, the refusal event recorded once, and nothing created.
- NEVER loop hundreds of requests to reach a limit. It's slow, and flaky at window boundaries.
- Make sure the test's own earlier requests haven't already created the counter you pre-fill.
- Limits may be switched off in the e2e configuration (one run signs up many users from one IP), but never in tests of the limits themselves.
- Keying, order, challenge levels and the concurrency check: [security-tests/security-tests.md#rate-limits](security-tests/security-tests.md#rate-limits).

## Pre-merge checklist

- [ ] Any lock or uniqueness guarantee: a race test that failed with the lock removed.
- [ ] Any "same answer" promise (enumeration): byte-for-byte comparison test.
- [ ] New secret-bearing field or flow: covered by the "nothing secret in the logs" test.
- [ ] New metric label: from a fixed set, covered by the cardinality test.
- [ ] Rate limit: tested by pre-filling, 429 plus `Retry-After`, nothing created.
