---
name: ui-verify
description: Run when the user asks to verify a UI change before calling it done. Covers state pages, stress cases, building from a design, slowed animations, diff review and phone/desktop widths.
argument-hint: "[component or page]"
disable-model-invocation: true
---

# Verify UI states

A UI change is done when someone has looked at every state it can reach, not when the happy path compiles. This command is the workbench: a throwaway page per component, the stress cases its inputs allow, the comparison against a design, the animation at a tenth of its speed and the removed lines of a diff. It reports what it saw; the fix belongs to the skill that owns it, and automated tests to `testing/ui-tests`.

`$ARGUMENTS` may name the component or page. If not, verify the change in the current diff.

## When to use

- Before calling any UI change done.
- Building from a design file or screenshot.
- Reviewing a frontend diff.
- Checking a component at phone and desktop width.

## Reference files

| Read | When |
| --- | --- |
| [references/verifying-states.md](references/verifying-states.md) | State pages, stress scenarios, design comparison, slowed animations, diff review |
| [references/mobile-and-desktop-checks.md](references/mobile-and-desktop-checks.md) | Before calling any UI done: phone and desktop checks |

## 1. Mobile and desktop

- **Check every UI change at phone width (~375 px) and desktop width** (full list in [references/mobile-and-desktop-checks.md](references/mobile-and-desktop-checks.md)) before calling it done: actions bottom right (stacked full width on phones, primary on top), header actions wrap below the title, tables scroll horizontally inside their container, page numbers hide on small screens, touch targets ≥ 44 px, nothing widens the page.

## 2. See every state before calling it done

- **Look at the states, don't assume them.** For a non-trivial component, render each state its code can reach (loading, empty, error, one, many, stale, each role) on a throwaway dev-only page fed with product-shaped fixtures, plus the stress cases its inputs allow (long and unbreakable text, emoji, RTL, 320 px, 200 % zoom, both themes). Building from a design maps every value to an existing token and reports what was rounded. Reviewing a diff reads the removed lines for lost labels, focus styles and motion guards. Details in [references/verifying-states.md](references/verifying-states.md).
- **Never claim a visual check you didn't do.** No browser at hand: say so and hand over the URL.

## Pre-merge checklist

- [ ] Checked at phone and desktop width, light and dark.
- [ ] Every reachable state and the relevant stress cases seen in a browser (or stated as not verified).
- [ ] A design build maps every value to a token and lists what was rounded.
- [ ] Removed lines read for lost labels, focus styles, announcements and motion guards.
- [ ] Every **Before you finish** detection in the references touched by the change checked against the diff.
- [ ] State page, fixtures and route removed; tests per `testing/ui-tests`.
