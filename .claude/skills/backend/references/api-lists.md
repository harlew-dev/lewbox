# Lists: pagination, search, sort

Read when adding or changing any list, filter, search or sort endpoint.

Lists are paged, filtered and sorted **in the API, never in the browser**. This skill is the server-side contract; the client side is `frontend/ui-lists`. Status codes and error bodies are `backend/api`; the SQL behind the pager is `backend/database`.

## When to use

- Adding or changing a list endpoint.
- Adding a filter, a search box or a sort option.
- Choosing between numbered pages and cursor pages.

## Reference

| File | Read when |
| --- | --- |
| [api-lists/pagination.md](api-lists/pagination.md) | The full list contract, numbered and cursor pages, search escaping, sort maps, worked example |

## 1. The list envelope

```json
{"data": [{"id": "prj_j292s2S2j7Qx4B", "name": "..."}],
 "pages": {"current": 2, "total": 7, "perPage": 20, "items": 131}}
```

- `data` is always an array, **NEVER** `null`. `total` is at least 1 (an empty list is "page 1 of 1").
- A page past the end is `200` with `data: []` and the real totals (the client can jump back), not 404.
- Params: `page` (1-10 000, default 1), `perPage` (1-100, default 20), `q` (trimmed, at most 100 characters, case-insensitive), filters as enums, `sort` from an allowlist with `-` for descending (`-updated`). Plain digits only.
- **Sort keys map to fixed SQL**; no column name ever comes from input. **Every order ends with the internal ID** as a tie-break, or rows with equal values repeat or vanish between pages.
- **Search escapes `%`, `_` and `\`** before binding the `LIKE`/`ILIKE` pattern, so `50%` matches literally and `%` can't force a full scan of everything.
- **Scope before count:** one base query with the tenant `WHERE`, used for both the count and the rows. The pager adds only `LIMIT`/`OFFSET`, never a `WHERE`.
- **Log tables use cursor pages** (`{data, next}`, `before=<last id>`, no totals): counting millions of rows is the slow part and nobody pages to the middle of an audit log.
- Full contract, cursor rules and a worked example: [api-lists/pagination.md](api-lists/pagination.md).

## Pre-merge checklist

Lists
- [ ] `{data, pages}` envelope (or `{data, next}` for a log table); page past the end is 200 with `[]`.
- [ ] Sort from a fixed map, ending in the internal ID; search wildcards escaped; scope applied before count.
