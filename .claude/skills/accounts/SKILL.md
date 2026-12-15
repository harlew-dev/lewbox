---
name: accounts
description: "Use when building sign-up, sign-in, sessions, MFA, password or email changes, deletion, invitations, tokens or any signed-out flow. Covers enumeration-safe account flows."
---

# Accounts

Account flows designed so an outsider learns nothing from a request and only the inbox owner can act. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `accounts/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [enumeration](references/enumeration.md) | Building or reviewing a signed-out flow taking an email, ID, token or key |
| [sign-up](references/sign-up.md) | Building sign-up, the code page, resend, email verification or policy agreement |
| [sign-in](references/sign-in.md) | Building sign-in, sessions, MFA, the account lock or a step-up check |
| [account-changes](references/account-changes.md) | Building a password reset, password or email change, account or tenant deletion, or the notice after one |
| [invitations](references/invitations.md) | Building invitations, invitation links or a block-this-address flow |
| [tokens](references/tokens.md) | Creating a token, code, API key or emailed link, or a redirect that reads the URL |

## Always

- Every signed-out step answers the same for a new, taken, blocked or suspended address; branching happens in a listener after the response.
- Validate from the body alone before any lookup or per-email limit.
- Tokens are 256-bit CSPRNG values; bearer secrets are stored as SHA-256 digests, short codes as HMACs, compared in constant time.
- Sensitive changes need fresh proof in the same request and notify the owner afterwards.
