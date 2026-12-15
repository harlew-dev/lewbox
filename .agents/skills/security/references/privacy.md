# Privacy and compliance

Read when adding personal data, a retention rule, an export or erasure path, a cookie or a third-party script.

Privacy is technical controls, evidence that they run, and an honest list of known gaps. Build those three and never claim more: no software makes an organisation pass GDPR, SOC 2 or ISO 27001 on its own.

Related skills: `backend/database` (new tables that need a data-map row), `production/observability` (what logs and audit lines hold), `production/alerting` (retention monitoring), `production/email` (opt-in notifications and the block link), `production/deployment` (the database roles).

## When to use

- Adding **a table or column holding personal data**, a retention rule, export or erasure.
- Adding a cookie or a third-party script.

## Reference files

| File | Read when |
| --- | --- |
| `references/privacy-and-compliance.md` | Adding a table, a column with personal data, a retention rule, an export or erasure path, a cookie or a third-party script. |

## 1. Non-negotiables

- **MUST** keep a **data map**: one row per table with its personal data, purpose, retention and who sees it. A **test fails** when a table is missing from it.
- **Derived copies keep the source's rules:** caches, search indexes, export files, analytics, logs, thumbnails/previews and backups apply the same tenant/owner check at read time as the primary record, and deletion, erasure or revocation reaches every copy within its stated retention. The data map lists each table's copies.
- **MUST** make every retention age a **registered prune target**, scheduled daily. Each run records `prune.completed` as evidence, and monitoring warns when a target is overdue or not running.
- **Tiers:** audit events 1 year; other events 90 days; logs 30 days; immutable audit log lines 1 year; ephemeral rows until they expire.
- **Minimise:** truncate IPs to /24 or /48 after 30 days, and replace emails with **keyed HMAC pseudonyms** (not plain hashes, which can be reversed by hashing guesses). Store counts over names.
- **Erasure** runs in one transaction: delete the account, cascade its events, redact its email in surviving events through indexed updates, and refuse when it would orphan a shared tenant. **Export** is synchronous JSON built from **per-section field allowlists**; admin activity and address-only events are excluded. Write the **known gaps** down.
- **Opt-in notifications only. Cookies strictly necessary**, so no consent banner, until someone adds analytics.
- **Two database roles:** the runtime role has no DDL, and immutable off-host audit lines are the tamper evidence.
- Map controls to GDPR, SOC 2 and ISO 27001 for auditors. Never claim certification.

## Pre-merge checklist

- [ ] The data map covers every table, enforced by a test. Processors and cookies are listed.
- [ ] The data map lists each table's derived copies; each applies the same access check at read time and is deleted or redacted within its retention.
- [ ] Every retention age is a prune target, scheduled daily, alerting on failure, with `prune.completed` visible.
- [ ] IPs are truncated and emails pseudonymised (keyed HMAC) at 30 days.
- [ ] Erasure and export work, use field allowlists, and are tested for leaks. Known gaps are written down.
- [ ] Audit lines are shipped to immutable storage for a year. Other logs are kept 30 days with restricted access.
- [ ] The privacy notice names processors, retention and how to request export or erasure. Policies are reviewed and dated.
