# Deployment

Read when preparing a release, a migration, the first deploy or scaling out.

Deployment is one immutable image, migrations that work with the old code still running, and N servers that share all their state. Fix forward; roll back code, not schema.

Related skills: `production/config` (secrets and production refusals), `production/web-delivery` (the build embedded in the image), `production/observability` (health checks and graceful shutdown), `production/alerting` (external uptime and the heartbeat), `security/privacy` (the prune targets cron runs), `security/admin-console` (the CLI's guarded commands).

## When to use

- **Preparing a release, a migration, the first deploy or scaling out**.

## Reference files

| File | Read when |
| --- | --- |
| `references/deployment.md` | For the release procedure, the role SQL, the shared-state table and the full security checklist. |

## 1. Non-negotiables

- **One immutable image** with every entrypoint (`backend/api`, `migrate`, `prune`, `admin`). It runs as non-root, holds no secrets, and **never migrates on startup**.
- **Release order:** run migrations, **then** roll the code. Every migration must work with the old code still running (**expand/contract**). Never rename or drop in the release that stops using something. **Fix forward**; roll back code, not schema. Migrations are append-only once real data exists.
- **Two DB roles** (owner for migrate, runtime without DDL), with the database unreachable from the internet.
- **N instances, no sticky sessions:** all shared state in the database or a shared store, with once-per-fleet jobs behind advisory-lock leaders.
- **Proxy/CDN:** the app sits on a private interface, the origin is locked to the CDN, secrets are kept out of proxy logs, and nothing private sits in a shared cache.
- **Health:** readiness for the load balancer, liveness for the orchestrator. **Non-blocking log driver.** Stop timeout = delay + 20 s.
- **Destructive commands preview by default** and act only with `--confirm`. Dangerous ones are refused in production.

## Pre-merge checklist

- [ ] Migrations run before code and follow expand/contract. They are append-only, and the team fixes forward.
- [ ] Two DB roles. The database is private and uses verified TLS.
- [ ] Multiple instances work without sticky sessions. Once-per-fleet jobs are leader-elected.
- [ ] Destructive commands preview by default. Dev-only commands are refused in production.
