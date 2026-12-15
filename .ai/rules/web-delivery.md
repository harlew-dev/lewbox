---
paths:
  - "web/vite.config.ts"
  - "web/index.html"
  - "web/public/**"
  - "web/embed.go"
  - "web/dist/**"
  - "internal/webui/**"
---

<!-- harrisonclewis/skills:start -->
# Frontend build and serving

Load `production/web-delivery`; also `security/csrf-and-headers` for CSP.

- Prerendered pages are built without a session and carry no user data.
- The app shell and API responses are `no-store`; hashed assets are immutable.
<!-- harrisonclewis/skills:end -->

## Lewbox conventions

- One web build serves both the customer dashboard and the admin dashboard (`/admin`); there is no separate admin bundle.
