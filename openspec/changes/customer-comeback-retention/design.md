# Design

## Context

See proposal.md for motivation. On `dev`, wallet stamp loyalty already provides `stamp_program`, `stamp_holder` (nullable `user_id`), `stamp_card`, and `stamp_event`. Find users live in `users` (no birthday today). Profile is read-mostly via `GET /api/v2/profile`; registration is `POST /api/v2/auth/register`. Owner “notifications” on the dashboard are computed aggregates, not a persisted inbox. Mobile has no FCM/APNs stack. Dashboard analytics already exists and is gated by the `analytics` entitlement; stamp activity is the natural input for quiet-period slots.

## Goals / Non-Goals

**Goals:**
- Persist birthday on `users` with once-per-year change control after first set.
- Introduce a shared notification record + inbox API for web and mobile, with mobile device tokens and OS push fan-out.
- Model birthday and campaign offers redeemable at the counter; notify via notification-center only.
- Extend analytics JSON with quiet weekday/daypart stats from `stamp_event`.
- Gate owner campaign send with `stamp_loyalty` (same owners who run stamp programs); quiet-period fields ride the existing `analytics` gate.

**Non-Goals:**
- SMS, email, or web push.
- Replacing owner dashboard aggregate notifications.
- Geofence / Apple Wallet relevance.
- Requiring Find login to enroll in stamp cards.
- Changing stamp stamp/redeem ledger semantics beyond reading `stamp_event` and linked holders.

## Decisions

### 1. Birthday lives on Find `users`, not `stamp_holder`
- **Choice:** Columns `birthday_month`, `birthday_day` (required pair when set), optional `birthday_year`, and `birthday_changed_at` on `users`.
- **Why:** Matches product decision (set at account create / profile). Birthday offers only apply to Find users; wallet-only holders never had a Find birthday anyway.
- **Alternatives:** Birthday on stamp_holder (broader counter-only audience, weaker identity, easier multi-shop inconsistency) — rejected.

### 2. Once-per-year = 365-day rolling cooldown after any successful set/change
- **Choice:** First set (null → value) always allowed. Any later change (including clear) requires `now >= birthday_changed_at + 365 days`. Profile returns `birthdayEditable` boolean.
- **Why:** Simple abuse control; calendar-year resets are easier to game near year boundaries.
- **Alternatives:** One change per calendar year — rejected as weaker near Dec/Jan.

### 3. Notification center is a new domain, not dashboard aggregates
- **Choice:** Tables `user_notification` and `user_push_device`. APIs under `/api/v2/notifications` and `/api/v2/notifications/devices`. Clients show a bell/inbox on mobile and web.
- **Why:** Instagram-style history needs persistence, unread, and deep links; dashboard notifications are live counts for owners.
- **Alternatives:** Overload dashboard activity feed — rejected (wrong audience and shape).

### 4. Push via FCM (Firebase Cloud Messaging) for iOS and Android
- **Choice:** Flutter registers FCM tokens; API stores them; Go sender uses FCM HTTP v1. Missing credentials → log and skip push, inbox still written.
- **Why:** Single provider for both mobile platforms; no SMS/email stack.
- **Alternatives:** APNs+FCM dual raw — more ops; OneSignal — extra vendor for v1.

### 5. Retention offers separate from stamp ledger
- **Choice:** `retention_offer` rows (`BIRTHDAY` | `CAMPAIGN`, shop_id, user_id, status OPEN/REDEEMED/EXPIRED, optional `campaign_id`, expires_at). Redeem is staff-authenticated, shop-scoped — parallel to stamp redeem, not a stamp_event type.
- **Why:** Keeps stamp card math clean; birthday/campaign perks are not “one more stamp.”
- **Alternatives:** Encode offers as stamp_event subtypes — rejected (confuses free-drink progress).

### 6. Audience = stamp holders with `user_id` set
- **Choice:** Birthday job and campaigns select `stamp_holder.user_id IS NOT NULL` for the shop. Unlinked holders are skipped for offers/notifications.
- **Why:** Optional linking decision; no SMS/email to reach wallet-only guests.
- **Trade-off:** Smaller reachable audience until customers link Find accounts.

