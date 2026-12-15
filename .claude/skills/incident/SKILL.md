---
name: incident
description: Run when an attack, leak, outage or mistake is live. Covers detect, triage, contain, scope, notify within 72 hours, record and review.
argument-hint: "[short description of the incident]"
disable-model-invocation: true
---

# Incident response

A runbook for the person on call when something has gone wrong: an attack, a leak, an outage or a mistake. It uses only tools the app and CLI already have; keep the project's own copy in the docs (e.g. `docs/incident-response.md`), with command lines filled in for your deployment.

`$ARGUMENTS` is a short description of the incident. If it names when you noticed it, that is the moment the 72-hour clock started.

Related skills: `security/admin-console` (the containment actions available in the console), `production/alerting` (the signals that report the problem), `production/observability` (request IDs, logs and audit lines), `security/privacy` (scoping, erasure and the breach register), `production/deployment` (rolling code back and pausing jobs).

## When to use

- **Something is on fire.**
- Writing the project's runbook, or deciding which containment tools to build before launch.

## Reference files

| File | Read when |
| --- | --- |
| `references/incident-response.md` | On call, writing the project's runbook, or deciding which containment tools to build before launch. |

## 1. The runbook

**Detect → triage → contain → scope → notify → record → review.**

- **Note the time you became aware.** GDPR gives you **72 h** from then to notify the authority, and "without undue delay" for high-risk notices to people. Templates are in the reference.
- **Contain** with pre-built tools: suspend, sign out everywhere, revoke all sessions, IP block, rotate keys, roll back code.
- **Preserve evidence:** pause prune and minimisation jobs, export events before retention catches up, and trust off-host audit lines if the database may be altered.
- Every breach goes in the **breach register**, notified or not. Hold a **blameless review** within two weeks.

## Pre-merge checklist

- [ ] The incident runbook has been filled in for this deployment and rehearsed. A breach register exists. Contacts are current.
