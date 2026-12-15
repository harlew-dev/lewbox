---
name: backend
description: "Use when adding or changing an endpoint, list, query, migration, transaction or event. Covers API design, pagination, persistence and domain events."
---

# Backend

How the server side is built in any stack: the HTTP contract, lists, persistence and audit events. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `backend/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [api](references/api.md) | Adding or changing an endpoint, middleware or response shape |
| [api-lists](references/api-lists.md) | Adding or changing any list, filter, search or sort endpoint |
| [database](references/database.md) | Writing a migration, query, transaction, lock, factory or seeder |
| [domain-events](references/domain-events.md) | A change must be recorded or trigger an email, webhook or other side effect |

## Always

- Errors are `{"error": "..."}` with `field` when one input is at fault; a 500 says only "Something went wrong" and the request ID.
- Missing, malformed, another tenant's and not-a-member get the same 404; check the tenant before the permission.
- Strict input: capped bodies, unknown fields rejected, nothing coerced.
- SQL values are bound parameters; a change, its rechecks and its audit event commit in one transaction.
