# Layout

Read when laying out a page or fixing spacing, overflow or direction.

Layout is grouping, order and breathing room before it is columns or breakpoints. Space groups content, shapes reinforce that grouping, and lines are the last resort. A few shared edges and spacing steps repeat everywhere, and the structure holds when text grows, the viewport shrinks or the direction mirrors. The phone and desktop checks are `ui-verify`; type is `design/typography`; surfaces are `design/design-system`; action placement is `frontend/ui-forms`.

## When to use

- Grouping, spacing, alignment or ordering content.
- Building a responsive page or a component that adapts inside different containers.
- Fixing overflow, clipping, safe areas or RTL mirroring.
- Planning for long strings and zoom.

## Reference files

| Read | When |
| --- | --- |
| [layout/layout.md](layout/layout.md) | Grouping, spacing, alignment, responsive structure, overflow, RTL, room for translation |

## 1. Layout

- **Group with space before lines** (between-group gap ≥ 2× within); DOM order is visual order; `minmax(0, 1fr)`, `100dvh`, container queries, logical properties; text boxes grow, never fixed heights. Details in [layout/layout.md](layout/layout.md).
- **Every interactive element looks interactive**, and status or metadata never borrows a control's shape.
- **One primary action per view**; more than about three secondary actions go behind a ⋯ menu.
- **Breakpoints come from content, not device presets**; page-level adaptation uses media queries, a reusable component uses a container query.
- **Check `320px` width and 200 % zoom** before calling the layout done.

## Pre-merge checklist

- [ ] Layout rules hold: space groups before lines, DOM order matches visual order, `minmax(0, 1fr)`, `100dvh`, logical properties, growing text boxes.
- [ ] Controls are distinct from content; no more than three loose secondary actions.
- [ ] Container queries for reusable components; breakpoints from content.
- [ ] Checked at `320px` and 200 % zoom.
- [ ] Every **Before you finish** detection in [layout/layout.md](layout/layout.md) checked against the diff.
