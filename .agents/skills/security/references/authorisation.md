# Authorisation and privileged actions

Read when adding a role, permission, tenant-scoped route or privileged action.

Every route that acts on data names who may do it, and the answer comes from the server's own tables, never from the request. Permission names follow `codebase/naming` (`<resource>.<action>`, e.g. `project.store`, `tenant.member.destroy`). The status/404 rules are `backend/api`; the lock order and transactions are `backend/database`; sessions and the factor a fresh proof uses are `accounts/sign-in`; the hidden admin door and operator roles are `security/admin-console`.

## When to use

- Adding a role, a permission or a tenant-scoped route.
- Changing who may do something, or adding a membership change, removal or leave.
- Adding a sensitive action that needs fresh proof or a typed confirmation.

## Reference

| File | Read when |
| --- | --- |
| [authorisation/authorisation.md](authorisation/authorisation.md) | The grants table, route registration, loading the tenant, lock order, role rules, the matrix test |

## 1. Authorisation

- **Every mutation route names its permission** (`<resource>.<action>`, per `codebase/naming`) at registration. The router **MUST refuse to start** (panic/throw at boot) if a tenant-scoped mutation is registered without one. A route every member may do names an explicit "any member" permission, so "forgot" and "everyone" never look the same.
- **Every path to the same effect checks the same permission.** Bulk, batch, import, export, background-job and legacy routes enforce authorisation per item, because "authenticated" is never "authorised". Compare sibling routes for equivalent checks, not just presence, and a body field never widens what the permission allows.
- **One grants table** maps role to permissions. Nothing else encodes "admins can...". Unknown roles, scopes and modes grant **nothing** (fail closed: `default: return false`).
- **Tenant and user come from the authenticated context, never the request.** Load the tenant by joining through the caller's membership in one query; put tenant and role in the request context. NEVER accept `tenantId`, `userId`, `ownerId` or `role` from a body or query to decide access. Every query takes the tenant ID from context.
- Child records are looked up **by tenant AND public ID**. A project ID from another tenant (even one the caller belongs to) is a 404.
- **Recheck inside the transaction under locks.** A write that depends on authority (role changes, removals, leaving, invitations, deletes, key management) locks the tenant row (`SELECT ... FOR UPDATE`), re-reads the actor's role and the target, then acts. The middleware check is a fast path; the in-transaction check is the truth. Use one global lock order (e.g. user, then tenant, then children by ID) or you will deadlock.
- Invariants are checked under the same lock: "a tenant always has an owner" (409 on the last owner leaving/demoting), "an admin may only assign roles below admin", "an invitation can never grant owner".
- The API returns the caller's computed `permissions` with the tenant; the UI hides controls with them. The UI never keeps its own copy of the rules, and hiding is never the enforcement.
- Unguessable public IDs are not access control. Every route checks membership.

Detail (grants table, route registration, lock order, matrix test): [authorisation/authorisation.md](authorisation/authorisation.md).

## 2. Sensitive actions and secrets shown once

- **Fresh proof in the same request** for: deleting the account or a tenant, changing password or email, exporting personal data, creating or broadening API keys, viewing or regenerating recovery codes, disabling a second factor (password **and** code).
- **The server chooses the factor** from the locked account row: second factor enabled means an authenticator/recovery code; otherwise the current password. The client cannot pick the weaker one; a correct password with no code when a code is required is refused.
- Proof is checked **inside the action's request and transaction**, never by a separate "verify" endpoint whose success is remembered. (A UX pre-check endpoint is fine, but the action checks again.)
- High-blast-radius deletes add a typed confirmation (the tenant's current name), rechecked under the lock.
- A wrong proof is **422 on the field**, not 401, and a refused action leaves earlier state usable (a pending request, an unused code).
- **Secrets shown once:** a created API key, a TOTP seed, recovery codes. Returned only in the creating response, with `Cache-Control: no-store`. The client keeps them in the dialog's component state only; never in a global data cache, `localStorage`, URL, toast, log, event, error report or export. Navigating away or closing discards them. There is no "show again" endpoint.

Detail: [authorisation/authorisation.md](authorisation/authorisation.md).

## Pre-merge checklist

- [ ] Every tenant-scoped mutation names a permission; the router would refuse to boot without it; the role x route matrix test has a row for it.
- [ ] Tenant and user come from the auth context; no access decision uses a body/query ID, owner or role.
- [ ] Bulk, batch, import, export, job and legacy paths enforce per-item authorisation equal to their sibling routes; no body field widens a permission.
- [ ] Authority-dependent writes recheck under a lock inside the transaction, in the global lock order.
- [ ] Sensitive actions take fresh proof chosen by the server, checked in the same transaction.
- [ ] Secrets shown once: `no-store`, component state only, never logged/cached/exported.
