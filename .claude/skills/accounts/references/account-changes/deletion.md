# Account and tenant deletion

Read this when deleting an account or a tenant, or erasing a person's data. Fresh proof is the rule in `accounts/sign-in` and `security/authorisation`; invitations and blocks are `accounts/invitations`; the privacy policy and data map are `security/privacy`.

## Account deletion

```
DELETE /api/auth/me {currentPassword | code}       # JSON body; CSRF; recovery-style limits
```

- **Fresh proof chosen by the locked row:** password when MFA is off; **a code (authenticator or recovery) when MFA is on**. A password alone on an MFA account → 422 `code`. A stolen session plus a phished password must not destroy an MFA-protected account.
- In one transaction: lock every tenant the user owns in ID order; refuse with 409 `{error, tenants: [{id, name}]}` (only the caller's own tenants) while they're the only owner of any; take the tenant graph lock before cascading.
- Cascade: sessions, API keys, pending email changes, MFA rows, memberships. The cookie is cleared; other tabs get 401.
- `auth.account_deleted` carries only the public user ID.
- **Erasure is time-bounded per address owner:** redact the address (and the name beside it, and its pseudonymised form) only in events from the periods **this account owned it**: each former address up to its `released_at`, and the **current address from its `owned_from` onwards**. Otherwise deleting the current owner of a recycled address erases a previous owner's audit trail.
- The address can register again afterwards.

## Tenant deletion

```
DELETE /api/tenants/{tenant} {name, currentPassword | code}       # owners only
```

| Caller | Answer |
| --- | --- |
| Owner, right name and proof | 204; memberships, projects, invitations, keys, idempotency records cascade; events keep `tenant_id = NULL` |
| Owner, wrong name | 422 `name` (checked first: members already know it) |
| Owner, wrong proof | 422 `currentPassword` or `code` (code when MFA is on) |
| Non-owner member | 403 |
| Non-member, missing or malformed tenant | the same 404 "Tenant not found." |
| Other members afterwards | 404, identical to "never existed"; invitation links → the dead-token 422 |

- Recheck the name under the tenant lock, so a stale tab can't delete after a rename.
- Audit each proof check (`auth.password_checked {step: "destroy_tenant"}` or the MFA equivalent).
