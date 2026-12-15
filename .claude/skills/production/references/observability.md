# Observability

Read when adding logging, an error path, a metric, a health check or a background job.

Logs, errors, metrics and health checks that tell you what the server is doing without ever recording what a request carried. Nothing slows a request, no request is written to the database, and personal data stays out by construction.

Related skills: `production/config` (settings, the client IP and the configuration summary), `security/privacy` (log retention and immutable audit lines), `production/alerting` (what to do with the metrics).

## When to use

- Adding **logging, an error path, a metric, a health check or a background job**.
- Touching request IDs, error reporting, metrics endpoints or graceful shutdown.

## Reference files

| File | Read when |
| --- | --- |
| `references/observability.md` | Touching logging, error handling, metrics, health checks or shutdown. |

## 1. Non-negotiables

Never let observability slow a request, never write one row per request to the database, and never log what a request carried.

- **MUST** use structured logs: JSON in production, one handler installed first in every entrypoint, `info` by default, written to stdout.
- **NEVER** log paths, query strings, headers, cookies or bodies. Log the **route pattern** (`GET /api/projects/{project}`), public IDs and scrubbed errors. Redaction by key name is a backstop, not permission.
- **MUST** scrub error text before logging or storing it: emails, IPs, tokens, IDs, quoted values, numbers and URLs become placeholders. **NEVER** log a raw error object or SQL text.
- **MUST** generate your own request ID at the outermost middleware (never adopt a client's or proxy's), return it in `X-Request-ID`, put it on every log line and event, and show it in every 500 body.
- **MUST** recover panics/exceptions into a generic 500 with the ID, dropping what the handler set. If the response already started, cut the connection instead. A client that went away is not an error.
- **Group errors** by fingerprint (source + route + scrubbed message) in a bounded in-memory collector, flushed every 10 s. A new occurrence reopens a resolved group. Browser errors arrive signed-in only, with their own limits, and can never evict server errors.
- **Metrics** use **fixed label sets** (route pattern, limit name, status class: never IDs, IPs or paths) and **series caps** (100 per metric, 300 routes, overflow to `unmatched`). Store per-minute aggregates, rolled up hourly by one leader. `/metrics` goes on a private listener with a token.
- **Slow queries** are logged with operation, table, duration and caller, **never the SQL text**.
- **Liveness** never touches the database. **Readiness** does, and returns 503 while draining.
- **Graceful shutdown order:** readiness 503 → keep serving `SHUTDOWN_DELAY` → drain → final writes (`server.stopped`, last metrics, error flush last). Stop timeout = delay + 20 s.
- **ALWAYS** record `server.started` (with version) and `server.stopped`. A crash loop shows as starts without stops.

## Pre-merge checklist

- [ ] JSON logs on stdout with no paths, queries, headers, bodies or SQL. Errors are scrubbed. Request IDs appear on every line, event and 500.
- [ ] Panics are recovered. Error groups are bounded and pruned. Browser errors are limited and labelled.
- [ ] Metrics have fixed labels and series caps. `/metrics` is private and token-protected.
- [ ] Liveness and readiness are separate, the shutdown order is tested, and the stop timeout is set.
- [ ] `server.started` and `server.stopped` are recorded. The config summary holds no secrets.
