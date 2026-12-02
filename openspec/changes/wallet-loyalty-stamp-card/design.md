# Design

## Context

See proposal.md for motivation. Current stack: Go `/api/v2` + Keycloak JWT, Angular web, Flutter mobile. Existing `loyalty-plan` is tier metadata only and stays untouched. No PassKit / Google Wallet, stamp balances, or counter scan exist today. Owner/employee shop access already flows through `user_shop` (`OWNER` / `EMPLOYEE`).

## Goals / Non-Goals

**Goals:**

- Domain model and `/api/v2` APIs for stamp programs, pass-bound cards, stamp/redeem ledger.
- Public enroll + wallet pass issue/update path that does not require Keycloak customer login.
- Staff stamp/redeem UX with feature parity on web and mobile in v1.
- Owner program config + activity on both clients.

**Non-Goals:**

- Geofence / lock-screen relevance, campaigns, quiet-hour analytics (proposal out of scope).
- Replacing or migrating `loyalty-plan` tiers.
- Building a full customer Find-app stamp UI (wallet is the customer surface).
- Choosing a production Apple/Google certificate procurement process beyond "secrets live outside the repo."

## Decisions

### 1. Separate stamp domain from loyalty-plan tiers

Keep `loyalty_plan` as marketing tiers. Add new tables (names illustrative): `stamp_program` (one active config per shop), `stamp_card` (open card per pass identity + shop), `stamp_event` (stamp | redeem ledger). Do not overload `loyalty_plan_id` on shop.

Alternative: extend `loyalty_plan` with stamp fields. Rejected — different product concept and would confuse existing BASIC/PREMIUM/VIP UI and entitlements.

### 2. Pass-bound identity, optional Find user link

Enroll creates a `stamp_holder` (opaque id + secrets for wallet auth) without Keycloak. `stamp_card` hangs off `stamp_holder` + `shop_id`. Nullable `user_id` allows later account linking; v1 never requires it.

Alternative: force Find signup before first stamp. Rejected — contradicts "no app" in the brief and kills conversion.

### 3. Public enroll + authenticated staff APIs

- Public (no JWT): enroll landing, pass download / Google save link, Apple Wallet web-service callbacks needed for updates.
- Authenticated shop staff (`OWNER`/`EMPLOYEE` + shop scope): configure program, resolve card by scan payload, stamp, redeem, list activity.
- Authenticated owner/employee: same config/activity on both clients.

Card scan payload is a signed or high-entropy card serial (not raw DB id alone) embedded in pass barcode/QR.

### 4. Dual-client staff surface shares one API contract

Web and mobile both call the same stamp/redeem/resolve endpoints. UX: scan camera where available, always allow manual code entry as fallback. Owner config screens mirror fields (stamps required, active flag) on both clients.

Alternative: mobile-only staff in v1. Rejected — confirmed both clients for v1.

### 5. Wallet update path

After stamp/redeem, persist new balance then push pass update (Apple Wallet web service + Google Wallet object patch). Staff API response returns the new balance immediately; wallet sync is best-effort async with retry. Spec still requires the pass to reflect the new count; design accepts short propagation delay.

Alternative: re-issue a new pass file on every stamp. Rejected — poor UX; customers would re-add the pass.

### 6. Entitlement gate

Gate stamp-program enablement with a new owner subscription entitlement (e.g. `stamp_loyalty`) rather than reusing `loyalty_basic` / `loyalty_premium`. Exact plan mapping can default to Growth+ or be admin-configurable; do not silently grant on Starter unless product decides later.

Alternative: free for all shops in v1. Possible for a pilot flag, but design assumes entitlement so billing stays coherent with existing gates.

### 7. Customer enroll is a thin public web page

Host a minimal enroll page (can live behind the existing frontend nginx or a dedicated public route) that detects platform and offers Apple / Google add buttons. Not part of the authenticated Angular app shell. Find mobile app is not the enroll vehicle in v1.

## Risks / Trade-offs

- [Apple/Google wallet ops complexity] → Treat certs, Pass Type IDs, and Google issuer setup as deploy prerequisites; feature flags hide enroll until configured per environment.
- [Pass update lag or failure] → Ledger is source of truth; staff UI shows API balance; background retry + staff "refresh pass" is acceptable; do not roll back a successful stamp because wallet push failed.
- [Anonymous holders / abuse] → Rate-limit public enroll per shop/IP; staff-only stamp prevents self-stamping without counter scan.
- [Barcode spoofing] → Use unguessable card serials; optional HMAC in payload; never accept raw incremental ids alone.
- [Dual-client parity drift] → Shared API contract + parallel acceptance scenarios for web and mobile stamp/redeem in specs/tests.
- [Naming collision with "loyalty"] → UI copy says "stamp card" / "stamp program"; keep API paths under `/api/v2/stamp-*` not `/loyalty-plan`.

## Migration Plan

1. Add schema migrations for stamp tables; deploy API with entitlement check and feature flag off.
2. Configure wallet credentials in staging; enable enroll for pilot shops.
3. Ship web + mobile owner/staff UI behind the same flag/entitlement.
4. Rollback: disable entitlement/flag; leave tables in place; stops new stamps/enrolls without data loss.

## Open Questions

- Exact owner-plan tier that includes `stamp_loyalty` (Growth vs Pro vs add-on) — does not change API shape.
- Whether redeem auto-opens the next card immediately (proposed default) vs requiring a separate "start new card" step — specs assume auto-open; revisit only if cafe ops prefer otherwise.
