## Skills and rules

Skills from [harrisonclewis/skills](https://github.com/harrisonclewis/skills) hold the detail; `.ai/rules/` says which apply to which files.

### Before planning or editing

1. Open `.ai/rules/index.md`, read every rule file whose globs cover the files in scope, and load everything those rules name. `backend/database` means: load the `backend` skill and read its `references/database.md` in full. A task that spans areas loads each area's. Creating, moving or splitting a file also reads `codebase/structure`. A reference to a skill that isn't installed doesn't apply to this project and is skipped.
2. A rule's text below its managed block is this project's own convention and wins over a managed block and a skill's default. Between two rules, the narrower glob wins. When they conflict, follow the winner and say so.
3. Name the skills and references you loaded in your final report.

### Keep the rules true

- You add a folder no rule's `paths` covers: add its glob to the closest rule, or create `.ai/rules/<area>.md`, then rebuild the index.
- You move or rename a folder: update every glob that pointed at it.
- The user states a lasting convention ("always…", "never…"): add it below the matching rule's managed block, in a few lines. If unsure it should last, propose it in your report instead.
- Never edit a managed block (between the `harrisonclewis/skills` start and end comments); `map` replaces it.
- The index is rebuilt from the `paths:` frontmatter of every `.ai/rules/*.md` and `.ai/rules/boost/*.md` file, sorted by file path, in exactly this format:

  ```markdown
  # Project Rules Index

  Before planning or editing, find the row whose globs match the file's path and read that rule file.

  | Applies to | Rule file |
  | --- | --- |
  | app/Http/**, routes/** | .ai/rules/http.md |
  ```

### Always

- SQL values are bound parameters; varying identifiers (sort columns) come from fixed maps. `backend/database`
- Never cast output to raw HTML (`v-html`, `dangerouslySetInnerHTML`, `{!! !!}`, `|safe`). `security/defaults`
- Never log request paths, query strings, headers, bodies, tokens or raw errors; a 500 says only "Something went wrong" plus the request ID. `production/observability`
- Tokens come from a CSPRNG (256 bits); bearer secrets are stored as SHA-256 digests, short codes as HMACs, and compared in constant time. `accounts/tokens`
- Every mutation route names a permission; the tenant and user come from the authenticated context, never the request. `security/authorisation`
- Missing, malformed, another tenant's and not-a-member all get the same 404; 403 is only for a member who lacks a permission. `backend/api`
- A signed-out flow answers identically whether or not the account exists. `accounts/enumeration`
- Reject unknown JSON fields and malformed input; coerce nothing. `backend/api`
- A change, its rechecks and its audit event commit in one transaction, with rules rechecked under the lock. `backend/database`, `backend/domain-events`
- Once data matters, migrations are append-only; never migrate on server start. `backend/database`
- Production refuses to start on insecure config. `production/config`
- Never silence the type checker or regenerate a lockfile to dodge a conflict. `security/defaults`
- Tests use the real database and never mock your own code; a test must be able to fail; never skip, loosen or retry a test to make it pass. `testing/strategy`
- Update the docs your change makes untrue in the same change, public docs included; when a doc and the code disagree, stop and ask. `codebase/docs`, `codebase/public-docs`
- UI: keyboard and screen-reader usable, role-named tokens instead of raw colours, and every visible word in sentence case. `design/accessibility`, `design/design-system`, `design/ux-copy`
- Never stop processes you didn't start, and never push, deploy, delete data or act outside the machine without the user's say-so. `codebase/agent-etiquette`
- Don't claim a security feature exists until it is built and tested. `security/defaults`
