# Proposal

## Why

Cafe owners lose regulars because paper stamp cards get lost and app installs drop people before the first stamp. A wallet-native stamp card — add at the counter with one scan, no customer app required — turns every coffee into a visible progress loop and gives the shop a durable reason for the next visit.

## What Changes

- Introduce a per-shop **stamp program** (stamps required for a free drink, active/inactive) that is separate from today's loyalty plan tiers (`BASIC` / `PREMIUM` / `VIP`).
- Let a customer enroll by scanning a shop QR (or equivalent deep link) and adding a **digital stamp card** to Apple Wallet or Google Wallet — no Find app install required for the customer loop.
- Let shop staff (owner/employee) **scan a customer's card** at the counter to add one stamp, and **redeem** a completed card for the free drink, resetting or rotating the card per program rules.
- Keep stamp balances and pass visuals in sync when stamps or redemptions happen (wallet pass updates).
- Expose owner-facing views to configure the program and see enrolled cards / stamp activity for a shop.
- **Out of scope for this change** (captured for follow-ups, not delivered here):
  - Lock-screen / geofence "relevance" nudges when a regular walks past
  - Quiet-hour analytics ("Tuesday mornings are dead")
  - Campaign blasts ("tomorrow before ten, double stamps")
  - Birthday or other automated outreach (see also `comeback-feature.txt`)

## Capabilities

### New Capabilities

- `stamp-program`: Per-shop stamp rules, customer stamp balances, counter stamp and redeem operations, and owner configuration/activity for stamp loyalty.
- `wallet-pass-issuance`: Issuing and updating Apple Wallet / Google Wallet passes that represent a customer's stamp card for a shop, including enroll-via-QR without requiring the Find customer app.

### Modified Capabilities

- None. Existing `app-brand` and `mobile-ci` specs are unrelated. Today's `loyalty-plan` tiers remain as-is; stamp programs are a new domain, not a rename of plan tiers.

## Impact

- **API (`coffeeshop-go`)**: New `/api/v2` routes and models for stamp programs, stamp accounts, stamp/redeem events, and wallet enroll/update. Reuse shop auth (`OWNER` / `EMPLOYEE` via `user_shop`) and subscription entitlement gates where appropriate (likely extend owner plans rather than overload `loyalty_basic` / `loyalty_premium`).
- **Web (`coffeeshop-frontend`) and mobile (`coffeeshop-mobile`)**: Both clients ship v1 owner stamp-program configuration, activity views, and **staff counter stamp/redeem** (scan or enter card code). Parity on the staff loop is required; neither client is deferred.
- **Customer enroll**: Thin public web/landing path to add the pass to Apple Wallet / Google Wallet — not a Find customer-app feature.
- **Infra / secrets**: Pass signing credentials (Apple Pass Type ID / certs, Google Wallet issuer) and secure storage for them — new operational dependency.
- **Identity**: Wallet holders may exist without a Keycloak customer login; enroll must support a pass-bound identity that can later link to a Find user if desired.
- **Non-goals this change**: Push/SMS marketing, geofencing, campaign scheduler, changing existing loyalty-plan CRUD behavior.
