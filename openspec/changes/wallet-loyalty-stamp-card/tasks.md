# Tasks

## 1. Domain schema and entitlement

- [x] 1.1 Add migrations for `stamp_program`, `stamp_holder`, `stamp_card`, and `stamp_event` (separate from `loyalty_plan`) and verify migrate up/down succeeds against the Go test database.
- [x] 1.2 Add owner entitlement `stamp_loyalty` (default grant on Growth+ or equivalent non-Starter plans; not on Starter) and verify entitlement unit tests assert grant/deny for those plans.
- [x] 1.3 Add a feature/config flag that disables public enroll and pass issuance when wallet credentials are missing, and verify a unit test covers flag-off behavior without requiring real Apple/Google certs.

## 2. Stamp program API

- [x] 2.1 RED→GREEN: owner/employee can create or update one stamp program per shop (`stampsRequired` ≥ 2, active flag) via `/api/v2/stamp-*`, gated by shop access + `stamp_loyalty`; verify API tests for create, update, reject `stampsRequired` ≤ 1, and unauthorized access.
- [x] 2.2 RED→GREEN: inactive program rejects enroll and stamp attempts; verify API tests return an inactive-program error while leaving existing cards unchanged.

## 3. Cards, stamp, and redeem API

- [x] 3.1 RED→GREEN: public enroll creates a `stamp_holder` + open `stamp_card` at 0 stamps for an active program, and re-enroll returns the existing open card; verify API/integration tests for first enroll, duplicate enroll, and inactive-program reject.
- [x] 3.2 RED→GREEN: staff resolve a card by high-entropy scan serial and add exactly one stamp; verify tests for successful stamp, reject when at target, reject unknown serial, and reject non-owner/employee.
- [x] 3.3 RED→GREEN: staff redeem a completed card, record a redeem event, and auto-open a new 0-stamp card at the current program target; verify tests for successful redeem and reject when incomplete.
- [x] 3.4 RED→GREEN: shop owner/employee can list enrolled cards and recent stamp/redeem events for a shop; verify an API test returns events with card identity and timestamps.

## 4. Wallet pass issuance and updates

- [x] 4.1 Implement Apple Wallet + Google Wallet pass generation for an open stamp card (shop name, stamp progress, scannable serial) behind the credentials flag, and verify unit tests for pass field mapping using fixture/test signing material (no production secrets in repo).
- [x] 4.2 Wire public enroll to return/download the platform pass (or Google save URL) without Find/Keycloak login, and verify an integration test that enroll yields a pass payload or save URL when the flag is on.
- [x] 4.3 After stamp or redeem, update the wallet pass asynchronously from the ledger balance (retry on failure; do not roll back the ledger), and verify tests that a successful stamp triggers an update attempt and a failed update leaves the stamp persisted.
- [x] 4.4 Implement Apple Wallet web-service callbacks needed for device registration/updates (as required by PassKit), and verify handler tests for auth of pass-bound credentials and unknown serial rejection.

## 5. Public enroll page

- [x] 5.1 Add a thin public enroll route/page (outside the authenticated app shell) that loads shop program state and offers Apple/Google add actions, and verify a frontend test that an active program shows add CTAs and an inactive program shows unavailable.
- [x] 5.2 Expose or document the enroll URL/QR for owners (from program config or shop detail), and verify the URL matches the public enroll path used in 5.1.

## 6. Web owner and staff UI

- [x] 6.1 RED→GREEN: web owner/employee stamp-program config (stamps required, active) calling the stamp program API; verify component tests for save success and validation of `stampsRequired` ≤ 1.
- [x] 6.2 RED→GREEN: web counter stamp/redeem surface with camera scan when available and always with manual serial entry; verify component tests for stamp success, complete-card stamp reject, redeem success, and incomplete redeem reject.
- [x] 6.3 RED→GREEN: web stamp activity view for a shop; verify a component test renders recent stamp and redeem events from the API.

## 7. Mobile owner and staff UI

- [x] 7.1 RED→GREEN: mobile owner/employee stamp-program config parity with web fields; verify widget tests for save success and invalid `stampsRequired`.
- [x] 7.2 RED→GREEN: mobile counter stamp/redeem with scan + manual entry against the same API contract as web; verify widget tests for stamp, redeem, and unauthorized/error handling.
- [x] 7.3 RED→GREEN: mobile stamp activity view parity; verify a widget test renders recent events.

## 8. Cross-client verification and docs

- [x] 8.1 Run Go stamp/wallet API test suite and confirm all new stamp-program and wallet-pass scenarios from the specs pass; fix regressions before continuing.
- [x] 8.2 Run web and mobile unit/widget tests for stamp config, counter, and activity; confirm both clients cover stamp and redeem success paths.
- [x] 8.3 Write `obsidian/knowledge/features/wallet-loyalty-stamp-card.md` from `obsidian/templates/feature-note.md` and link it from `obsidian/INDEX.md`; verify the note describes delivered behavior, key scenarios, code locations, and how it was verified.

## Workflow follow-up

- Archive the change with `/opsx-archive` after review when implementation and verification are complete.
- Sync delta specs into main specs during archive as required by the project workflow.
