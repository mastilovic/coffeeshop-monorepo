# Design

## Context

See proposal.md. Privacy policy already established the public-content pattern: top-level Angular route with no `authGuard`/`guestGuard`, not under `LayoutComponent`; web links on login/register/profile; mobile Profile opens the hosted URL via `url_launcher` and `AppConfig`. Terms of service should reuse that pattern rather than invent a second legal-content architecture. Staging SPA remains `https://app.kafenerija.online` with nginx `try_files`, so a new path resolves once routed.

## Goals / Non-Goals

**Goals:**

- One public Angular page as the source of truth for terms copy.
- Same URL usable by store listings and by both clients.
- Minimal new mobile surface: open URL from Profile next to Privacy Policy.

**Non-Goals:**

- Native/WebView terms UI, register consent checkbox, cookie banner, i18n, CMS, or attorney-final legal review.
- Backend endpoints for terms content.
- Changing auth guards for existing app routes.

## Decisions

### Public top-level Angular route (mirror privacy)

Add `path: 'terms-of-service'` as a sibling of `privacy-policy` / `login` / `register` with `loadComponent`, **no** `authGuard` and **no** `guestGuard`. Do not nest under the authenticated `LayoutComponent`.

Place the component at `coffeeshop-frontend/src/app/features/terms-of-service/` as a standalone component with inline template (same pattern as privacy-policy). Style as a readable document page (title, last-updated line, section headings) without inventing a new design system.

Alternative considered: static HTML under `public/`. Rejected for the same reasons as privacy — SPA styling and RouterLink consistency.

### Draft copy owned by the web page

Embed English draft sections covering: what Find is; accounts and acceptable use; reservations; billing/subscriptions; loyalty stamps/offers; contact; that the draft may be updated. Keep the text honest and high-level; mark as draft if useful. Do not invent obligations the product does not have.

### Web links without a site-wide footer

Add a Terms of Service `routerLink` on login and register footers and on the profile view near the Privacy Policy link. Do not add a global footer in this change.

### Mobile: reuse `url_launcher` + new AppConfig URL

`url_launcher` is already present from privacy. Add `AppConfig.termsOfServiceUrl` defaulting to `https://app.kafenerija.online/terms-of-service`. On Profile, add an OutlinedButton “Terms of Service” that launches that absolute URL. Path is always `/terms-of-service`.

Alternative considered: duplicate Flutter screen with the same body. Rejected to avoid two copies drifting.

Alternative considered: in-app WebView. Rejected — little benefit over the system browser for a hosted document.

### Testing

- Frontend: component/route tests that `/terms-of-service` renders required topic markers without auth; login/register/profile expose a link to that path (follow existing privacy `*.spec.ts` patterns).
- Mobile: config unit test for the new URL; Profile widget test that the terms action invokes the launcher with the expected URL (mock the launcher). Prefer behavior over implementation details.

## Risks / Trade-offs

- [Draft copy is not legal counsel] → Label as draft/updateable; refine later without changing route or links.
- [Mobile users offline cannot read terms] → Accept for v1; same tradeoff as privacy.
- [Canonical host changes for true production] → Isolate host in AppConfig; path stays `/terms-of-service`.
- [Profile gains a second legal button] → Place Terms next to Privacy; keep labels distinct.

## Migration Plan

Deploy frontend so `/terms-of-service` is live, then ship the mobile build that links to it. Rollback: remove route/links and the Profile action.

## Open Questions

None blocking. Contact email can mirror privacy’s placeholder product contact until a permanent channel is published.
