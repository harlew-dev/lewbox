# Password, email, deletion and notices

Read when building a password reset, password or email change, account or tenant deletion, or the notice after one.

These are the changes an attacker makes first after a hijack, so each one proves ownership in the request and tells the owner afterwards. The enumeration principle behind them is in `accounts/enumeration`; fresh proof is chosen the same way as in `accounts/sign-in`; emailed links and codes are `accounts/tokens`; mail delivery is `production/email`; the account lock is `accounts/sign-in`.

## When to use

- Building password reset, a signed-in password change or an email change.
- Deleting an account or a tenant.
- Adding or changing a security notice.

## Reference files

| File | Read when |
| --- | --- |
| [account-changes/password-and-email-changes.md](account-changes/password-and-email-changes.md) | Forgot password, signed-in password change, email change, security notices |
| [account-changes/deletion.md](account-changes/deletion.md) | Account and tenant deletion, erasure |

## 1. Password reset

- **Reset request:** 202, empty body, **no lookup**; the listener mints the token and sends nothing for unknown, suspended, pre-creation and pre-email-change requests. Links: 256-bit, digest stored, 30 min, single use, one live per user, built from the configured origin.
- **Reset completion:** lock user then link; delete every session; clear the lock; verify the email; **sign nobody in**; MFA stays on; notify the owner.

Detail: [account-changes/password-and-email-changes.md](account-changes/password-and-email-changes.md).

## 2. Change password

- **Change password:** the factor comes from the locked row (MFA on → a code **instead of** the password); "must differ from current" is checked **after** the factor passed and rolls back so the code isn't consumed; every session deleted, this browser rotated; notify the owner.

Detail: [account-changes/password-and-email-changes.md](account-changes/password-and-email-changes.md).

## 3. Change email

- **Change email:** fresh proof; no destination lookup in the request; a taken destination's owner gets an "Email change requested" notice and the requester's pending row holds an HMAC of an unsent code, so `state` advances identically; the right code then a taken **or** blocked address → one generic 409. Notify both inboxes (the old notice never shows the new address); revoke every session; bump the email generation.

Detail: [account-changes/password-and-email-changes.md](account-changes/password-and-email-changes.md).

## 4. Deletion

- **Deletion** of an account or tenant needs fresh proof chosen by the locked row: **a code when MFA is on**, the password otherwise; tenants also need the typed name, rechecked under the lock. A non-member gets the same 404 as a missing tenant.
- **Erasure is time-bounded per address owner**, the current address included.

Detail: [account-changes/deletion.md](account-changes/deletion.md).

## 5. Security notices

- **ALWAYS** send fixed-text security notices for password changed/reset, MFA turned off, email changed (both inboxes) and a successful sign-in during a lock.

The rule and its exceptions are in [account-changes/password-and-email-changes.md](account-changes/password-and-email-changes.md) (Security notices).

## Pre-merge checklist

- [ ] Reset request answers 202 with no lookup; the listener mints the token and sends nothing for unknown, suspended, pre-creation and pre-email-change requests.
- [ ] Reset completion locks user then link, deletes every session, clears the lock, verifies the email, signs nobody in, keeps MFA on and notifies the owner.
- [ ] Change password takes the factor from the locked row; same-as-current is checked after the factor passed and rolls back.
- [ ] Change email does no destination lookup in the request; a taken destination gets the HMAC of an unsent code; completion gives one generic 409 for taken or blocked; every session is revoked; the email generation is bumped.
- [ ] Deletion takes fresh proof chosen by the locked row (a code when MFA is on); tenants also take the typed name, rechecked under the lock.
- [ ] Notices are sent for password change/reset, MFA off, email change (both inboxes) and sign-in during a lock.
