---
title: Customer comeback retention
change: customer-comeback-retention
created: 2026-12-02
updated: 2026-12-02
status: implemented
tags:
  - feature
  - openspec
  - retention
---

# Customer comeback retention

## What It Does

Customers can store an optional birthday and link a stamp card to their account. Linked regulars receive an in-app notification (and a best-effort phone push) for a birthday drink and for owner or employee campaign messages. Staff redeem those offers at the counter. Owners with analytics see which weekday and daypart have been quiet over the last 28 days.

## Behavior

- Birthday is optional at registration. The first profile set is always allowed. A later change, including a clear, waits until 365 days after `birthday_changed_at`. Sending the same date again does nothing. Invalid dates are rejected before Keycloak. Profile returns `birthday` and `birthdayEditable`.
- The inbox is the source of truth: newest first, unread count, mark one read, mark all read. Another user's notification cannot be marked read. Device tokens register, refresh, and unregister for `ios` or `android`. Push runs after the inbox row is committed. Missing FCM credentials or no devices leave the inbox row in place. There is no SMS or email.
- `POST /api/v2/stamp/link` attaches an unlinked holder when the authentication token matches. A holder already linked to someone else is rejected. Public enroll with a valid bearer token sets `user_id`; anonymous enroll leaves it null. Re-enroll does not auto-link.
- The birthday job creates at most one open birthday offer and notification per linked regular, shop, and calendar year, with the copy `Happy birthday — first drink on us`. It skips unset birthdays, unlinked holders, and shops without an active stamp program. The offer expires at the next midnight in `Europe/Belgrade`.
- Owner, employee, or admin with `stamp_loyalty` can send a campaign to linked holders at that shop. A perk requires a future expiry and creates offers. Unlinked holders are skipped. Staff redeem an open unexpired offer for their shop. Redeeming again is a no-op success. Expired offers stay unredeemed. An offer for another shop is rejected. Customers can list their own offers.
- Quiet periods use stamp and redeem events from the last 28 days in `Europe/Belgrade`. Dayparts are morning, midday, afternoon, and evening. Fewer than 20 events is insufficient data. The quietest slots are the lowest non-zero counts. The block is still gated by the `analytics` entitlement and shop scope.

Specs: `openspec/changes/customer-comeback-retention/specs/`.

## Where It Lives

- API: migrations `000004`–`000006`; `internal/birthday`, `internal/notification`, `internal/retention`; handlers `profile.go`, `auth.go`, `notification.go`, `retention.go`, `stamp.go`, `dashboard.go`. The hourly birthday scheduler starts only from `cmd/api/main.go`.
- FCM: `FCM_PROJECT_ID` and `FCM_SERVICE_ACCOUNT_JSON`. Empty credentials skip the send.
- Web: register and profile birthday, notification bell, dashboard campaign compose and quiet slots, stamp-management offer redeem, profile link-card.
- Mobile: the same surfaces. Phone push goes through `PushGateway`. The default gateway does not talk to Firebase; a test double covers permission, token register/unregister, and deep-link open.

## Verification

- `go test -count=1 -timeout 180s -run 'TestRegister_OptionalBirthday|TestProfile_BirthdayCooldown|TestNotifications_ListAndMarkRead|TestPushDevices_RegisterRefreshUnregister|TestStampLinkAndAuthenticatedEnroll|TestBirthdayJobAndCampaignAndRedeem|TestQuietPeriodAnalytics' .` in `coffeeshop-go/cmd/api` — pass.
- `npx ng test --watch=false` for register, profile, notification bell, dashboard, stamp management, and layout specs — pass.
- `flutter test` for the new register, profile, inbox, push, quiet-period, campaign, and offer-redeem widget tests, plus the existing analytics, stamp, and privacy tests — pass.

## OpenSpec

- Change: `openspec/changes/customer-comeback-retention/`
