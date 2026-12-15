---
name: design
description: "Use when touching anything users see: a component, colour, type, spacing, animation, label or error. Covers the design system, colour, typography, layout, motion, accessibility and copy."
---

# Design

How interfaces look, move, read and work for everyone. Accessibility and copy apply to every UI change. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `design/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [design-system](references/design-system.md) | Adding or styling a component |
| [colour](references/colour.md) | Adding a colour, extending a palette or checking contrast |
| [typography](references/typography.md) | Setting a type scale, sizing text, truncating a value or loading a font |
| [layout](references/layout.md) | Laying out a page or fixing spacing, overflow or direction |
| [motion](references/motion.md) | Adding or reviewing any animation or transition |
| [accessibility](references/accessibility.md) | Adding a control, focus, form field, image, chart, table or tooltip; applies to every UI change |
| [ux-copy](references/ux-copy.md) | Writing a label, title, toast, error, empty state, placeholder or confirmation |

## Always

- Reuse or extend an existing component; role-named tokens only, never raw colours, never colour alone.
- Keyboard and screen-reader usable: names, focus, live regions, hit areas.
- Every visible word is sentence case, specific and in the product's voice; never render text taken from the URL.
- Animate only with a reason, respect reduced motion, and never report a contrast value you didn't measure.
