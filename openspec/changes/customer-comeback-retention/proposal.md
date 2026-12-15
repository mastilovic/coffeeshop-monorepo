# Proposal

## Why

Stamp cards bring people into a progress loop, but shops still lose them after a great visit: there is no birthday reason to return, no way to fill a quiet Tuesday, and no durable place in Find to see offers. With wallet stamp loyalty already on `dev`, the missing layer is retention — lifecycle offers, owner campaigns, quiet-period insight, and an Instagram-style notification center delivered by the Find app (no SMS or email).

## What Changes

- Add an optional **birthday** on the Find user account at registration and on profile edit, with changes allowed at most once per rolling year after the first set (abuse control).
- Introduce a persisted **notification center** (Instagram-style inbox) shared by mobile and web: list, unread badge, mark read, deep links — plus **OS push** to registered Find mobile devices when a notification is created.
- Create automated **birthday offers** for customers who have a birthday on file and a linked stamp holder at a shop that runs stamp loyalty; offers are redeemable at the counter; push/inbox only when the customer has a Find account (always true for birthday) and registered devices for push.
- Let shop owners send **campaign blasts** to linked stamp regulars of a shop (message + optional time-boxed perk), creating notification records and best-effort push.
- Extend owner **analytics** with quiet-period / daypart insights from `stamp_event` (e.g. “Tuesday mornings are quiet”) so owners know when to blast.
- Keep stamp-holder → Find user **linking optional**, but ship **link APIs in this change**: guests may still enroll without Find; authenticated enroll sets `user_id`, and an existing card can be linked later via holder credentials. Campaign/birthday *notification* audience is linked Find users; wallet-only holders stay on the stamp loop without inbox/push. Birthday data lives on the Find user, not the wallet holder.
- **Out of scope**: SMS, email, web push, geofence / lock-screen wallet relevance, multi-step drip sequences, merging owner dashboard aggregate “notifications” into the customer inbox.

## Capabilities

### New Capabilities

- `user-birthday`: Optional birthday on the Find user at register and profile update, with at-most-once-per-year change after the first set.
- `notification-center`: Persisted per-user notification inbox (mobile + web), unread state, mark-read, device registration, and OS push fan-out for Find mobile apps.
- `retention-offers`: Birthday offers and owner campaign blasts for stamp-linked Find customers, including counter redeem and offer lifecycle rules.
- `quiet-period-analytics`: Owner-facing quiet weekday/daypart analytics derived from stamp activity, surfaced on the existing analytics path.

### Modified Capabilities

- None. Main specs today are only `app-brand` and `mobile-ci`. Stamp program / wallet pass requirements live in the unarchived `wallet-loyalty-stamp-card` change; this change depends on that implementation but does not rewrite those requirements.

## Impact

- **API (`coffeeshop-go`)**: Extend `users` for birthday + last-birthday-change; register/profile APIs; notification and device-token tables/routes; offer/campaign domain and redeem; analytics response fields for quiet periods; scheduled birthday job; FCM (or equivalent) push sender config/secrets.
- **Web (`coffeeshop-frontend`)**: Profile birthday field; notification bell/inbox; owner campaign compose UI; quiet-period analytics widgets; staff redeem for retention offers.
- **Mobile (`coffeeshop-mobile`)**: Same customer/owner surfaces plus OS push permission, device token registration, and notification tap → inbox/deep link.
- **Entitlements**: Gate owner campaign send and quiet-period analytics with existing `stamp_loyalty` / `analytics` patterns (exact mapping in design); customer inbox is available to any authenticated Find user who receives notifications.
- **Non-goals**: SMS/email providers, Apple/Google wallet marketing messages, changing loyalty-plan tier CRUD.
