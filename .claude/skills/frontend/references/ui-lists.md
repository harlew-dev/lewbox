# Lists and pagination

Read when building a table, list, search, filter or pagination.

How a list keeps its state in the URL and renders it with one paginated-table component. The API side of paging, search, filters and sort is `backend/api-lists`; the data hook is `frontend/ui-data`; list copy is `design/ux-copy`.

## When to use

- Building a list, table, search, sort, filter or pagination.
- Adding a cursor list, an infinite list, a filters dialog or a ⋯ row menu.
- Adding a change log or activity list.

## Reference files

| Read | When |
| --- | --- |
| [ui-lists/lists-and-pagination.md](ui-lists/lists-and-pagination.md) | Tables, search, sort, filters, page selectors, cursor and infinite lists |

## 1. Lists

- **The URL is the list's state** (page, search, filters, sort). **One canonical URL per state:** omit defaults and page 1, so each state has one URL and one cache key. Parse forgivingly: invalid values fall back to defaults; normalise search exactly as the API validates.
- **Search, filter and sort changes reset to page 1.** Search waits 300 ms after typing, then navigates with `replace` so history doesn't fill with keystrokes.
- **Sort:** clicking the current column reverses it; another column starts in its natural direction (names ascending, dates descending). The sorted `<th>` carries `aria-sort`. Sort fields mirror the API's allowlist.
- **Table states:** skeleton before the first page; previous page dimmed while the next loads; past the end: "There’s nothing on page 7" + "Go to last page"; **empty** (no records: explain and offer Create) differs from **no matches** (offer clearing the filters); load errors in a notice **above, never inside** the table.
- **Footer:** "Showing 21–40 of 57" left, page selector right, only with more than one page. Page links are real links. Rows link to their record; row actions live in a ⋯ menu in the last column.
- Menus and pickers use infinite lists; many filters go in a Filters dialog shown as removable badges. Details in the reference.

## Pre-merge checklist

- [ ] List state in the URL, canonical, page 1 on change, debounced search with `replace`, `aria-sort`.
- [ ] Table states cover skeleton, loading, empty, no matches, past the end and load error above the table.
- [ ] Footer count and page links only when there is more than one page.
- [ ] Rows link to their record; actions are in one ⋯ menu.
- [ ] Cursor and infinite lists follow the reference; selections live apart from the visible results.
- [ ] Tests per `testing/ui-tests`.
