---
title: Configuration
description: Every environment variable, file and default Lewbox uses, in one place.
order: 2
section: Reference
---

Flags win over environment variables, which win over saved settings, which win over defaults.

## Environment variables

### Choosing an orchestrator

| Variable | Flag | |
|---|---|---|
| `LEWBOX_CONTEXT` | `--context` | Saved sign-in to use |
| `LEWBOX_API_URL` | `--api-url` | Orchestrator URL, without a saved context |
| `LEWBOX_TOKEN` | | Session token to send with `LEWBOX_API_URL` |
| `LEWBOX_OUTPUT=json` | `--json` | Always print JSON |

### The orchestrator (`lewbox serve`) and local mode

| Variable | Flag | Default |
|---|---|---|
| `LEWBOX_PORT` | `--port` | `8080`. Set, it means every interface on this port |
| `LEWBOX_LISTEN` | `--listen` | `127.0.0.1:8080` when neither is set. The whole address, such as `:8080` for every interface |
| `LEWBOX_CHECK_INTERVAL` | `--check-interval` | `1m` (`0` turns checks off) |
| `LEWBOX_AUDIT_RETENTION` | `--audit-retention` | `90d`: how long the audit trail is kept. Takes `90d`, `12h`, or `forever`/`0` to keep every event |
| `LEWBOX_LIMIT_WORKSPACES_PER_HOUR` | `--limit-workspaces-per-hour` | `5`: workspaces one account may create per hour; instance admins are exempt. `0` turns the limit off |
| `LEWBOX_LIMIT_SANDBOX_KEYS_PER_HOUR` | `--limit-sandbox-keys-per-hour` | `100`: sandbox keys one workspace may create per hour. `0` turns the limit off |
| `LEWBOX_LIMIT_ADMIN_KEYS_PER_HOUR` | `--limit-admin-keys-per-hour` | `100`: management (admin) keys one workspace may create per hour. `0` turns the limit off |
| `LEWBOX_COOKIE_SECURE` | `--cookie-secure` | `auto`. `always` forces `Secure` browser session cookies; use it behind a TLS proxy that does not set `X-Forwarded-Proto` |
| `LEWBOX_TRUSTED_ORIGINS` | `--trusted-origin` | Extra origins the CSRF check accepts, comma-separated, such as `https://lewbox.example.com` |
| `LEWBOX_TRUSTED_PROXIES` | `--trusted-proxy` | CIDRs of proxies whose `X-Forwarded-For` sets the client IP, comma-separated. Empty trusts no proxy |
| `LEWBOX_AEROLVM_RELEASE_URL` | | Where `cluster upgrade` reads AerolVM releases: AerolVM's GitHub releases by default. The tested version's `checksums.txt` is pinned; any other version needs an `https://` mirror ([Update](../operations/update.md)) |
| `LEWBOX_DB` | `--db` | `$XDG_DATA_HOME/lewbox/lewbox.db`, i.e. `~/.local/share/lewbox/lewbox.db` |
| `LEWBOX_KEYRING_FILE` | `--keyring` | `keyring.key` next to the database |
| `LEWBOX_BOOTSTRAP_ADMIN_EMAIL` | | First instance admin, created only when there are no accounts |
| `LEWBOX_BOOTSTRAP_ADMIN_PASSWORD` | | Its password |
| `LEWBOX_BOOTSTRAP_ADMIN_PASSWORD_FILE` | | Or read the password from this file |
| `LEWBOX_DOCS_DIR` | | Development only: serve the docs from this folder instead of the embedded copy. It holds the `consumer/` and `platform/` books. Restart after editing |
| `LEWBOX_WEB_DIR` | | Development only: serve the web console from this folder instead of the embedded build |
| `LEWBOX_CLOUDFLARE_API_URL` | | Development only: send DNS profile tests to this Cloudflare API base instead of `https://api.cloudflare.com/client/v4`. Tests point it at a fake |

### Machines (`install`, `node add`, `update`)

| Variable | Flag | |
|---|---|---|
| `LEWBOX_AEROLVM_FROM` | `--from` | Folder of AerolVM release files, as `DIR/<tag>/install.sh`, `checksums.txt`, `sandboxd_linux_<arch>`, `toolboxd_linux_<arch>`, `caddy_linux_<arch>` and `aerolvm_linux_<arch>`. Nothing is downloaded |
| `LEWBOX_RELEASE_URL` | | Where Lewbox releases are read from. Default `https://github.com/harlew-dev/lewbox/releases` |
| `LEWBOX_RELEASE_FROM` | `--release-from` | A folder holding one Lewbox release: `release.json`, `checksums.txt`, `lewbox_<os>_<arch>` |
| `LEWBOX_ALLOW_ROOT=1` | | Allow running as root. Not recommended. Set it on the same command (`LEWBOX_ALLOW_ROOT=1 lewbox install …`) or `export` it |

## Files

| File | Written by | Mode |
|---|---|---|
| `~/.local/share/lewbox/lewbox.db` | The orchestrator, and the CLI in local mode | Your umask; the folder is `0700` |
| `~/.local/share/lewbox/keyring.key` | Same, on first use | `0600`. Refused if anyone else can read it |
| `~/.config/lewbox/config.json` | `login`, `context use` | `0600` |
| `~/.config/lewbox/credentials.json` | `login`, `logout` | `0600` |
| `~/.config/lewbox/node.json` | `install`, `node add`, `update` on a node | `0600`. No secrets |
| `~/.cache/lewbox/aerolvm/<tag>/install.sh` | `install`, `node add`, `update` | The verified installer that was run |

`$XDG_DATA_HOME`, `$XDG_CONFIG_HOME` and `$XDG_CACHE_HOME` move these folders.

On each node, Lewbox also writes its own system files: an env file, a create policy, a systemd drop-in, and by default an egress file. See [What Lewbox changes on a machine](what-lewbox-changes.md#lewboxs-settings).

## Pinned AerolVM version

This Lewbox release installs AerolVM **v0.7.11** by default. It checks the installer against the SHA-256 built into the binary: `2ed7997e46ddf0badbdadabc32abdabe26d786815ee9375ec00a31a14abdfdda`. Other versions are checked against that release's `checksums.txt`, and Lewbox warns that they are untested.
