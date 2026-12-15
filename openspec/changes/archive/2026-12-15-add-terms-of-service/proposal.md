# Proposal

## Why

Users and store listings need a reachable terms of service. Privacy policy already exists as a public page with web and mobile entry points, but terms were explicitly left out of that change. Without a public ToS URL, clients cannot link to service rules for accounts, reservations, billing, or loyalty features.

## What Changes

- Add a public web route at `/terms-of-service` with draft English terms copy covering accounts, acceptable use, reservations, billing/subscriptions, and loyalty stamps/offers. The page is reachable without signing in.
- Link to that page from the web login and register screens and from the signed-in web profile screen (alongside Privacy Policy).
- On mobile, add a Profile action that opens the same public URL in the system browser (single source of truth; no duplicated in-app terms screen).
- Document the canonical URL: `https://app.kafenerija.online/terms-of-service`.

Out of scope for this change: register consent checkbox, cookie banner, in-app WebView, Serbian localization, CMS-backed content, and final attorney-reviewed legal copy.

## Capabilities

### New Capabilities

- `terms-of-service`: Public terms of service page on web, in-app entry points on web and mobile, and the canonical public URL used by both clients.

### Modified Capabilities

- (none)

## Impact

- Frontend: new public route in `coffeeshop-frontend/src/app/app.routes.ts`, new terms-of-service feature component (same pattern as privacy-policy), links on login/register/profile.
- Mobile: Profile link in `coffeeshop-mobile/lib/features/profile/profile_screen.dart`; new `AppConfig.termsOfServiceUrl` constant (reuse existing `url_launcher`).
- No backend API, auth, or Keycloak changes.
- Draft terms text is product-accurate but not final legal counsel; refine later without changing the route or integration points.
