# Sign-up and email verification

Read when building sign-up, the code page, resend, email verification or policy agreement.

**No account exists until a code sent to the inbox is typed back, and every step before that looks the same for a new, taken, blocked or suspended address.** Sign-up is the last place an app would otherwise say "this email is registered"; verification closes it. The principle behind every rule here is in `accounts/enumeration`.

Rate-limit mechanics are `security/rate-limits`; code and token storage is `accounts/tokens`; mail templates and delivery are `production/email`; route and event names are `codebase/naming`; the status codes and error bodies are `backend/api`.

## When to use

- Building or changing sign-up, the "enter the code" page or resend.
- Adding email verification for existing accounts.
- Adding policy agreement at sign-up.

## Reference

| File | Read when |
| --- | --- |
| [sign-up/sign-up-and-verification.md](sign-up/sign-up-and-verification.md) | The full routes, handler order, listener, code page, per-caller table, codes, verification-off mode, unverified accounts, policy agreement, UI rules and tests |

## 1. Sign-up: no account until the inbox answers

- **MUST** run with email verification **on** in production; the server refuses to start otherwise. Verification-off sign-up necessarily answers 409 for a taken address (fold "blocked" into that same 409) and is for development only.
- Register: validate → `auth:per-ip` → `register:per-ip` → `register:per-email` → `register:global` → hash (always) → insert a **pending row** → set a `Strict` flow cookie → **202 `{verificationRequired, email}`** for every address.
- The listener decides: new address → a code; taken → "You already have an account" (no code; capped **in the listener**, e.g. 5/day); blocked → nothing (`Send` refuses).
- **ALWAYS** store an HMAC on every pending row; a taken or blocked address gets the **HMAC of a code nobody is sent**, so every guess fails exactly like a wrong code.
- **ALWAYS** find pending rows by the **cookie digest, never by email**: otherwise an owner can complete a stranger's simultaneous sign-up, with the stranger's password.
- The right code takes the **email-keyed lock**, rechecks the block list (401 "blocked", code holder only) and creates the user with `ON CONFLICT DO NOTHING` (409, code holder only).
- **NEVER** put requester-typed text (a name) in mail sent to an inbox the requester hasn't proven.

Detail: `sign-up-and-verification.md` in this skill.

## Pre-merge checklist

- [ ] Verification is on in production; the server refuses to start with it off (or with verification on and mail off).
- [ ] Register validates from the body only, then runs the per-IP, per-email and global limits, always hashes, inserts a pending row and answers an identical 202 for every address; no `users` or block-list read.
- [ ] Every pending row carries the HMAC of a code (or of an unsent code when taken or blocked) and is found by cookie digest, never by email.
- [ ] The verify step treats junk as a wrong code, takes the email-keyed lock, rechecks the block list and creates the user with `ON CONFLICT DO NOTHING`.
- [ ] Every address reaches the same code page; mail text has no requester-typed text; help copy is identical for everyone.
- [ ] Codes are 6 digits, HMAC-stored, 15 minutes, 5 tries, and capped per email from anywhere.
- [ ] Existing unverified accounts verify while signed in; "verification required" gates every route except a tested allow-list.
- [ ] Policy versions are accepted only from the body and only the current ones.
- [ ] Comparison tests: register, check, resend and wrong codes are byte-for-byte for new, taken and blocked addresses; tables touched never include `users`.
