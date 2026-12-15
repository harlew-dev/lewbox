# Typography

Read when setting a type scale, sizing text, truncating a value or loading a font.

Type carries most of the hierarchy before colour or space arrive. Set it from one role-named scale, load the faces that scale names, and let the browser break lines wherever it can. The words themselves – punctuation, sentence case – belong to `design/ux-copy`; this skill is how they render. Colour is `design/colour`; spacing and layout are `design/layout`.

## When to use

- Setting a type scale, a font size, weight or line-height.
- Loading a font face.
- Truncating a value, wrapping text or aligning numbers.
- Sizing an input so iOS doesn't zoom.

## Reference files

| Read | When |
| --- | --- |
| [typography/typography.md](typography/typography.md) | Type scale, font loading, line-height, wrapping, truncation, numbers, inputs on iOS |

## 1. Type

- **A small role-named scale pairing size, unitless line-height and weight**; `rem` sizes; no weights below 400 under 18 px; `tabular-nums` on changing numbers; inputs ≥ 16 px on iOS. Details in [typography/typography.md](typography/typography.md).
- **Name sizes by role, never by look** (`text-body`, not `text-sm`). Keep the set small; emphasis inside a role is one weight step up, never a size change.
- **One UI face, at most one display face, two or three weights**, and load one `woff2` per weight and style the design applies.
- **Line-height is unitless and set by role**; text that wraps to three or more lines takes at least `1.4`.
- **Truncate the rendering, never the data**, and every truncated value keeps a way back to the full text.

## Pre-merge checklist

- [ ] Type rules hold: role scale, `rem` sizes, no weights below 400 under 18 px, unitless line-height, `tabular-nums` where digits change.
- [ ] Every weight and italic used has a matching face; no raw OpenType tags where a property exists.
- [ ] Long text wraps; truncation has `overflow`, `nowrap`/clamp and a way back to the full value.
- [ ] Inputs are 16 px on iOS.
- [ ] Every **Before you finish** detection in [typography/typography.md](typography/typography.md) checked against the diff.
