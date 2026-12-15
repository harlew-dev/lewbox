# Invitations and email blocks

Read when building invitations, invitation links or a block-this-address flow.

Inviting must answer the same for a registered, an unregistered and a blocked address; the tenant's own members list is the only place the inviter learns a fact. A block must never be observable to the person who triggered the mail. The principle is in `accounts/enumeration`; account deletion is `accounts/account-changes`; link tokens and their storage are `accounts/tokens`; mail delivery and the block-list check are `production/email`; role rules are `security/authorisation`; names are `codebase/naming`.

## When to use

- Building or changing tenant invitations, the invitation link page, check or accept.
- Adding an "email me never again" / block-this-address link.
- Changing what an inviter, an invitee or a tenant log can see.

## Reference

| File | Read when |
| --- | --- |
| [invitations/invitations-and-blocks.md](invitations/invitations-and-blocks.md) | The invite route and per-caller table, the link page, check and accept, who sees what, email-block rules and the shared email-keyed lock |

## 1. Invitations

- **Inviting** answers an identical 201 for registered, unregistered and blocked addresses; only "already a member of this tenant" (which the inviter can already see) differs. The link page always offers both sign-in and sign-up. Sign-in and sign-up never look up invitations; joining needs the token **and** a matching signed-in address.
- **MUST** hide `invitation.sent` from tenant-visible logs, and write the real reason next to the rule: its absence reveals a blocked address.

## 2. Email blocks

- **Email blocks:** only accountless addresses can be blocked (security mail is never suppressed); every send checks the list and treats a refusal as done; only a holder of the inbox's link or code ever sees the word "blocked".
- **ALWAYS** serialise sign-up completion, block and email-change completion with **one email-keyed lock**.

Detail: [invitations/invitations-and-blocks.md](invitations/invitations-and-blocks.md).

## Pre-merge checklist

- [ ] Inviting answers an identical 201 for registered, unregistered and blocked addresses; only already-a-member, already-invited and the per-address 429 differ.
- [ ] The store's only `users` read is the membership join for this tenant; the same queries run for every address.
- [ ] `invitation.sent` is hidden from the tenant log, with the real reason written down.
- [ ] `check` and `accept` answer one dead-token 422; accept needs the token and a matching signed-in address (403 otherwise).
- [ ] Accept and revoke lock account, then tenant, then invitation in the same order; a racing suspension is 401, never 500.
- [ ] Sign-in and sign-up never look up invitations; joining needs deliberate navigation state.
- [ ] Email blocks: only accountless addresses can be blocked; every send checks the list and treats a refusal as done; "blocked" is shown only to a link or code holder.
- [ ] Sign-up completion, block and email-change completion share one email-keyed lock.
