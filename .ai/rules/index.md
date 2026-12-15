# Project Rules Index

Before planning or editing, find the row whose globs match the file's path and read that rule file.

| Applies to | Rule file |
| --- | --- |
| web/src/pages/admin/**, internal/service/admin_ip.go, internal/service/admin_keys.go, internal/httpapi/admin_keys.go | .ai/rules/admin.md |
| cmd/lewbox/parity_test.go, internal/backend/backend_test.go, web/api_contract_test.go, web/links_test.go, internal/docs/*_test.go | .ai/rules/architecture-checks.md |
| internal/service/auth*.go, internal/service/password*.go, internal/service/signup*.go, internal/service/users*.go, internal/service/setup_links*.go, internal/service/session*.go, internal/service/fresh_proof*.go, internal/httpapi/sessions.go, internal/httpapi/signups.go, internal/httpapi/users.go, internal/httpapi/setup_links.go, internal/httpapi/profile.go, cmd/lewbox/authcmds.go, cmd/lewbox/setupcmds*.go, web/src/lib/auth.tsx, web/src/pages/login*, web/src/pages/signup*, web/src/pages/setup*, web/src/pages/account* | .ai/rules/auth.md |
| **/*_test.go, internal/*/*test/**, internal/aerolvm/testdata/** | .ai/rules/backend-tests.md |
| .github/workflows/** | .ai/rules/ci.md |
| cmd/lewbox/serve.go, internal/cliconfig/**, internal/service/settings.go, internal/service/*_settings*.go, internal/machine/settings.go | .ai/rules/config.md |
| cmd/**, internal/service/**, internal/backend/**, internal/client/**, internal/cliconfig/**, internal/aerolvm/**, internal/machine/**, internal/dns/**, internal/objstore/**, internal/secrets/**, internal/docs/**, web/src/lib/**, web/src/types/**, go.mod | .ai/rules/core.md |
| internal/db/**, internal/service/** | .ai/rules/data-layer.md |
| Dockerfile, .dockerignore, compose.yaml, deploy/**, install.sh, RELEASING.md | .ai/rules/deployment.md |
| Makefile, compose.yaml, scripts/**, deploy/dev-cluster/**, web/scripts/**, web/package.json, web/package-lock.json, web/tsconfig.json, web/eslint.config.js, web/.nvmrc | .ai/rules/dev-tooling.md |
| docs/design/**, docs/README.md, README.md, CONTRIBUTING.md, RELEASING.md, web/README.md, internal/aerolvm/testdata/README.md | .ai/rules/docs.md |
| internal/service/events*.go, internal/service/sync*.go, internal/httpapi/events.go, cmd/lewbox/events.go, internal/db/queries/events.sql | .ai/rules/events.md |
| internal/httpapi/** | .ai/rules/http.md |
| internal/httpapi/middleware.go, internal/httpapi/cookies.go, internal/service/csrf.go, internal/service/ratelimit*.go, internal/webui/** | .ai/rules/middleware.md |
| internal/db/migrations/** | .ai/rules/migrations.md |
| internal/logsafe/**, internal/service/monitoring*.go, internal/httpapi/health.go, internal/httpapi/logging_test.go | .ai/rules/observability.md |
| web/src/pages/**, web/src/app.tsx, web/src/main.tsx, web/src/lib/** | .ai/rules/pages.md |
| internal/service/auth.go, internal/service/organizations*.go, internal/httpapi/members.go | .ai/rules/permissions.md |
| docs/consumer/**, docs/platform/**, docs/embed.go, examples/** | .ai/rules/public-docs.md |
| web/src/styles/** | .ai/rules/styles.md |
| internal/service/access_tokens*.go, internal/service/sandbox_keys*.go, internal/service/admin_keys.go, internal/service/cluster_admin_token*.go, internal/httpapi/access_tokens.go, internal/httpapi/sandbox_keys.go, internal/httpapi/admin_keys.go, internal/httpapi/join_tokens.go, cmd/lewbox/tokencmds.go, internal/secrets/**, web/src/lib/next.ts, web/src/pages/access-tokens.tsx | .ai/rules/tokens.md |
| web/src/components/**, web/vendor/** | .ai/rules/ui-components.md |
| web/**/*.test.ts, web/**/*.test.tsx, web/e2e/**, web/src/test/** | .ai/rules/ui-tests.md |
| web/vite.config.ts, web/index.html, web/public/**, web/embed.go, web/dist/**, internal/webui/** | .ai/rules/web-delivery.md |
