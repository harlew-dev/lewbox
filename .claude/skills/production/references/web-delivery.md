# Web delivery

Read when changing the frontend build, bundler, container config or how pages and assets are served.

The shape this assumes: a client-rendered app whose public pages are prerendered at build time, served by the backend from the same origin as the API, so the UI and the API ship as one version.

Related skills: `security/csrf-and-headers` (the CSP policy), `codebase/structure` (where admin and build-time code lives), `frontend/ui-routing` (routing and `?next=`), `production/deployment` (the container build), `security/admin-console` (gating the admin build).

## When to use

- Changing **the frontend build, bundler or container config, page/asset serving, CSP hashing, the admin bundle or the dev proxy**.

## Reference files

| File | Read when |
| --- | --- |
| `references/web-delivery.md` | Changing the frontend build, the bundler or container config, how pages and assets are served, CSP hashing, the admin bundle or the dev proxy. |

## 1. Non-negotiables

- **Prerender only session-free public pages**; everything else is one SPA shell. **Embed the build in the server** (or serve it from the same origin) so UI and API ship as one version.
- **Cache per page type:** hashed assets `public, max-age=31536000, immutable`; prerendered HTML `no-cache`; the SPA shell and the API `no-store`; unknown pages get the shell with 404.
- **CSP hashes come from the built HTML, per file, once**, and a file that can't be parsed **fails the build or startup**.
- **The admin UI is a separate bundle**, and the app build fails on a leak through three guards: lint, a bundler plugin, and a grep of the output.
- Build-time-only modules carry a marker that keeps them out of browser bundles. The dev proxy keeps `Origin` unchanged, and dev servers bind to 127.0.0.1.

## Pre-merge checklist

- [ ] The web build is embedded (or same-origin). Cache headers follow the page type. CSP hashes fail closed. The app build's admin-leak guards pass, in the container build too.
