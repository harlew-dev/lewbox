---
name: testing
description: "Use when writing or reviewing tests, fixing a flaky one, deciding what to cover or setting up test databases. Covers strategy, API, security and UI tests and test databases."
---

# Testing

What is worth testing at each tier, and how each kind of test is built. Each reference below is one job: read every one the task touches, in full, before the first edit. `.ai/rules/` names them as `testing/<reference>`.

## References

| Reference | Read when |
| --- | --- |
| [strategy](references/strategy.md) | Writing or reviewing tests, fixing a flaky test or deciding what to cover |
| [api-tests](references/api-tests.md) | Adding an endpoint, table, permission or event, or writing backend tests |
| [security-tests](references/security-tests.md) | A change adds a lock, quota, secret-bearing field or limit |
| [ui-tests](references/ui-tests.md) | Testing a component, page, hook or the API client, or setting up the frontend or e2e harness |
| [test-databases](references/test-databases.md) | Setting up test databases or debugging a port clash |

## Always

- Integration tests hit the real database; never mock your own code.
- A test must be able to fail: make the bug happen and watch it go red.
- Never skip, loosen, retry or `.only` a test to make it pass; report failures honestly.
- Bug fixes start with a regression test.
