# Email delivery

Read when adding an email template or anything that triggers mail.

Email is how attackers reach your users with your name on it, and how your server could become a spam cannon. Every email is triggered safely, rendered safely and delivered reliably.

Related skills: `security/rate-limits` (the `<feature>:per-email` limit on the trigger), `backend/domain-events` (the recorded events listeners send from), `production/alerting` (operational mail to admins), `security/privacy` (opt-in notifications and the suppression list), `production/config` (SMTP settings and secrets).

## When to use

- Adding **an email template**, or anything that triggers mail.

## Reference files

| File | Read when |
| --- | --- |
| `references/email-delivery.md` | Before adding a template or anything that causes an email. |

## 1. Non-negotiables

- **MUST** send from **background listeners** on recorded events, never in the request handler. Retry with backoff, and design for harmless duplicates (a fresh link replaces the old one).
- **MUST** rate-limit **the request that triggers mail** (`<feature>:per-email`, the same for every address), **never the send**. Security mail is never limited. Notifications are opt-in.
- **MUST** use an **autoescaping** HTML template engine. Never mark data as safe. Subjects are **fixed strings in code**. Recipients are bare addresses with **no CR/LF**. No header is built from user data.
- **Bodies:** mail a stranger can trigger contains **nothing the requester chose** (a code only). Use one call-to-action link built from the configured origin, never the Host header.
- **Block list:** mail that can reach non-users carries a block link and `List-Unsubscribe`. Every send checks the block list first, and the console can unblock but never block.
- **HTML and plain text** for every email. **No remote images** (they act as tracking pixels): inline `cid:` PNGs only. **Render every template at startup**; a broken one stops the server.
- Verify the sending domain with SPF, DKIM and DMARC before the first email.

## Pre-merge checklist

- [ ] Mail is sent from listeners with retries. Limits apply to triggers, never sends. Security mail is never limited.
- [ ] Templates autoescape, subjects are fixed, recipients are CR/LF-checked, there are no remote images, both parts exist, and templates are rendered at startup.
- [ ] Block list and `List-Unsubscribe` are in place on mail to non-users. SPF, DKIM and DMARC are published.
