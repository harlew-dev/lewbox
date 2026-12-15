# Audit events and side effects

Read when a change must be recorded or trigger an email, webhook or other side effect.

Every meaningful thing that happens is recorded as a row in an `events` table: an **audit trail** of who did what, when, from where. The same rows drive side effects: **listeners** (send an email, post a webhook, update a search index) react to events without the handler knowing they exist. Event and listener naming (`<resource>.<past-tense fact>`, at most 3 snake_case segments) belongs to `codebase/naming`.

Persistence and transactions are `backend/database`; logs, metrics and alerting are `production/observability` and `production/alerting`; privacy, retention and erasure are `security/privacy`; the cursor pages used to show a log are `backend/api-lists`.

## When to use

- Adding an audit event or a listener (email, webhook, indexing).
- Recording a change, or exposing an activity log to tenants.
- Deciding where a side effect belongs.

## Reference

| File | Read when |
| --- | --- |
| [domain-events/events-and-listeners.md](domain-events/events-and-listeners.md) | Audit rows, payload rules, the outbox, the delivery worker, idempotent listeners, exposing a log to tenants |

## 1. Recording events

- **Every state change records an event in the same transaction** as the change: a failed change leaves no event; an event that can't be written rolls the change back. Events with no data change (a login attempt, a rate limit crossed) are written on their own; if that write fails, the request fails.
- **Payload rules:** public IDs only (never internal IDs); **NEVER** passwords, hashes, tokens, codes, secrets or their digests; the client IP lives in a column, never the payload; updates record `changes: {field: {from, to}}` and only when something actually changed; one event type per fact, variable detail in the payload. Any personal data is there on purpose and listed in the data map.
- **Side effects go through an outbox:** the same transaction inserts one delivery row per listener; a worker claims due rows (`FOR UPDATE SKIP LOCKED`, a lease), runs listeners **outside** any transaction with a timeout, and retries with backoff. **NEVER** send email or call a webhook inside the request's transaction (the commit may still fail, or the call may hang the transaction).
- **Listeners are idempotent:** delivery is at least once, unordered. Key every side effect on the event's ID.
- Naming of events and listeners: `codebase/naming`. Details: [domain-events/events-and-listeners.md](domain-events/events-and-listeners.md).

## Pre-merge checklist

Events
- [ ] Each change writes exactly one event in its transaction, none when refused; payload has public IDs only and no secrets.
- [ ] Side effects go through the outbox; listeners are idempotent on the event ID and respect their timeout.
