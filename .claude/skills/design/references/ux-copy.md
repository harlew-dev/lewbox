# UX copy

Read when writing a label, title, toast, error, empty state, placeholder or confirmation.

Every visible word: labels, titles, descriptions, toasts, errors, empty states, placeholders. Copy is UI; a wrong word is a bug. Button placement is `frontend/ui-forms`; toasts and their timing are `frontend/ui-data`; type rendering is `design/typography`; enumeration-safe wording is `accounts/enumeration`.

## When to use

- Writing any visible text: a label, title, toast, error, empty state or placeholder.
- Naming an action, a confirmation or a link.
- Formatting numbers, dates, names or plurals.
- Reviewing UI text before merge.

## Reference files

| Read | When |
| --- | --- |
| [ux-copy/copy.md](ux-copy/copy.md) | Writing any visible text: labels, titles, toasts, errors, empty states |

## 1. Copy

- Sentence case; verb + object on actions; toasts are a past-tense fact with a full stop ("Acme deleted."); a confirmation title is a question naming the target ("Delete Acme?"); descriptions only when they add something the title doesn't.
- **NEVER render text taken from the URL** (`?notice=` selects a fixed message by key; unknown keys show nothing): it is a phishing/content-injection vector.
- Links name their destination (never "Click here" or a bare "Learn more"); toggles describe the ON state; strings are built whole with plural rules, never concatenated.
- **Show the API's error message**; don't invent one. Never wording that reveals whether an account or address exists.
- Typography: ’ “ ” – … . Details in [ux-copy/copy.md](ux-copy/copy.md).

## Pre-merge checklist

- [ ] Copy follows [ux-copy/copy.md](ux-copy/copy.md); nothing from the URL rendered.
- [ ] Sentence case, verb + object actions, full-stop success toasts, question-form confirmation titles.
- [ ] Errors say what to do and use the API's message; no existence oracle.
- [ ] Strings are whole with plural rules; numbers, dates and lists go through `Intl`.
- [ ] Punctuation matches the reference exactly, and the tests match it (`testing/ui-tests`).
