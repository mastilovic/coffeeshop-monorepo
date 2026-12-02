# frontend-shell-cache Specification

## Purpose

Defines how the production static host serves the Find web shell and its build assets so a new deploy replaces a cached shell on the next visit, while fingerprinted files stay cacheable.

## Requirements

### Requirement: SPA shell is revalidated

The production static host for the built web app SHALL respond to `/`, `/index.html`, and extensionless client routes (including `/privacy-policy`) with the current HTML shell, status 200, and `Cache-Control: no-cache`. Those responses MUST NOT use a long-lived or immutable cache directive. The Angular dev server is outside this requirement.

#### Scenario: Public client route returns the current shell

- **WHEN** a client requests `/privacy-policy` from the production static host
- **THEN** the response is status 200, the HTML shell, and `Cache-Control: no-cache`

#### Scenario: Direct shell request is revalidated

- **WHEN** a client requests `/index.html` from the production static host
- **THEN** the response is status 200, the HTML shell, and `Cache-Control: no-cache`

#### Scenario: Site root returns the shell

- **WHEN** a client requests `/` from the production static host
- **THEN** the response is status 200, the HTML shell, and `Cache-Control: no-cache`

#### Scenario: Shell is not stored as immutable

- **WHEN** a client receives the HTML shell for `/`, `/index.html`, or an extensionless client route
- **THEN** `Cache-Control` does not include `immutable` and does not include `max-age=31536000`

### Requirement: Fingerprinted assets use a long immutable cache

The production static host SHALL serve an existing fingerprinted JavaScript or CSS file (a build output whose filename contains the content hash produced when output hashing is `all`) with status 200 and `Cache-Control: public, max-age=31536000, immutable`.

#### Scenario: Hashed script is immutable

- **WHEN** a client requests a fingerprinted `.js` file that exists on the static host
- **THEN** the response is status 200, that file, and `Cache-Control: public, max-age=31536000, immutable`

#### Scenario: Hashed stylesheet is immutable

- **WHEN** a client requests a fingerprinted `.css` file that exists on the static host
- **THEN** the response is status 200, that file, and `Cache-Control: public, max-age=31536000, immutable`

### Requirement: Missing fingerprinted assets are not the shell

The production static host SHALL respond with status 404 when a client requests a fingerprinted `.js` or `.css` filename that is not present. The response body MUST NOT be the HTML shell.

#### Scenario: Missing hashed script is not found

- **WHEN** a client requests a fingerprinted `.js` filename that is not on the static host
- **THEN** the response is status 404 and the body is not the HTML shell

#### Scenario: Missing hashed stylesheet is not found

- **WHEN** a client requests a fingerprinted `.css` filename that is not on the static host
- **THEN** the response is status 404 and the body is not the HTML shell

### Requirement: API paths are not the shell

The production static host SHALL keep proxying `/api/` to the backend. An `/api/` response MUST NOT be the HTML shell and MUST NOT carry `Cache-Control: public, max-age=31536000, immutable`.

#### Scenario: API path is not the HTML shell

- **WHEN** a client requests `/api/v2/auth/login` from the production static host
- **THEN** the response body is not the HTML shell and `Cache-Control` is not `public, max-age=31536000, immutable`

### Requirement: Unhashed static files are not immutable

The production static host SHALL serve an existing unhashed static file, such as `favicon.png`, as that file. The response MUST NOT use `Cache-Control: public, max-age=31536000, immutable`.

#### Scenario: Favicon is not an immutable fingerprinted asset

- **WHEN** a client requests `/favicon.png` and that file exists on the static host
- **THEN** the response is status 200, that file, and `Cache-Control` is not `public, max-age=31536000, immutable`
