---
title: Manage accounts
description: Create accounts, choose who can change things, and disable or remove people.
order: 3
section: Accounts
---

Every person who uses the orchestrator has an account: an email and a password. There are two kinds:

| | Can |
|---|---|
| **Instance admin** | Everything: clusters, nodes, accounts |
| **Regular account** | List and view clusters and nodes; view and change their own account |

Organizations and finer roles come later.

## Create an account

As an instance admin:

```bash
lewbox user create alice@example.com                    # regular account
lewbox user create bob@example.com --instance-admin     # admin
```

It asks for the new password twice (at least 12 characters, at most 128 bytes). In scripts, pass it on stdin with `--password-stdin`. The first admin is created [on the orchestrator's machine](../setup/run-the-orchestrator.md#create-the-first-admin).

## See accounts

```bash
lewbox user list
lewbox user get alice@example.com
```

```text
EMAIL              ADMIN  DISABLED  CREATED
alice@example.com  no     no        2h ago
bob@example.com    yes    no        5m ago
```

Commands that take an account accept its email or its ID.

## Change a password

```bash
lewbox user set-password alice@example.com     # admins, for anyone
lewbox user set-password you@example.com       # anyone, for themselves
```

When you're signed in to a remote orchestrator, this also asks for your current password. An instance admin setting someone else's password enters their own. The CLI prompts without echo on a terminal, and in scripts you pass `--current-password-file PATH` with the password on its first line. Local mode needs none.

This ends the account's other sessions, so a leaked password stops working everywhere at once. It doesn't revoke the account's [access tokens](access-tokens.md); revoke those with `lewbox token revoke`. Email-based resets come with email support.

## Disable or remove

```bash
lewbox user disable alice@example.com     # blocks sign-in, ends every session, revokes every access token
lewbox user enable alice@example.com
lewbox user remove alice@example.com      # deletes the account, its sessions and its access tokens
```

`disable` and `remove` ask you to confirm (`--yes` skips the question). Lewbox never lets you disable or remove the last enabled instance admin, so you can't lock yourself out.

## Next

- [Sign in](sign-in.md)
- [Security](../reference/security.md): how passwords and sessions are stored.
