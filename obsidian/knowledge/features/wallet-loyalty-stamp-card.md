---
title: Wallet loyalty stamp card
change: wallet-loyalty-stamp-card
created: 2026-12-02
updated: 2026-12-02
status: implemented
tags:
  - feature
  - openspec
  - loyalty
---

# Wallet loyalty stamp card

## What It Does

Shops can run a wallet-native stamp program separate from BASIC/PREMIUM/VIP loyalty plan tiers. Customers enroll via a public QR/URL into Apple or Google Wallet without installing Find. Staff stamp and redeem at the counter on web and mobile. Pass progress updates from the ledger when credentials are configured.

## Behavior

- Owner/employee configures one stamp program per shop (`stampsRequired` ≥ 2, active flag), gated by `stamp_loyalty` (Growth+/Pro; not Starter).
- Public enroll creates a pass-bound holder and open card at 0 stamps; re-enroll with holder credentials returns the same open card.
- Inactive programs reject enroll and stamp without changing existing balances.
- Staff stamp by serial (scan or manual); completed cards must be redeemed; redeem auto-opens a new 0-stamp card.
- Wallet issuance stays off until Apple or Google credentials are present; Apple device registration uses ApplePass auth.

Specs: `openspec/changes/wallet-loyalty-stamp-card/specs/stamp-program/spec.md`, `wallet-pass-issuance/spec.md`.

## Where It Lives

- API: `coffeeshop-go/internal/handler/stamp.go`, `stamp_wallet.go`, `internal/wallet/`, migration `000003_stamp_loyalty`
- Web: public `/enroll/stamp/:shopId`, shop details Stamps tab (`stamp-management`, `stamp-enroll`)
- Mobile: shop detail tabs `stamp-program`, `stamp-counter`, `stamp-activity`
- Tests: `cmd/api/stamp_test.go`, `internal/wallet/*_test.go`, frontend `stamp-*.spec.ts`, mobile `test/features/stamp_tabs_test.dart`

## Verification

- `go test ./internal/wallet/ ./internal/subscription/ ./cmd/api/ -run 'TestStamp|TestApple|TestBuild|TestAsync|TestConfig|TestEntitlement'`
- `npm test -- --include='**/stamp-*.spec.ts'` (9 passed)
- `flutter test test/features/stamp_tabs_test.dart` (3 passed)

## OpenSpec

- Change: `openspec/changes/wallet-loyalty-stamp-card/`
