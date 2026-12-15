# Configuration and secrets

Read when adding an environment variable or secret, or putting the app behind a proxy.

Production misconfiguration is a security bug no test catches unless the server refuses it. Load and validate all configuration in one place, refuse to start insecure, and say only whether a secret is set.

Related skills: `production/deployment` (secrets at deploy time and the database roles), `production/observability` (the configuration summary in the instance table), `security/admin-console` (route keys and rotation), `security/rate-limits` (the client IP behind a proxy).

## When to use

- Adding **an environment variable or secret**.
- Putting the app behind a proxy, or planning key rotation.

## Reference files

| File | Read when |
| --- | --- |
| `references/configuration-and-secrets.md` | Adding any setting or secret, putting the app behind a proxy, or planning key rotation. |

## 1. Non-negotiables

- **MUST refuse to start** when production is insecure: no HTTPS origin, unverified database TLS, an example or test key, a dev-only switch on, a contradictory pair, or a critical feature neither explicitly on nor explicitly `off`.
- **Secrets come only from a secret store.** Never put them in the image, repository, bundle, logs, errors or config pages. Error messages name the setting, never the value.
- **Summaries say "set / not set":** booleans for secrets, built field by field (never by reflection), and tested against planted secrets.
- **Both-or-neither:** `CLIENT_IP_HEADER` + `TRUSTED_PROXIES`, SMTP username + password, CAPTCHA site + secret key.
- **Client IP:** believe proxy headers only from trusted proxies, read `X-Forwarded-For` from the right, refuse `0.0.0.0/0`, and resolve once per request.
- **Back the master key up with the database**, use the same key on every server, and derive purpose keys with HKDF. Design rotation in (key IDs on ciphertexts) or list its absence as a known gap.

## Pre-merge checklist

- [ ] Production refuses insecure config. Secrets come from the store only, are identical across servers, and the master key is backed up with the database.
- [ ] `CLIENT_IP_HEADER` + `TRUSTED_PROXIES` are correct for the actual proxy chain.
