# Spec Delta

## Purpose

Creates birthday and owner-campaign retention offers for stamp-linked Find customers, notifies them through the notification center, and lets shop staff redeem offers at the counter.

## ADDED Requirements

### Requirement: Link stamp holder to Find user
An authenticated Find user SHALL be able to link an unlinked stamp holder to their account using the holder credentials issued at enroll. Public stamp enroll SHALL set `user_id` when the request carries a valid Find Bearer token. Linking a holder already linked to a different user MUST be rejected. Enroll without auth MUST continue to create an unlinked holder.

#### Scenario: Link existing unlinked holder
- **GIVEN** an authenticated Find user and an unlinked stamp holder with valid enroll credentials
- **WHEN** they submit a link request with those credentials
- **THEN** the holder’s user id is set to that Find user

#### Scenario: Reject link to another user's holder
- **GIVEN** a stamp holder already linked to user A
- **WHEN** user B attempts to link that holder
- **THEN** the system rejects the request and the holder remains linked to user A

#### Scenario: Authenticated enroll sets user id
- **GIVEN** a valid Find Bearer token and an active stamp program
- **WHEN** the user enrolls with that token
- **THEN** the new stamp holder is linked to that user

#### Scenario: Anonymous enroll stays unlinked
- **GIVEN** no Find auth on the enroll request
- **WHEN** a customer enrolls
- **THEN** the stamp holder is created with no user id

### Requirement: Birthday offer creation for linked regulars
On a user's birthday (month/day match in the shop's timezone or a documented default timezone), the system SHALL create at most one open birthday offer per shop per calendar year for each Find user who has a birthday set and a stamp holder linked to that user for a shop with an active stamp program. Creating the offer SHALL create a notification for that user.

#### Scenario: Birthday offer for linked stamp regular
- **GIVEN** a Find user with birthday today, linked stamp holder at shop A with an active stamp program, and no birthday offer for shop A this calendar year
- **WHEN** the birthday job runs
- **THEN** an open birthday offer for shop A is created and the user receives a notification

#### Scenario: No second birthday offer same year
- **GIVEN** a user who already received a birthday offer for shop A this calendar year
- **WHEN** the birthday job runs again the same day
- **THEN** no additional birthday offer is created for shop A

#### Scenario: No birthday offer without birthday
- **GIVEN** a linked stamp regular with birthday unset
- **WHEN** the birthday job runs
- **THEN** no birthday offer is created for that user

#### Scenario: No birthday offer without linked stamp holder
- **GIVEN** a Find user with birthday today and no stamp_holder.user_id link for shop A
- **WHEN** the birthday job runs
- **THEN** no birthday offer is created for shop A

### Requirement: Owner campaign blast to linked regulars
An authorized shop owner or employee SHALL be able to create a campaign for a shop with a message and optional time-bounded perk. The system SHALL create an offer (when a perk is defined) and a notification for each Find user linked via stamp holder to that shop. Users without a linked Find user MUST be skipped for notification and offer fan-out.

#### Scenario: Campaign reaches linked regulars
- **GIVEN** a shop with three stamp holders of which two are linked to Find users
- **WHEN** an authorized staff member sends a campaign
- **THEN** notifications are created for the two linked users and the unlinked holder is skipped

#### Scenario: Campaign requires authorization
- **GIVEN** a user who is not owner or employee of the shop
- **WHEN** they attempt to send a campaign for that shop
- **THEN** the system rejects the request

#### Scenario: Campaign gated by entitlement
- **GIVEN** a shop owner whose subscription does not include the retention campaign entitlement
- **WHEN** they attempt to send a campaign
- **THEN** the system rejects the request with an entitlement error

### Requirement: Counter redeem of retention offers
Authorized shop staff SHALL redeem an open, unexpired retention offer for their shop by offer identifier or customer lookup defined by the API. Redeem MUST be idempotent for an already-redeemed offer and MUST reject expired or other-shop offers.

#### Scenario: Redeem open offer
- **GIVEN** an open, unexpired birthday or campaign offer for shop A
- **WHEN** authorized staff for shop A redeems it
- **THEN** the offer becomes redeemed and cannot be redeemed again

#### Scenario: Reject expired offer
- **GIVEN** an offer past its expiry
- **WHEN** staff attempt to redeem it
- **THEN** the system rejects the redeem and leaves the offer unredeemed

#### Scenario: Reject cross-shop redeem
- **GIVEN** an open offer for shop A
- **WHEN** staff of shop B attempt to redeem it
- **THEN** the system rejects the redeem

### Requirement: Customer can view own open offers
An authenticated Find user SHALL be able to list their open retention offers (and recent redeemed/expired ones as defined by the API) across shops.

#### Scenario: List own offers
- **GIVEN** a user with an open birthday offer at shop A
- **WHEN** they request their offers
- **THEN** the open offer for shop A is included
