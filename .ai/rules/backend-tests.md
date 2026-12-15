---
paths:
  - "**/*_test.go"
  - "internal/*/*test/**"
  - "internal/aerolvm/testdata/**"
---

<!-- harrisonclewis/skills:start -->
# Backend tests

Load `testing/strategy` and `testing/api-tests`; also `testing/security-tests` for locks, quotas, secrets or limits, `testing/test-databases` for test database setup.

- Integration tests hit the real database; never mock your own code.
- Every endpoint gets the standard cases, including the role matrix.
- A test must be able to fail; never skip, loosen or retry one to make it pass.
<!-- harrisonclewis/skills:end -->
