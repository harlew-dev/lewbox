# Mobile and desktop checks

Look at every UI change at **phone width (~375 px)** and **desktop width (≥ 1280 px)**, light and dark, before calling it done:

- [ ] Actions bottom right; dialog actions stacked full width on phones with the primary on top.
- [ ] Page-header actions wrap below the title on phones; danger zone buttons drop below their text.
- [ ] Tables scroll horizontally **inside** their container; the page never scrolls sideways. Visually hidden tables sit in a visually hidden box (a table is never narrower than its text and would widen the page).
- [ ] Page numbers hidden on phones; Previous/Next remain.
- [ ] Touch targets ≥ 44 × 44 px on touch screens (an invisible touch-target span extends small buttons).
- [ ] The mobile navigation is a slide-over that closes on navigation; the tenant switcher is reachable in one tap.
- [ ] Nothing depends on hover (tooltips are shortcuts; touch has no hover).
- [ ] Toasts span the bottom on phones and don't cover the primary button for long.
- [ ] Long names truncate with an ellipsis and a full title, never overflow.

