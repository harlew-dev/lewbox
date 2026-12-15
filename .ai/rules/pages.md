---
paths:
  - "web/src/pages/**"
  - "web/src/app.tsx"
  - "web/src/main.tsx"
  - "web/src/lib/**"
---

<!-- harrisonclewis/skills:start -->
# Pages and screens

Load `frontend/ui-routing`, `design/layout`, `design/ux-copy` and `design/accessibility`; also `frontend/ui-data` when the page shows or changes API data, `frontend/ui-lists` for a table, list, search or pagination, `frontend/ui-forms` for a form or dialog.

- Before calling a UI change done, check its loading, empty, error and long-text states at phone and desktop widths; the user can run `ui-verify` for the full pass.

- Display data comes through the one cached resource hook keyed by path and user; mutations through the one action hook.
- List state lives in the URL.
- Every visible word follows `design/ux-copy`; never render text taken from the URL.
<!-- harrisonclewis/skills:end -->
