# Spec Delta

## Purpose

Defines per-shop stamp loyalty programs: rules, customer stamp balances, counter stamp and redeem, and owner configuration plus activity on web and mobile.

## ADDED Requirements

### Requirement: Shop owner configures a stamp program

The system SHALL allow a shop owner or employee with shop access to create or update one active stamp program per shop, including stamps required for a free reward (minimum 2) and active/inactive state. Stamp programs SHALL be independent of existing loyalty plan tiers (`BASIC` / `PREMIUM` / `VIP`).

#### Scenario: Owner creates an active program

- **GIVEN** a shop with no stamp program
- **WHEN** an owner sets stamps required to 8 and activates the program
- **THEN** the shop has one active stamp program requiring 8 stamps for a free reward

#### Scenario: Invalid stamps-required rejected

- **GIVEN** a shop owner editing the stamp program
- **WHEN** they set stamps required to 1 or less
- **THEN** the system rejects the change and the previous program settings remain unchanged

#### Scenario: Inactive program blocks new enrollments and stamps

- **GIVEN** a shop whose stamp program is inactive
- **WHEN** staff attempt to stamp a card or a customer attempts to enroll
- **THEN** the system rejects the action with an inactive-program error

### Requirement: Customer holds one stamp balance per shop

The system SHALL maintain at most one open stamp card (balance) per customer identity per shop. The balance SHALL record stamps earned toward the program target and whether the card is ready to redeem.

#### Scenario: First enrollment creates a zero-stamp card

- **GIVEN** a shop with an active stamp program and a customer with no card for that shop
- **WHEN** the customer enrolls in the stamp program
- **THEN** the system creates an open card with 0 stamps and stamps-required equal to the program target

#### Scenario: Re-enrollment does not duplicate an open card

- **GIVEN** a customer already has an open stamp card for a shop
- **WHEN** they enroll again for the same shop
- **THEN** the system returns the existing open card and does not create a second open card

### Requirement: Staff can stamp a card at the counter on web and mobile

An authenticated shop owner or employee for that shop SHALL be able to add exactly one stamp to a customer's open card by presenting the card identifier (scan or manual entry) from both the web client and the mobile client. Stamping SHALL fail when the card is already at the redeem threshold until it is redeemed.

#### Scenario: Successful stamp from web

- **GIVEN** an open card with 3 of 8 stamps for an active shop program
- **WHEN** a shop employee stamps that card from the web counter surface
- **THEN** the card shows 4 of 8 stamps

#### Scenario: Successful stamp from mobile

- **GIVEN** an open card with 3 of 8 stamps for an active shop program
- **WHEN** a shop employee stamps that card from the mobile counter surface
- **THEN** the card shows 4 of 8 stamps

#### Scenario: Stamp rejected when card is complete

- **GIVEN** an open card with stamps equal to the program target
- **WHEN** staff attempt to add another stamp
- **THEN** the system rejects the stamp and instructs that the card must be redeemed first

#### Scenario: Stamp rejected for unauthorized user

- **GIVEN** a user who is not an owner or employee of the shop
- **WHEN** they attempt to stamp a card for that shop
- **THEN** the system rejects the request as unauthorized

### Requirement: Staff can redeem a completed card on web and mobile

When an open card has stamps equal to the program target, an authenticated shop owner or employee SHALL be able to redeem it from both web and mobile. Redemption SHALL record a free-reward event and open a new card at 0 stamps for the same customer and shop using the current program target.

#### Scenario: Redeem completed card

- **GIVEN** an open card with stamps equal to the program target
- **WHEN** staff redeem the card from web or mobile
- **THEN** the system records a redemption and the customer has a new open card with 0 stamps

#### Scenario: Redeem rejected when incomplete

- **GIVEN** an open card below the program target
- **WHEN** staff attempt to redeem it
- **THEN** the system rejects the redemption

### Requirement: Owner can view stamp activity for a shop

The system SHALL let a shop owner or employee view enrolled cards and recent stamp/redeem events for their shop on both web and mobile.

#### Scenario: Activity lists recent stamps

- **GIVEN** stamps and redemptions have occurred for a shop
- **WHEN** an owner opens stamp activity for that shop on web or mobile
- **THEN** the view shows recent stamp and redeem events with card identity and timestamps
