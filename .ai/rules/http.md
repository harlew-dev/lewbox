---
paths:
  - "internal/httpapi/**"
---

<!-- harrisonclewis/skills:start -->
# HTTP endpoints

Load `backend/api` and `codebase/naming`; also `security/authorisation` for a mutation or tenant-scoped route, `backend/api-lists` for a list endpoint, `security/rate-limits` for a route that creates rows, sends mail or checks a secret, `security/defaults` for anything signed out.

- Errors are `{"error": "..."}` with `field` when one input is at fault; a 500 says only "Something went wrong" plus the request ID.
- Missing, malformed, another tenant's and not-a-member are the same 404; check tenant before permission.
- Bodies are capped, strict and single-object; unknown fields are 400; nothing is coerced.
- Handlers never build queries; the tenant comes from the path and the user from the session.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- Errors are `{"error": {"code", "message", "details"}}`, not `{"error": "..."}`: a stable `code` for scripts and the CLI, a human `message`, and `details` naming the field when one input is at fault. The CLI's `--json` stays byte-identical to the API body. A 500 is still code `internal` with a generic message and the request ID; its cause never reaches the body.
- Public IDs are UUIDv7 (std `uuid`), not prefixed IDs. Shape is still checked before any query (a malformed ID is the ordinary 404), and names and slugs looked up like IDs must never parse as a UUID.
- JSON field names are snake_case, not camelCase.
- A workspace's routes name it in the path (`/v0/organizations/{organization}/…`). The sandbox, snapshot, archive, usage and region routes also exist without one (`/v0/sandboxes`, …), for instance admins across every workspace. Anyone else gets 400 "choose a workspace" there (`GET /v0/regions` gives a signed-in customer an empty list). A blank `{organization}` is a 404 and never falls through to all workspaces.
