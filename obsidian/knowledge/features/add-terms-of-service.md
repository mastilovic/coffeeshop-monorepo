---
title: Terms of service page
change: add-terms-of-service
created: 2026-12-15
updated: 2026-12-15
status: implemented
tags:
  - feature
  - openspec
---

# Terms of service page

## What It Does

Find exposes a public draft terms of service at `/terms-of-service` on the web app. Login, register, and profile link to it. The phone Profile screen opens the same hosted URL in the system browser.

## Behavior

- Unauthenticated and signed-in visitors can open `/terms-of-service` without being forced through login.
- Draft copy covers accounts/acceptable use, reservations, billing/subscriptions, and loyalty stamps/offers, and names the product `Find`.
- Web entry points: login, register, profile (alongside Privacy Policy).
- Mobile opens `https://app.kafenerija.online/terms-of-service` (from `AppConfig.termsOfServiceUrl`); it does not embed a native copy of the terms body.

Spec: `openspec/changes/add-terms-of-service/specs/terms-of-service/spec.md`

## Where It Lives

- Web route: `coffeeshop-frontend/src/app/app.routes.ts`
- Page: `coffeeshop-frontend/src/app/features/terms-of-service/terms-of-service.component.ts`
- Links: login, register, profile components
- Mobile URL: `coffeeshop-mobile/lib/core/config/app_config.dart`
- Mobile action: `coffeeshop-mobile/lib/features/profile/profile_screen.dart` (`url_launcher`)

## Verification

- `npx ng test --watch=false --include=src/app/features/terms-of-service/terms-of-service.component.spec.ts --include=src/app/features/auth/login.component.spec.ts --include=src/app/features/auth/register.component.spec.ts --include=src/app/features/profile/profile.component.spec.ts` (13 passed)
- `flutter test test/features/profile/profile_terms_of_service_test.dart test/core/config/app_config_test.dart` (passed)

## OpenSpec

- Change: `openspec/changes/add-terms-of-service/`
