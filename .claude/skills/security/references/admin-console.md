# Admin console and privileged actions

Read when adding anything staff can see or do about other users.

Every capability a stolen admin session has, an attacker has. The console is built so no single compromise opens it, every power is reversible, bounded and audited, and the irreversible or escalating powers stay on the CLI.

Related skills: `security/csrf-and-headers` (the CSRF and Origin checks before the key check), `production/web-delivery` (the separate admin build), `production/config` (the route key settings), `security/privacy` (audit retention), `security/rate-limits` (the admin action and read budgets).

## When to use

- Adding **anything staff can see or do** about other users.
- Building a staff-facing page, action, CLI command, role or admin session rule.

## Reference files

| File | Read when |
| --- | --- |
| `references/admin-and-privileged-actions.md` | Before building any staff-facing page, action, CLI command or role. |

## 1. Non-negotiables

Every capability a stolen admin session has, an attacker has.

- **The layered door:**
  - a **hidden path key** (it hides, it doesn't authenticate; every miss is the ordinary 404);
  - an optional IP allowlist or zero-trust proxy;
  - a **separate admin session** (`SameSite=Strict`, 15 min idle / 8 h max, bound to the key);
  - **password + MFA at every admin sign-in**;
  - a **step-up window** (5 min, a fresh code) and a **written reason** (10–500 chars, no control or bidi characters) for every write.
- **Roles are granted out of band** (CLI only, never UI or API). The default is a read-only `viewer`; `operator` acts. Enforce roles at route registration: an unwrapped mutation refuses to start.
- **NEVER act on yourself or on another admin** (except signing them out). Suspending, resetting MFA for or revoking an admin is CLI only.
- **MUST audit every read**, not just writes. Write the action's audit event in the **same transaction** as the change. Name the admin in the payload, with scope columns empty, so deleting the subject doesn't delete the record.
- **Fail closed** everywhere except the IP block list, which fails open on purpose so availability doesn't depend on it.
- **Key rotation with a previous slot:** the previous key keeps existing sessions only and never opens sign-in. A leaked key is replaced outright.
- **Bounded blunt tools:** every block expires and has a maximum width, bulk retries are capped, exports are capped and defused against CSV injection, and expensive reads have deadlines. **Deliberate omissions** (no impersonation, no editing user data, no console deletion) are written down.
- **Ship admin code in a separate build**, never in the public bundle. Enforce that in the build.

## Pre-merge checklist

- [ ] The admin console sits behind a hidden key, a separate session, MFA, step-up and a reason. Roles are granted by CLI only.
- [ ] Every admin read and write is audited in the same transaction. Admins can't act on themselves or other admins.
- [ ] Admin code is absent from the public bundle. Admin paths are out of proxy logs and shared caches.
- [ ] Deliberate omissions are documented. The admin list is reviewed quarterly.
