# AGENTS.md

Context for coding agents working on the `runtime` branch. Read it before changing anything.

## What this branch is

A fresh start, with no history shared with `main`, for Lewbox's own sandbox runtime: the plan that replaces AerolVM. **The spec is [`.agents/plans/runtime/README.md`](.agents/plans/runtime/README.md)**: the end goal, the rules every phase keeps, and the phased plans in `.agents/plans/runtime/phases/`, each ending with Goals to test against. Still a draft with decisions to confirm. Write no code before they are confirmed (the `delivery` skill). Unlike on `main`, `.agents/plans/` is tracked here.

The current product (the orchestrator, which this branch calls the dashboard, with its portal, console, CLI and AerolVM integration) lives on `main`, along with its full `AGENTS.md`, `RELEASING.md`, docs and recorded decisions (`.agents/plans/DECISIONS.md`, kept locally). The plan links to some of those local files, and those links only work in a checkout that has them.

## Skills

Generic "how I build apps" skills live in `.agents/skills/` (committed, unlike the plans). Load the matching one before working in its area:

| Skill | Load it when |
|---|---|
| `api` | Adding or changing an endpoint, list, table, migration, seeder or event; reviewing API or data-layer code |
| `auth` | Any sign-up, sign-in, password, session, invitation, deletion or credential flow; any endpoint taking an unproven email, ID, token or key |
| `conventions` | Before starting any change (find and read the docs); adding a check, doc or plan; renaming; before saying "done" |
| `delivery` | The user hands over notes or an idea, asks for a plan or "build this"; orchestrating agents; closing a plan, committing, PR |
| `frontend` | Adding or changing a page, route, list, form, dialog, component, chart or UI text; reviewing frontend code |
| `naming` | Before adding or renaming a route, handler, page, client method, permission, event or rate limit |
| `ops` | An endpoint that creates rows or checks a secret; logging, metrics, alerts, admin features, config and secrets, a release or first deploy, an incident |
| `release` | Cutting, tagging or publishing a Lewbox release, with the facts in `RELEASING.md` on `main`. Every release follows it; never publish by hand |
| `security` | Before adding or changing an endpoint, an auth flow, a permission, a token or secret, a cookie, a redirect, a log line, a template or a config variable |
| `structure` | Creating a file, package, module, component, page or endpoint; adding a dependency; deciding where code goes |
| `testing` | Writing or reviewing tests; adding an endpoint, page, table, permission, event or rate limit; before saying "done" |
| `tooling` | The Makefile, env files, compose, the dev server, running tests or e2e locally, CI |

The skills are copied from [harrisonclewis/skills](https://github.com/harrisonclewis/skills); update them by copying its `skills/` folder over `.agents/skills/`, not by editing them here. **Releases** follow the `release` skill (`/release` in Claude Code, via the `.claude/skills/release` symlink), with Lewbox's checks, assets, version rules and upgrade notes in `RELEASING.md` on `main`. Never publish by hand.

**Where Lewbox deviates (recorded; these win over the skills):**

- The error body stays `{"error":{"code","message","details"}}` — the CLI's `--json` must be byte-identical to the API body. Status codes follow the api-design table; a field-level error names the field in `details`.
- `DELETE` answers 200 with the deleted record, not 204, for the same parity reason (D42).
- The workspace is chosen by the `Lewbox-Organization` header (CLI-first), not the URL path.
- One process, one SQLite file (D2): migrations run on start, after the deploy's backup. IDs are app-generated UUIDv7, and names/slugs are looked up like IDs, so no prefixed public IDs.
- No email (D4): email verification, account lock and unlock links, invitations (D18), email blocks, the mail outbox and CAPTCHA don't apply. Sign-up approval and rate limits are the abuse defence.
- One web build with `/admin` (D13): no hidden admin door, no separate admin bundle; instance admin is an account role.
- Passwords use PBKDF2-SHA256 (stdlib), not Argon2id.
- Plans live in `.agents/plans/` as phase briefs plus `DECISIONS.md`/`STATUS.md`; new plans follow the delivery skill's plan template.

