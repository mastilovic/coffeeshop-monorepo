# terms-of-service Specification

## Purpose

Provides a public terms of service for Find that both clients can point to, with in-app entry points on web and mobile.

## Requirements

### Requirement: Public terms of service page

The web app SHALL expose a terms of service at the path `/terms-of-service` that is reachable without authentication. The page SHALL present draft terms text that covers accounts and acceptable use, reservations, billing/subscriptions, and loyalty stamps or offers. The page SHALL use the short product name `Find` where the product is named.

#### Scenario: Unauthenticated visitor can open terms

- **WHEN** a visitor who is not signed in navigates to `/terms-of-service`
- **THEN** the terms of service page is shown without redirecting to login

#### Scenario: Page covers required topics and product name

- **WHEN** a visitor views `/terms-of-service`
- **THEN** the page content mentions accounts or acceptable use, reservations, billing or subscriptions, loyalty stamps or offers, and the product name `Find`

#### Scenario: Signed-in user can open terms

- **WHEN** a signed-in user navigates to `/terms-of-service`
- **THEN** the terms of service page is shown (the route remains public and is not behind the authenticated shell)

### Requirement: Web entry points to the terms of service

The web app SHALL provide a navigation link to `/terms-of-service` on the login page, the register page, and the signed-in profile page.

#### Scenario: Login links to terms

- **WHEN** a visitor views the login page
- **THEN** a link labeled for the terms of service navigates to `/terms-of-service`

#### Scenario: Register links to terms

- **WHEN** a visitor views the register page
- **THEN** a link labeled for the terms of service navigates to `/terms-of-service`

#### Scenario: Profile links to terms

- **WHEN** a signed-in user views the profile page
- **THEN** a link labeled for the terms of service navigates to `/terms-of-service`

### Requirement: Mobile opens the hosted terms of service

The phone app SHALL provide a Profile action that opens the canonical public terms of service URL in the device’s system browser. The canonical URL SHALL be `https://app.kafenerija.online/terms-of-service` unless a build-time configuration overrides the host. The phone app SHALL NOT embed a separate offline copy of the terms text.

#### Scenario: Profile action launches hosted terms URL

- **WHEN** a signed-in user chooses the terms of service action on the Profile screen
- **THEN** the system browser opens `https://app.kafenerija.online/terms-of-service` (or the configured host equivalent ending in `/terms-of-service`)

#### Scenario: Mobile does not embed terms body

- **WHEN** a user opens the terms of service from Profile
- **THEN** the app does not render a native duplicate of the full terms document body
