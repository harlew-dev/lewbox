# Links, redirects and notices

Read this when building an absolute link for an email or redirect, an OAuth callback, a `?next=` return path, or any page that shows text from the URL. The token that travels in such a link is covered in `tokens-and-codes.md`; token storage is in `security/defaults`.

## Building absolute links

```
# build links from config, never the request
resetUrl = config.appOrigin + "/auth/forgot-password/" + token     # RIGHT
resetUrl = "https://" + req.host + "/auth/forgot-password/" + token # WRONG: Host header is attacker-controlled
```

- Build every absolute link (emails, redirects, OAuth callbacks) from the **configured app origin**, never the request's `Host`/`X-Forwarded-Host`. A poisoned Host header otherwise mails your users a reset link to the attacker's domain.

## `?next=` allowlist

```
func returnPath(next):
  if !next or !next.startsWith("/") or next.startsWith("//") or next.startsWith("/\\"): return DEFAULT
  url = parseUrl(next, base = config.appOrigin)
  if url.origin != config.appOrigin: return DEFAULT
  if !returnRoutes.any(pattern -> pattern.matches(url.pathname)): return DEFAULT  # well-formed IDs only
  return url.pathname + url.search
```

- **`?next=` is an allowlist**, not a blocklist: accept only a path that starts with a single `/` (reject `//host`, `/\host`, anything with a scheme), stays on our origin after URL parsing, and matches a known signed-in route pattern with well-formed IDs. Everything else falls back to the default page. Use it only for navigation, never to submit anything.
- `returnRoutes` lists signed-in page patterns (with ID shapes like `tnt_[0-9A-Za-z]{14}`), plus explicitly named exceptions (an invitation page with the exact token shape). It excludes `/auth/*`, `/api/*`, onboarding and anything else that could loop or act.
- **Add a pattern for each new signed-in page**, or users lose their place after sign-in.
- `next` is used only for client-side navigation; it never selects an action or submits a form.
- Login's "Sign up" link and the sign-up page's "Sign in" link carry the same validated `next`.

## Displaying URL content

- **Nothing from the URL is ever displayed.** Map `?notice=<key>` to fixed strings in code. Unknown keys render nothing.
- Never render query text as a message, a heading, a name or a prefilled sensitive field.
- Pass state between auth pages (a typed email) in navigation state or the body, not the query string.
- Signed-out requests to signed-in pages redirect to login **before any HTML is sent**.
