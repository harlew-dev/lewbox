# Motion

Motion is functional first: it shows where a surface came from, that a state changed and that an action landed. Before choosing a curve, decide whether to animate at all — removing an animation is a valid fix.

- **Animate only where motion carries information** (a popup's origin, a state that changed, content that is new). **Expressive motion** — stagger, blur, longer travel — is for rare moments: a view's first load, a success step, an empty state. Never for routine work.
- **How often it is seen decides whether it moves.** Keystrokes, row hovers and the content behind a tab change instantly, or with a transition of ≤ 150 ms on `opacity` or `background-color`. A menu opened many times a day (a context menu, a command menu) does not animate open; it may animate as it closes. A settings-page menu may animate both ways.
- **Every animated change leaves a static cue** (a colour, icon or label). Motion is never the only feedback.
- **Transitions for interactive state, keyframes for one-off sequences.** A transition retargets when the user reverses mid-flight (closing a drawer that is still opening); a keyframe runs a fixed timeline and snaps or restarts. Hover, toggle, open and close are transitions.
- **Duration grows with size:**

  | Element | Enter |
  | --- | --- |
  | Tooltip, badge, small element | ~150 ms |
  | Menu, dropdown, popover | ~200–250 ms |
  | Dialog, drawer, panel | ~300–400 ms |
  | Page enter (fade and lift) | 200 ms |

  An exit is shorter than its enter — around 150 ms — and never travels the container's full height. Timings come from the motion tokens, not a number per component.
- **Ease-out for everything that enters, exits or changes state; linear for continuous loops** (spinners, progress, skeletons). A physical settle needs no spring in CSS: use a strong ease-out such as `cubic-bezier(0.2, 0, 0, 1)` at the same duration. **NEVER bounce or overshoot.**
- **Scale shrinks as the element grows:** a tooltip or menu enters from 0.96–0.97, a dialog or panel from 0.98–0.99 (a large surface scaling from 0.95 changes too much of the screen). A panel exits to 0.99, a smaller change than its enter.
- **Scale from the trigger.** An anchored popup points `transform-origin` at the side its trigger sits on, using the variable the positioning code publishes, so the origin follows when the popup flips. A badge or indicator scales from its corner; a dialog centred on the screen keeps the centre.
- **Travel only far enough to show direction:**

  | Movement | Distance |
  | --- | --- |
  | A text swap | ~4 px |
  | A page transition | 6–8 px, over 200 ms |
  | Dropdowns, tooltips, most elements | 8–32 px |
  | Drawers and side panels | Up to ~70% of their own width or height |

  A dropdown moves away from its trigger; a panel enters from the side it was opened from; tab content slides ~12 px from the side of the chosen tab; a hover/focus background or a current-page indicator slides between the items of a group.
- **Press scale 0.96 over ~150 ms** with ease-out, and **NEVER on a disabled button** (`:not(:disabled):active` — `:enabled` never matches a link). Where a pressed scale would distract, the component offers an opt-out (`static` prop or a variant).
- **Stagger only an infrequent entrance**, ~100 ms apart: split it into semantic chunks (title, description, actions), each entering with opacity, ~4 px of blur and ~12 px of travel over ~300 ms. Never stagger a menu, a tab or a keystroke.
- **No animation on the first render of a state swap.** The default state (a toggle already on, a tab already selected) paints in place rather than animating in on mount; only an intentional entrance animates.
- **Cross-fade an icon that swaps** on an infrequent state change (play → pause, copy → copied): scale from ~0.25, opacity 0 → 1, ~4 px of blur, over ~300 ms, both icons mounted in one grid cell so the size doesn't change. Hover-revealed row icons and tab icons change instantly.
- **Animate height by measuring an inner wrapper.** The container stays `height: auto` on both sides; measure an inner wrapper with a `ResizeObserver` and animate the outer element to that number. The measuring ref goes on the inner wrapper, never the element whose height animates. Give the first state a fixed height (the measurement is 0 until content mounts), and skip the animation where content changes every keystroke (a results list).
- **Name the properties.** `transform`, `opacity`, `filter` and `clip-path` skip layout. **NEVER `transition: all`** — it animates colours on a theme flip and re-runs layout on `width` and `padding`. A measured height is the one layout property worth animating.
- **`will-change` only after an observed jank**, naming the property (`transform`, `opacity`, `filter`), never `all` and never preemptively. Each layer costs memory, and a transform or filter layer becomes the containing block for its fixed descendants.
- **Suppress transitions during a theme switch.** Disable every transition, force a style flush, swap the theme, then restore after the next frame; otherwise every colour transition fires at once and the switch smears.
- **Reduced motion:** movement, scale and blur run only under `prefers-reduced-motion: no-preference`; under the preference they become a plain opacity fade, never an instant removal. A brief press scale may stay. A global stylesheet reset covers CSS transitions but not script-driven animation; gate both.
- **Replay a new animation slowed to 10 %** (devtools animation panel, or `document.getAnimations().forEach(a => (a.playbackRate = 0.1))`) before calling it done, then at full speed. Look for content appearing before its container has room, an empty gap before it shrinks, a 1–2 px jump on the first or last frame, a popup growing from its centre.
- **Leave no transform behind:** end at `transform: none`, because a leftover `transform` creates a containing block that breaks fixed and sticky children.
- **Nothing animates on arrival or when only the tenant changes**; key page transitions by pathname, not by search params.
- **Judge timing on a production build**, not the dev server (`frontend/ui-data`).
- **A sliding element measured in page coordinates inside a `position: fixed` pane** needs that pane marked as its own scroll root, or it slides in from a scroll's distance away.

## Before you finish

| Pattern | Fix |
| --- | --- |
| `transition: all` or `transition-all` | Name the properties that change |
| `animation:` on `:hover`, `.open` or another toggled class | A transition on the same properties |
| `active:scale-95`, `scale(0.9)` or any press below 0.96 | 0.96 over ~150 ms |
| A pressed scale with no `:disabled` exclusion | `:not(:disabled):active` |
| A tooltip or row hover transitioned over 150 ms | ≤ 150 ms on `opacity` or `background-color`, or none |
| A menu opened many times a day that animates open | Animate the close only |
| An exit as long and as far as its enter | ~150 ms, a small fixed distance |
| A modal or panel entering from below `scale(0.98)` | 0.98–0.99 |
| A popup anchored to a trigger with no `transform-origin` or a centre origin | The positioning code's origin variable |
| A spring or `bounce` with overshoot | ease-out, `cubic-bezier(0.2, 0, 0, 1)` |
| A spinner, progress bar or skeleton with `ease-out` | `linear` |
| `will-change: all`, or `will-change` on an element that never animates | Name the animated property, or delete it |
| `height: auto` animated on a container whose children swap | Measure an inner wrapper |
| A measuring ref on the element whose height animates | An inner wrapper |
| `opacity: 0` in a base rule that only an animation reveals | Hidden state in the `from` keyframe with `fill-mode: both` |
| Movement, scale or blur with no `prefers-reduced-motion` guard | Gate it; a plain opacity fade under the preference |
| A toggle or tab that animates in on mount | Paint the default state in place |
| A success toast with `duration: Infinity` | 5 s, paused on hover/focus |
| An error toast or one carrying an action that hides on a timer | Keep it until dismissed |
| A leftover `transform` after the animation ends | `transform: none` |
| A page transition keyed by search params | Key by pathname |
