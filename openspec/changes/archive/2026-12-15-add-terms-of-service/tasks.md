# Tasks

## 1. Public web terms of service page

- [x] 1.1 Write a failing frontend test that navigating to `/terms-of-service` without auth renders a page whose content mentions accounts or acceptable use, reservations, billing or subscriptions, loyalty stamps or offers, and uses the short product name `Find`. Run the test and confirm RED (missing route/component).
- [x] 1.2 Add a public top-level `terms-of-service` route (no `authGuard` / `guestGuard`, not under `LayoutComponent`) and a standalone terms-of-service component with draft English copy covering those topics. Re-run the test from 1.1 and confirm GREEN. Run the relevant frontend tests and confirm no regressions.

## 2. Web entry points

- [x] 2.1 Write failing tests that login, register, and profile pages each expose a Terms of Service link to `/terms-of-service`. Run them and confirm RED.
- [x] 2.2 Add the Terms of Service links on login, register, and the signed-in profile view (alongside Privacy Policy). Re-run the tests from 2.1 and confirm GREEN.

## 3. Mobile Profile opens hosted URL

- [x] 3.1 Add `termsOfServiceUrl` on `AppConfig` defaulting to `https://app.kafenerija.online/terms-of-service`. Verify the constant resolves to that URL in a unit test (extend existing `app_config_test.dart`). Confirm RED then GREEN for the config assertion.
- [x] 3.2 Write a failing Profile test that choosing Terms of Service invokes launching `AppConfig`’s terms-of-service URL (mock the launcher). Run it and confirm RED.
- [x] 3.3 Add the Profile Terms of Service action that opens the configured URL in the system browser (no in-app duplicate terms body). Re-run the test from 3.2 and confirm GREEN. Run `flutter test` for the affected suite and confirm it passes.

## 4. Integration check and feature note

- [x] 4.1 Manually or via targeted tests confirm: unauthenticated `/terms-of-service` does not redirect to login; signed-in access still shows the page; mobile action uses the absolute `/terms-of-service` URL. Record the commands run.
- [x] 4.2 Write `obsidian/knowledge/features/add-terms-of-service.md` from `obsidian/templates/feature-note.md`. Record the public route, draft topics, web/mobile entry points, canonical URL, and verification commands. Link it from the Features section of `obsidian/INDEX.md`. Verify both files exist and the index link resolves.

## Workflow follow-up

- Archive the change after implementation and review are complete (`/opsx-archive`).
