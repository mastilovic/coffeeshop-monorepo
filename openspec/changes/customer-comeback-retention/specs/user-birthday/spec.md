# Spec Delta

## Purpose

Lets Find users optionally store a birthday on their account and change it at most once per rolling year so shops can run birthday retention offers without easy date abuse.

## ADDED Requirements

### Requirement: Optional birthday at registration
The system SHALL accept an optional birthday (month and day at minimum; year MAY be omitted) on account registration and persist it on the user when provided. Omitting birthday MUST succeed.

#### Scenario: Register with birthday
- **GIVEN** a valid registration payload that includes a birthday
- **WHEN** the user registers
- **THEN** the account is created with that birthday stored

#### Scenario: Register without birthday
- **GIVEN** a valid registration payload with no birthday
- **WHEN** the user registers
- **THEN** the account is created with birthday unset

#### Scenario: Register with invalid birthday
- **GIVEN** a registration payload with an invalid birthday value
- **WHEN** the user registers
- **THEN** the system rejects the request without creating the account

### Requirement: Profile exposes birthday and edit eligibility
The authenticated profile response SHALL include the user's birthday when set and whether the birthday can be changed now (based on the once-per-year rule).

#### Scenario: Profile shows unset birthday
- **GIVEN** an authenticated user with no birthday
- **WHEN** they fetch their profile
- **THEN** birthday is absent or null and birthday is reported as editable

#### Scenario: Profile shows set birthday
- **GIVEN** an authenticated user with a birthday on file
- **WHEN** they fetch their profile
- **THEN** the birthday is returned and edit eligibility reflects the once-per-year rule

### Requirement: First birthday set is always allowed
The system SHALL allow an authenticated user with no birthday to set one via profile update without waiting for a cooldown.

#### Scenario: First set after registration
- **GIVEN** an authenticated user with birthday unset
- **WHEN** they update their profile with a valid birthday
- **THEN** the birthday is stored and a birthday-change timestamp is recorded

### Requirement: Birthday changes limited to once per rolling year
After a birthday has been set, the system SHALL reject further birthday changes until 365 days have elapsed since the last successful birthday change. Clearing birthday counts as a change subject to the same rule.

#### Scenario: Change within cooldown rejected
- **GIVEN** a user who set or changed birthday fewer than 365 days ago
- **WHEN** they attempt to change birthday again
- **THEN** the system rejects the change and leaves the existing birthday unchanged

#### Scenario: Change after cooldown allowed
- **GIVEN** a user whose last birthday change was at least 365 days ago
- **WHEN** they update birthday to a new valid value
- **THEN** the birthday is updated and the birthday-change timestamp is refreshed

#### Scenario: Non-birthday profile fields remain editable
- **GIVEN** a user inside the birthday cooldown window
- **WHEN** they update a non-birthday profile field
- **THEN** the update succeeds and birthday is unchanged
