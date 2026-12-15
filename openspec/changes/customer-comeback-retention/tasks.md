# Tasks

## 1. Schema and birthday on users

- [x] 1.1 Add migration for `users.birthday_month`, `birthday_day`, optional `birthday_year`, and `birthday_changed_at`; verify migrate up/down against the Go test database.
- [x] 1.2 RED→GREEN: optional birthday on `POST /api/v2/auth/register` (valid set, omit, invalid reject); verify API/integration tests cover all three.
- [x] 1.3 RED→GREEN: `GET /api/v2/profile` returns birthday and `birthdayEditable`; first set always allowed; change inside 365 days rejected; change after 365 days allowed; non-birthday profile fields editable during cooldown — verify with API tests.

## 2. Notification center and push devices

- [x] 2.1 Add migration for `user_notification` and `user_push_device` tables with indexes needed for list/unread; verify migrate up/down.
- [x] 2.2 RED→GREEN: create notification helper persists per-user records; list newest-first, unread count, mark one read, mark all read, reject mark-read for another user — verify API tests.
- [x] 2.3 RED→GREEN: register/refresh/unregister mobile push device tokens for the current user; verify tests for register, refresh replace, unregister.
- [x] 2.4 Implement FCM (or test double) push sender invoked on notification create; verify unit test that devices trigger a send attempt and missing credentials/no devices still leave the inbox row intact.

## 3. Stamp holder linking

- [x] 3.1 RED→GREEN: authenticated link endpoint attaches an unlinked holder via enroll credentials; reject if linked to another user; verify API tests.
- [x] 3.2 RED→GREEN: public enroll with valid Bearer sets `stamp_holder.user_id`; anonymous enroll leaves it null; verify API tests.

## 4. Retention offers and campaigns

- [x] 4.1 Add migration for `retention_campaign` and `retention_offer` (types BIRTHDAY/CAMPAIGN, statuses, expiry, unique birthday-per-user-shop-year); verify migrate up/down.
- [x] 4.2 RED→GREEN: birthday job creates at most one open birthday offer + notification per linked regular per shop per calendar year with fixed copy “Happy birthday — first drink on us”; skip unset birthday and unlinked holders; verify job/API tests including idempotency.
- [x] 4.3 RED→GREEN: owner/employee campaign send (gated by shop access + `stamp_loyalty`) fans out notifications (and offers when perk defined) only to linked holders; unauthorized and unentitled rejected — verify API tests.
- [x] 4.4 RED→GREEN: staff redeem open unexpired offer for their shop; reject expired, cross-shop, and double redeem; customer can list own offers — verify API tests.

## 5. Quiet-period analytics

- [x] 5.1 RED→GREEN: extend `/api/v2/dashboard/analytics` with quiet weekday/daypart summary from `stamp_event` (28-day window, dayparts per design); empty/insufficient data safe; still gated by `analytics` entitlement and shop scope — verify API tests.

## 6. Web client

- [x] 6.1 RED→GREEN: registration + profile birthday UI with edit eligibility and cooldown error; verify component tests.
- [x] 6.2 RED→GREEN: Instagram-style notification bell/inbox (list, unread badge, mark read) on web; verify component tests.
- [x] 6.3 RED→GREEN: owner campaign compose + quiet-period analytics widgets; staff retention-offer redeem; customer link-card entry; verify component tests for happy path and entitlement/error states.

## 7. Mobile client

- [x] 7.1 RED→GREEN: registration + profile birthday parity with web; verify widget tests.
- [x] 7.2 RED→GREEN: notification inbox parity + FCM permission/token register/unregister wired to device APIs; tapping a push/inbox item opens the deep link; verify widget tests (push sender may be mocked).
- [x] 7.3 RED→GREEN: owner campaign + quiet-period analytics + staff redeem + link-card parity with web; verify widget tests.

## 8. Cross-cutting verification and docs

- [x] 8.1 Run Go tests covering birthday, notifications, linking, offers/campaigns, and quiet-period analytics; fix regressions before continuing.
- [x] 8.2 Run web and mobile unit/widget tests for the new surfaces; confirm inbox and birthday flows pass on both clients.
- [x] 8.3 Write `obsidian/knowledge/features/customer-comeback-retention.md` from `obsidian/templates/feature-note.md` and link it from `obsidian/INDEX.md`; verify the note describes delivered behavior, key scenarios, code locations, and how it was verified.

## Workflow follow-up

- Archive the change with `/opsx-archive` after review when implementation and verification are complete.
- Sync delta specs into main specs during archive as required by the project workflow.
