---
name: rename
description: Run when the user asks to rename a symbol, route or the product. Covers its own commit, tooling, grepping old names and the strings that must keep the old name.
argument-hint: "<old> <new>"
disable-model-invocation: true
---

# Rename

A rename looks mechanical and is not. Done in the middle of a feature it drowns the diff; done with find-and-replace it misses doc comments and tests; on a product it can re-derive keys, drop every session and orphan a database. **Every step here is required**, and the strings that must keep the old name are listed before anything is rewritten.

`$ARGUMENTS` gives `<old>` and `<new>`. If either is missing, ask for it.

First decide which job this is:

- **A symbol, route, file or package rename:** sections 1 to 6 below.
- **The product or brand name** (module, cookies, databases, docs): sections 1 to 6 still apply, then [references/renaming-the-product.md](references/renaming-the-product.md), which classifies what must never be renamed.

## 1. A pure rename is its own commit

- **A pure rename is its own commit**: no behaviour, response, SQL or URL changes mixed in. State "rename only" in the message. Reviewers can then skim it, and `git blame`/bisect stay useful.

## 2. Rename with tooling

- **Rename with tooling**, not find-and-replace: the language server's rename (`gopls rename`, the IDE's Rename Symbol, `ts-morph`, Rector, `rope`) so tests and doc comments follow; `git mv` for files so history follows.

## 3. Grep the old name out

- Then `grep -rn` every old name across code, docs and open plans; let the type checker find the rest.

## 4. Do renames before feature work

- Do renames **before** other feature work on the same code, so feature diffs aren't drowned in renames.

## 5. Recheck the tree

- Before starting a planned rename, recheck the tree for code added since the plan was written and rename it the same way.

## 6. Keep what the old name stated

- When a rename hides a property the old name stated, keep it in the doc comment: `FindWorkspace` must still say "scoped by the user's membership; missing and non-member both return not-found".

## The product name

Renaming the **product** (brand, module, cookies, databases): read [references/renaming-the-product.md](references/renaming-the-product.md) first. Key-derivation labels and lock names must keep the old name.

## Pre-merge checklist

- [ ] Renames: own commit, done with tooling/`git mv`, old names grepped out of code, docs and open plans.
- [ ] Product rename: `git grep` output holds only the classified keep-list and history; checks, the build and e2e run; no test was added just to assert the new name.
