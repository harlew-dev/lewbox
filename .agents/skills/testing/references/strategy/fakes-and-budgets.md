# Fakes, golden files and performance budgets

Read this when a test needs to fake an external boundary, assert byte-exact output, or hold a query or middleware to a budget. What to protect is owned by `security/defaults` and `production/observability`; this file is how you prove it still performs.

## Fakes at external boundaries

| Boundary | Fake | Still real |
| --- | --- | --- |
| SMTP | an in-memory mailbox driver that records each message (to, subject, text, HTML, headers) | the queue, the worker, templates, the listener deciding to send |
| CAPTCHA | a fake provider for the flow tests; a local HTTP server imitating the provider for the client tests | the challenge levels and limiter |
| Outbound HTTP (webhooks, verifiers) | a local HTTP test server | your client: timeouts, redirects **not** followed, oversized and non-JSON bodies, signing |

- Test the client against the fake server for failure modes: hung server (times out), redirect (not followed, target never called), 500, malformed JSON, an endless body (bounded read), and that it sends exactly the documented fields.
- Read links and codes from the recorded message's **text and HTML parts**, and assert both carry the same link.

## Golden files

- For byte-exact output: metrics exposition, rendered emails, CSV exports, generated code, a security-headers snapshot.
- Stored beside the test (`testdata/<name>.golden`). Regenerate only with an explicit switch (`UPDATE_GOLDEN=1`), never automatically when they differ, and review the diff in the change.
- Strip non-deterministic values (timestamps, random IDs) before comparing, or inject fixed ones.

## Performance budgets

### Benchmarks with a budget

```
BenchmarkRequestOverhead:
  handler = middlewareStack(noopHandler)    # request ID, access log to a discarding writer, metrics
  for i in 0..N: handler.serve(request)
  # budget: ≤ 20 µs and ≤ 3 allocations per request
```

- Write the budget in the docs beside the benchmark. A change that exceeds it needs a reason in review.
- Use allocation counts as well as time. They're stable across machines, while time isn't.

### `EXPLAIN` tests

```
plan = explain(db, query, discourageSeqScan = true)    # in a rolled-back transaction
assert plan uses index "events_tenant_created_idx"
assert plan has no "Seq Scan on events"
```

- For queries on tables that grow without bound: audit events, logs, erasure and retention jobs, per-tenant lists.
- Discouraging sequential scans makes a ten-row test table plan like a ten-million-row one.

### Volume checks with a budget

- A seeder fills a **development** database at realistic volume (e.g. 1,000,000 events, mostly recent, with bursts).
- Run the real queries with `EXPLAIN (ANALYZE, BUFFERS)` and record each timing in the docs with the date and engine version, e.g. "list 0.6 ms, counts 88 ms, 7-day counts 1.2 s, all under the 2 s budget".
- A query over budget gets an index, a rollup table or a narrower default window, never a slower page or a longer timeout.

### Bounds

Every in-memory collection, queue or cache that grows with input has a cap and a test filling it past the cap: the oldest is evicted, or new entries are refused, and memory stays bounded.
