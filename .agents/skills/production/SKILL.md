---
name: production
description: "Use when adding config or an env var, logging, a metric or alert, email, a deploy step or how the frontend is served. Covers config, observability, alerting, deployment, email and delivery."
---

# Production

What it takes to run the app in production: configuration, visibility, deploys, mail and serving the frontend. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `production/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [config](references/config.md) | Adding an environment variable or secret, or putting the app behind a proxy |
| [env-files](references/env-files.md) | Adding a config variable or touching env files |
| [observability](references/observability.md) | Adding logging, an error path, a metric, a health check or a background job |
| [alerting](references/alerting.md) | Adding a dashboard tile, alert, uptime check, heartbeat, integrity check or outbound webhook |
| [deployment](references/deployment.md) | Preparing a release, a migration, the first deploy or scaling out |
| [email](references/email.md) | Adding an email template or anything that triggers mail |
| [web-delivery](references/web-delivery.md) | Changing the frontend build, bundler, container config or how pages and assets are served |

## Always

- Production refuses to start on an insecure setting and names it; secrets come from the environment, never the repo.
- Structured logs with route patterns and scrubbed errors; metric labels are fixed sets.
- One immutable image; migrations are an explicit, locked deploy step, and breaking changes go expand/contract.
- Mail is sent from listeners with autoescaped templates and fixed subjects.
