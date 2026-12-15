# Forms and actions

Read when placing a button or building a form, dialog or confirmation.

Where buttons go, which style they take, in what order, and how forms, dialogs and confirmations behave. **Follow this for every button you add.** If a place matches none of these patterns, ask rather than invent a layout. Running an action and where its errors and success go is `frontend/ui-data`; button and dialog copy is `design/ux-copy`; list filters are `frontend/ui-lists`; one-time secrets in a dialog are `frontend/ui-secrets`.

## When to use

- Placing or styling any button.
- Building a form, a dialog or a confirmation.
- Adding a danger zone, a read-only field or a disabled Save.
- Deciding whether an action confirms or offers Undo.

## Reference files

| Read | When |
| --- | --- |
| [ui-forms/forms-and-actions.md](ui-forms/forms-and-actions.md) | Placing or styling any button, building a form, dialog or confirmation |

## 1. Forms and actions

- **Actions sit at the bottom right of what they act on; the primary is rightmost** (on top when stacked on phones). Sign-in pages are the only full-width exception.
- **At most one solid button per group.** Secondary that cancels/goes back: plain; alternative that does something: outline.
- **Red only for destructive actions**, and only in a danger zone, a confirmation's confirm button, or a danger item in a ⋯ menu. Sign out is not destructive.
- **Labels are verb + object:** "Create project", "Delete workspace". NEVER "OK", "Submit", bare "Delete".
- **A settings Save is disabled until something differs and would be accepted**, and says why in one of two wordings: "No changes made" or "Fill in required fields". **Every other form keeps submit enabled and validates on submit**: errors under the fields, `aria-invalid`, focus on the first invalid field.
- **Submit is `type="submit"` inside a `<form>`** so Enter works; every other button in a form is `type="button"`.
- **ONE confirmation component for every "are you sure?"**: names the target in its title, states the consequence, confirm label says what it does, runs through the action hook, keeps the dialog open with the error on failure. Heavy destruction adds type-to-confirm (and the password). **Delete is a confirmation dialog, NEVER a page.**
- **Reset dialog state on every opening** (key the dialog by an open counter), never key it by its target.
- **A value the user may see but not change is read-only, not disabled** (still focusable, selectable, copyable), with a lock and the reason.

## Pre-merge checklist

- [ ] Primary rightmost, one solid per group, red only for destruction, verb + object labels, disabled Save says why; other forms validate on submit.
- [ ] Confirmation via the one component; dialog state reset per opening; delete is not a page.
- [ ] Every button in a form other than submit is `type="button"`.
- [ ] Read-only fields are not disabled; danger zones start closed and stay out of the tab order.
- [ ] Tests per `testing/ui-tests`.
