# Convention checks

Read when adding or changing a check, a check fails, or you write declarations and comments.

Every naming and structure rule is enforced by an ordinary test (or lint rule/script) that fails `test` or `check` the moment a name is wrong. The rules themselves are `codebase/naming`'s and `codebase/structure`'s; this skill owns the machinery that keeps them true, and the style the checks enforce.

## When to use

- Adding or changing a convention check.
- A convention check fails, or a name isn't settled by the docs.
- Writing a list of declarations (limits, constants, routes, permissions).
- Writing or reviewing comments.

## References

| File | Read when |
| --- | --- |
| [convention-checks/writing-a-check.md](convention-checks/writing-a-check.md) | Adding or changing a check: the full shape, two-stack examples, failure-message format, exception lists, the docs link check, the catalogue of checks worth having |

## 1. Convention checks are tests

Each check has **five parts**:

1. **A pure function** taking names (or file facts) and returning violations, each message naming the rule, the doc section it comes from, and how to fix it.
2. **A table test** feeding it good names and names it must refuse — so a check that can never fail is caught.
3. **A run on the real tree** (reflection, source parsing, or importing the modules), which also fails if it finds **suspiciously few** names, so a moved folder can't make it pass by finding nothing.
4. **An exception list in the test**, each entry with its reason; where entries name real code, a failure for any entry nothing uses any more.
5. **A row in `docs/checks.md`** (check, rule, where it lives, its exception list) and a link from the rule's section in the naming doc.

- **A new check MUST be seen failing first.** Before fixing the tree, run it against the current code (or a deliberately bad case) and watch it fail with a useful message. A check you never saw fail proves nothing.
- Full shape and examples: [convention-checks/writing-a-check.md](convention-checks/writing-a-check.md).

## 2. Fix the name, not the check

When a check fails:

- **ALWAYS** rename your code to follow the naming doc. The failure message names the rule and section.
- **NEVER** loosen a regex, add an exception, edit a word list, skip (`t.Skip`, `it.skip`, `@skip`) or delete a test, or rename something to slip past the check while breaking the rule's intent — **unless the user has agreed**.
- If the naming doc doesn't settle the name (a new resource, a new domain verb, an action that isn't one of the five), **stop and ask**, giving your proposed name and why. Don't invent a convention or copy a nearby file that may itself be wrong.
- If a check seems wrong for the task, **say so** and explain why; don't silently work around it.
- With the user's agreement: add the exception to the check's list **with its reason**, in the same change as the code that needs it; if the rule itself changed, update the naming doc too; record the approval in `docs/checks.md` (which plan or decision approved it, and that no rule was otherwise loosened).
- Exceptions marked "existing; to fix" are pre-check violations; fix them when you next touch that code.

## 3. Grouped declaration lists

A run of declarations of the same kind (rate limits, a constant block, an enum, permissions, a route table, event names):

- **Group by purpose**, one blank line between groups, none inside a group.
- **Each declaration's comment starts with its name and what it is**, then any context on the following lines.
- A new declaration **joins its group**; a new kind of thing starts a new group after a blank line.
- A list that repeats the declarations elsewhere (a registry slice/array) follows the **same groups and order**, one line per group.

```
// AuthPerIP: everything that signs in or checks a password, per client IP.
AuthPerIP = Limit{…}
// AuthPerAccount: password guesses against one account, from any IP.
AuthPerAccount = Limit{…}

// RegisterPerEmail: sign-ups for one email, from any IP.
// Each one emails the address, so this also caps mail to a victim's inbox.
RegisterPerEmail = Limit{…}
// RegisterGlobal: accounts created by everyone.
// Caps sign-ups during a distributed flood.
RegisterGlobal = Limit{…}
```

## 4. Comment style

- **Line comments only** (`//`, `#`, `--`), never block comments (`/* */`) for prose. Doc-comment syntax required by a tool (JSDoc `/** */`, PHPDoc, docstrings) is the exception where the tool needs it.
- **Name first:** a declaration's comment starts with the name (`// AuthPerIP: everything that signs in or checks a password, per client IP.`).
- Comments say **what it is, why, and any non-obvious contract** (scoping, ordering, what errors mean, security reasons). **NEVER** restate the code (`// increment i`).
- Keep comments true: a change that makes a comment false updates it, like a doc.
- Mark deliberate oddities with the reason and a link (`// PATCH, not PUT: update is always PATCH — docs/naming.md#controllers`).

## 5. A fixed vocabulary

Keep a **Say / Not** table in the naming doc and use only the left column, in code, docs, UI copy where relevant, commit messages and conversation. The canonical list is owned by `codebase/naming`; the common ones:

| Say | Not | Where |
| --- | --- | --- |
| `index` | `list`, `all` | API, client and page action |
| `store` | `create`, `add` | API and client create action (the data layer's write is `Create…`) |
| `destroy` | `delete`, `remove` | API and client delete action (data layer: `Delete…` or a domain verb) |
| `update` (PATCH) | `edit`, `save`, PUT | API change action; `edit` is only the page action |
| `<resource>.<fact>` | `<resource>.<command>` | events are past-tense facts (`project.created`) |
| member | user | someone in a tenant is a member; the account is a user |

- When a new term enters the domain, add it to the table (with what it's not) **before** it spreads.
- Why: two words for one thing means two code paths, two searches, and a reader wondering whether they differ.

## Pre-merge checklist

- [ ] Convention checks pass **by renaming code**; any new exception was agreed by the user, has a reason, and is recorded.
- [ ] New check: five parts present, and it was seen failing first.
- [ ] Declaration lists grouped, name-first comments, line comments only.
- [ ] Only vocabulary from the Say column.