### 7. Birthday job timezone
- **Choice:** Evaluate “today” in `Europe/Belgrade` for v1 (product locale), documented in API/ops notes. Per-shop timezone deferred.
- **Why:** Shops today have no timezone field; one default unblocks v1.
- **Alternatives:** Per-shop TZ column now — defer to avoid schema sprawl in this change.

### 8. Quiet periods from `stamp_event` hour buckets
- **Choice:** Over a rolling 28-day window, bucket STAMP+REDEEM by weekday × daypart (morning 06–11, midday 11–14, afternoon 14–17, evening 17–22). Return counts plus `quietest` slots (lowest non-zero or absolute lowest with `insufficientData` flag when total events &lt; threshold, e.g. 20).
- **Why:** Matches “slow Tuesday” pitch using existing visit proxy; extends `/dashboard/analytics` rather than a new product surface.
- **Alternatives:** Reservations-only quietness — weaker for cafe counter traffic.

### 9. Entitlements
- **Choice:** Campaign create/send requires `stamp_loyalty`. Quiet-period fields require existing `analytics` (same as GetAnalytics). Customer inbox/list/mark-read require only authentication. Birthday on profile has no entitlement gate.
- **Why:** Reuses gates owners already need for stamp + analytics; avoids a third entitlement for v1.
- **Alternatives:** New `retention_campaigns` feature key — possible later if pricing splits.

### 10. Clients
- **Choice:** Parity for inbox + profile birthday on web and mobile. Push registration mobile-only. Owner campaign compose + quiet-period widgets on both owner clients. Staff redeem on both (alongside stamp counter). Link-card UX on mobile and web for authenticated customers.
- **Why:** Spec requires mobile+web inbox; staff loops already prefer parity (stamp change precedent).

### 11. Stamp holder ↔ Find user linking (in v1)
- **Choice:** (a) Authenticated `POST .../stamp/link` (or equivalent) lets a Find user attach an existing holder via enroll `authenticationToken` + serial/holder id when `user_id` is null. (b) Public enroll accepts an optional Bearer token; when present and valid, new holders are created with `user_id` set. Re-link of a holder already owned by another user is rejected. A user may link multiple shop holders.
- **Why:** Without this, birthday/campaign audiences stay empty for real wallet enrollments. Optional linking remains: guests can still enroll without logging in.
- **Alternatives:** Defer linking — rejected; admin-only SQL link — rejected.

## Risks / Trade-offs

- [Wallet-only regulars never get pings] → Mitigation: optional link UX from enroll/profile later; offers simply do not target them in v1.
- [FCM credentials missing in some envs] → Mitigation: inbox remains source of truth; push best-effort; tests use a fake sender.
- [Birthday job duplicates under multi-instance] → Mitigation: unique constraint on (user_id, shop_id, offer_type, year) or transactional claim row.
- [Quiet-period noise with sparse stamps] → Mitigation: `insufficientData` threshold; UI copy when empty.
- [Notification volume from large campaigns] → Mitigation: synchronous create in request with bounded shop audiences for v1; document async follow-up if shops grow huge.
- [PII birthday] → Mitigation: only on authenticated profile; not exposed on public stamp enroll; privacy policy already present — call out birthday in policy update task if required.

## Migration Plan

1. Add SQL migration: user birthday columns; notification, device, campaign, offer tables; indexes/uniques for idempotent birthday offers.
2. Deploy API with push sender no-op unless FCM env configured.
3. Ship mobile with FCM + inbox; ship web inbox + owner UIs.
4. Enable birthday cron/worker (in-process ticker or external cron hitting an admin-protected run endpoint — prefer in-process with leader-safe unique constraints).
5. Rollback: disable job + feature flags not required if migration is additive; stop sending campaigns; clients hide bell if API 404 (prefer keeping API).

## Open Questions

- None. Birthday perk copy for v1 is the fixed string “Happy birthday — first drink on us” (shops do not configure birthday reward text in v1). Stamp-holder linking is in scope (see Decisions §11).
