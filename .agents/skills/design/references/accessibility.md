# Accessibility

Read when adding a control, focus, form field, image, chart, table or tooltip; applies to every UI change.

Accessibility is part of "done" for every UI change, not a later pass. The component foundation should supply most ARIA and keyboard behaviour (check it does); these rules cover what it can't know. How to test it is `testing/ui-tests`. Route-change focus is `frontend/ui-routing`; reduced motion is `design/motion`; focus rings and state styling are `design/design-system`; hit areas in layouts are `design/layout`.

## When to use

- Every UI change.
- Adding a control, a form field, a dialog, a table, a tooltip or a chart.
- Handling focus, announcements, keyboard behaviour or zoom.
- Reviewing a diff for lost labels, focus styles or announcements.

## Reference files

| Read | When |
| --- | --- |
| [accessibility/accessibility.md](accessibility/accessibility.md) | Every UI change; charts and data visualisations in particular |

## 1. Accessibility

- Keyboard reachable, visible focus, accessible names, errors announced (`role="alert"`), statuses announced (`role="status"`), reduced motion, focus returned to the opener when an overlay closes.
- Hidden UI is out of the tab order and the accessibility tree, not just transparent.
- Native elements before ARIA; a skip link before repeated navigation; live regions rendered empty before their text changes; never block paste; never `maximum-scale=1`; nothing the user needs disappears on a timer (error and Undo toasts stay until dismissed).
- **Charts:** SVG `aria-hidden`; the figure carries a one-sentence summary and a visually hidden table of every value; a visible "Show as table" toggle; series colours in a fixed order, never status colours; tooltips and click-to-zoom are shortcuts, never the only way.

## Pre-merge checklist

- [ ] Keyboard, focus, names, announcements, reduced motion; charts have summary + table.
- [ ] Hidden UI is out of the tab order and the accessibility tree.
- [ ] Forms have labels, `autocomplete`, the right `type`/`inputmode`, paste allowed and errors under the field.
- [ ] Hit areas reach 44 × 44 px on touch and never overlap.
- [ ] The page works at 200 % text, 320 px wide, and without `maximum-scale=1`.
- [ ] Tests per `testing/ui-tests`.
