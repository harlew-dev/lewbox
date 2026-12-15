# Monitoring and alerting

Read when adding a dashboard tile, alert, uptime check, heartbeat, integrity check or outbound webhook.

A dashboard can't report its own outage, and a signal that stays bad must reach a human. Each signal is defined once, alerts are damped so deliberate noise can't hide a real one, and every outbound request is guarded.

Related skills: `production/observability` (the metrics and logs a signal reads), `security/admin-console` (step-up and reasons for silences and receiver changes), `security/privacy` (what a notification may contain), `security/rate-limits` (a shared limit reached is alert-worthy).

## When to use

- Adding **a dashboard tile, an alert or an outbound webhook**.
- Adding an integrity check, a monitoring page or a heartbeat.

## Reference files

| File | Read when |
| --- | --- |
| `references/monitoring-and-alerting.md` | Adding a signal, alert, dashboard page, webhook or any outbound HTTP call. It ends with a signal catalogue to copy. |

## 1. Non-negotiables

- **MUST** define each signal **once** (name, unit, window, warn and critical, minimum sample, measuring query, drill-down) and read that definition from both the dashboard and the alert rule, so they can't disagree.
- **MUST** damp alerts:
  - a hold duration (`for`) before opening;
  - one open alert per signal;
  - a 1 h cooldown that makes repeats quiet;
  - per-signal (3/h) and global (5 per 10 min, then digest) email caps.
  - Assume someone is raising signals on purpose.
- **Lifecycle:** opened → escalated (in place) → recovered (confirmed over 10 minutes, still open) → resolved **by a human only**; relapse and recurrence reopen. Critical alerts get reminders every 4 h until acknowledged. **NEVER auto-resolve.**
- **MUST** have an **external uptime check** (2+ regions, plus TLS expiry) **and** a **heartbeat** to a dead man's switch sent after each successful evaluation. A dashboard can't report its own outage.
- **One evaluator** across N servers via a non-blocking advisory-lock leader, with unique indexes as a backstop.
- **Receivers are opt-in** (no default recipients, and an empty selection means nothing). Notifications carry **fixed text and numbers only**: no links, emails, IPs, names or IDs.
- **Webhooks are signed:** `t=<ts>,v1=HMAC(key, "t.body")`, a key ID, and a stable delivery ID, with a 15-minute dual-signature overlap on rotation.
- **MUST** guard every outbound request against **SSRF:** https only, no userinfo, the resolved IP checked at dial time (private, loopback, link-local, CGNAT and metadata ranges blocked), no redirects, short timeouts, a 4 KiB read.
- **Integrity checks** ("things that should never be true": an ownerless tenant, over quota, stalled jobs, unknown event names, servers out of step) run hourly and fail from one row.
- **Time budgets:** 5 s per page and 2 s per section. A slow part is "unavailable", never shown as OK. Move slow signals to rollups.

## Pre-merge checklist

- [ ] Signals are defined once and shared by the dashboard and alerts, with min samples and drill-downs.
- [ ] Alerts are damped (hold, cooldown, caps, digest), resolved only by humans, and contain no PII or links.
- [ ] An external uptime check runs from 2+ regions, plus a TLS expiry check and a heartbeat to a dead man's switch. All have been tested by actually stopping the servers.
- [ ] Webhooks are signed. Outbound requests pass the SSRF guard. Integrity checks run hourly.
- [ ] At least one person is subscribed to critical alerts.
