# Contract drift: tests that read the server's source

Read this when the client keeps a copy of something the server decides, and you need a test that catches the two drifting apart.

When the client keeps a copy of something the server decides, a test compares the two **from the server's actual source**:

| Client copy | Compared with |
| --- | --- |
| sortable columns, filter values | the server's sort/filter allow-list |
| role and permission names, what each role may do | the server's permission table |
| event types and groups shown in filters | the server's event catalogue |
| client route patterns used in error reports | the server's list of client routes, and the router config |
| admin list sort keys | the admin handlers' allow-lists |

```
src = readFile("../api/internal/store/projects.<ext>")
serverSorts = extractAllowList(src, "projectSorts")       # a regex or a parser
expect(serverSorts.length).toBeGreaterThanOrEqual(3)       # found something real
expect(new Set(clientSorts)).toEqual(new Set(serverSorts))
```

- **Always assert a minimum count.** A file moved or renamed must fail the test, not make it compare two empty lists.
- **Check both directions.** The frontend test pins the client's list to the server's source; a **server integration test** also requests every key the client can send (each sort key, both directions, each filter value) and expects 200. The first catches a list edited on one side; the second catches a key both lists agree on but the server's parser or query still refuses.
- **Prefer** a generated shared artifact (OpenAPI, JSON schema, generated types) when the stack supports it, and test that the generated file is up to date (regenerate in CI and diff). Source-reading tests then cover only what generation can't.
- The failure message says which side to change and where.

The test itself sits with the frontend's unit tests (`testing/ui-tests`). The server-side half belongs to the endpoint's own integration test.
