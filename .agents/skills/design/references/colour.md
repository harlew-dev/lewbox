# Colour

Read when adding a colour, extending a palette or checking contrast.

Colour is a small system of ramps, not a bag of values picked per screen. Build the ramps once, give every step a job, and let components reference roles only. Whether a pair is required to pass is `design/accessibility`; keeping meaning off colour alone is `design/design-system`; the surfaces that consume colour are `design/design-system`.

## When to use

- Adding or changing a colour, a ramp or a semantic token.
- Building dark mode or a high-contrast variant.
- Measuring contrast, or checking a gradient or wide-gamut value.

## Reference files

| Read | When |
| --- | --- |
| [colour/color.md](colour/color.md) | Colour ramps, semantic tokens, dark mode, contrast measurement |

## 1. Colour

- **One neutral ramp, one accent, only the status ramps in use**; components use semantic tokens only, never primitives; dark mode is its own tuned ramp; contrast is measured on the rendered pair. Details in [colour/color.md](colour/color.md).
- **Two tiers:** primitives named by hue and step (`--blue-600`) never appear in a component; semantic tokens named by role (`--color-accent`, `--color-surface`) are the only tier components reference.
- **One purpose per hue:** the accent means interactive and selected; status colours are only for that status; keep status hues at least `15°` from the accent.
- **Filled colour marks exactly one primary action per view**, on the background, not the label.
- **Never report a contrast value you did not measure.**

## Pre-merge checklist

- [ ] Colour rules hold: semantic tokens only, no raw values where a token exists, one purpose per hue.
- [ ] Dark mode is its own tuned ramp with one switching mechanism.
- [ ] Contrast measured on the rendered pair, in both themes, with alpha composited.
- [ ] Every **Before you finish** detection in [colour/color.md](colour/color.md) checked against the diff.
