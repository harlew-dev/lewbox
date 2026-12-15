# Motion

Read when adding or reviewing any animation or transition.

Motion is functional first: it shows where a surface came from, that a state changed and that an action landed. Before choosing a curve, decide whether to animate at all — removing an animation is a valid fix. Overlays and their state styling are `design/design-system`; the full state and stress checks are `ui-verify`.

## When to use

- Adding or reviewing an animation, transition or keyframe.
- Choosing a duration, easing, scale or travel distance.
- Handling `prefers-reduced-motion` or a theme switch.
- Slowing an animation down to inspect it.

## Reference files

| Read | When |
| --- | --- |
| [motion/motion.md](motion/motion.md) | Motion rules, durations, easing, scale, travel, reduced motion and the detections |

## 1. Motion

- **Motion is rare, short and CSS-first:** high-frequency interactions don't animate; duration grows with size (≈150 ms tooltips, ≈250 ms menus, ≈300–400 ms dialogs), exits are shorter, popups scale from their trigger, never `transition: all`; under `prefers-reduced-motion` movement becomes a plain fade. Details in [motion/motion.md](motion/motion.md).
- **Animate only where motion carries information**, and how often it is seen decides whether it moves.
- **Every animated change leaves a static cue**; motion is never the only feedback.
- **Transitions for interactive state, keyframes for one-off sequences.**
- **Name the properties**; `will-change` only after observed jank, naming the property.
- **Leave no transform behind:** end at `transform: none`.

## Pre-merge checklist

- [ ] Motion only where it earns it, sized durations, named properties, a reduced-motion fade.
- [ ] Exits shorter than enters; scale from the trigger; no spring or overshoot.
- [ ] No animation on first render of a state swap; page transitions keyed by pathname.
- [ ] Every **Before you finish** detection in [motion/motion.md](motion/motion.md) checked against the diff.
- [ ] New animations replayed at 10 % speed, then at full speed (`ui-verify`).
