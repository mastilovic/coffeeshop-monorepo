# Spec Delta

## Purpose

Defines issuing and updating Apple Wallet and Google Wallet passes for a shop stamp card, including enroll-via-QR without requiring the Find customer app.

## ADDED Requirements

### Requirement: Shop exposes a public enroll link

For each shop with an active stamp program, the system SHALL provide a public enroll URL (and QR encoding of that URL) that does not require Find app login. Opening the enroll URL SHALL offer adding a stamp card to Apple Wallet or Google Wallet when the device supports it.

#### Scenario: Customer enrolls from QR without Find login

- **GIVEN** a shop with an active stamp program
- **WHEN** a customer opens the shop enroll URL without a Find account
- **THEN** the system creates a pass-bound stamp identity and offers an Apple Wallet or Google Wallet pass for that shop's stamp card

#### Scenario: Enroll rejected when program inactive

- **GIVEN** a shop whose stamp program is inactive
- **WHEN** a customer opens the enroll URL
- **THEN** the system does not issue a new wallet pass and shows that the program is unavailable

### Requirement: Wallet pass shows current stamp progress

Each issued pass SHALL display the shop identity, current stamp count, and stamps required for the free reward. After a successful stamp or redeem, the system SHALL update the pass so the wallet reflects the new balance without requiring the customer to re-enroll.

#### Scenario: Pass updates after stamp

- **GIVEN** a customer has a wallet pass showing 3 of 8 stamps
- **WHEN** staff successfully add a stamp to that card
- **THEN** the wallet pass updates to show 4 of 8 stamps

#### Scenario: Pass updates after redeem

- **GIVEN** a customer has a wallet pass showing a completed card ready to redeem
- **WHEN** staff redeem the card
- **THEN** the wallet pass updates to show a new open card at 0 stamps toward the current program target

### Requirement: Pass presents a scannable card identifier for staff

The issued pass SHALL include a barcode or QR payload that uniquely identifies the customer's open stamp card for that shop so staff can stamp or redeem from the web or mobile counter surface.

#### Scenario: Staff scan resolves the open card

- **GIVEN** a customer presents their wallet pass at the counter
- **WHEN** staff scan the pass barcode or QR from web or mobile
- **THEN** the system resolves the customer's open stamp card for that shop

#### Scenario: Unknown or revoked pass identifier rejected

- **GIVEN** a barcode or QR that does not match an open stamp card
- **WHEN** staff attempt to stamp using that identifier
- **THEN** the system rejects the action as card not found

### Requirement: Find app install is not required for the customer loop

Customers SHALL be able to enroll, receive stamps, see progress on the wallet pass, and redeem without installing or signing into the Find mobile or web app. Optional later linking of a pass identity to a Find user account MUST NOT block the core stamp loop.

#### Scenario: Full loop without Find account

- **GIVEN** a customer has never created a Find account
- **WHEN** they enroll via the public URL, receive stamps, and redeem a completed card
- **THEN** each step succeeds using only the wallet pass and staff counter actions
