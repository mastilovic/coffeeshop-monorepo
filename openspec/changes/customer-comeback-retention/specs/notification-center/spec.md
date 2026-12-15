# Spec Delta

## Purpose

Provides a persisted Instagram-style notification inbox for Find users on mobile and web, plus OS push delivery to registered mobile devices when new notifications are created.

## ADDED Requirements

### Requirement: Persisted notification inbox
The system SHALL store notifications per Find user with type, title, body, deep-link target, created time, and read state, and SHALL expose list and unread-count APIs usable by mobile and web clients.

#### Scenario: List notifications newest first
- **GIVEN** an authenticated user with multiple notifications
- **WHEN** they request their notification list
- **THEN** notifications are returned newest first with unread state for each item

#### Scenario: Unread count
- **GIVEN** an authenticated user with three unread and two read notifications
- **WHEN** they request the unread count
- **THEN** the system returns three

#### Scenario: Empty inbox
- **GIVEN** an authenticated user with no notifications
- **WHEN** they request their notification list
- **THEN** the system returns an empty list and unread count zero

### Requirement: Mark notifications read
The system SHALL allow an authenticated user to mark one notification or all notifications as read. Marking an already-read item MUST be idempotent.

#### Scenario: Mark one as read
- **GIVEN** an unread notification belonging to the user
- **WHEN** they mark that notification as read
- **THEN** it is read and unread count decreases by one

#### Scenario: Mark all as read
- **GIVEN** a user with multiple unread notifications
- **WHEN** they mark all as read
- **THEN** unread count is zero

#### Scenario: Cannot mark another user's notification
- **GIVEN** a notification belonging to user A
- **WHEN** user B attempts to mark it as read
- **THEN** the system rejects the request without changing read state

### Requirement: Mobile device registration for push
The system SHALL allow an authenticated Find mobile client to register and refresh a push device token for the current user, and to unregister that device.

#### Scenario: Register device token
- **GIVEN** an authenticated user
- **WHEN** the mobile client registers a valid device token
- **THEN** the token is stored for that user

#### Scenario: Refresh same device token
- **GIVEN** a user with an existing device registration
- **WHEN** the client re-registers an updated token for the same device identity
- **THEN** the stored token is replaced and no duplicate active registration remains for that device

#### Scenario: Unregister device
- **GIVEN** a registered device for the user
- **WHEN** the client unregisters that device
- **THEN** the device no longer receives pushes for that user

### Requirement: OS push on notification create
When a notification is created for a user, the system SHALL attempt OS push to that user's registered mobile devices. Failure to push MUST NOT roll back the persisted inbox notification. Users with no registered devices MUST still receive the inbox record.

#### Scenario: Push attempted when devices exist
- **GIVEN** a user with at least one registered device
- **WHEN** a notification is created for that user
- **THEN** the inbox record exists and a push delivery attempt is made to registered devices

#### Scenario: Inbox without devices
- **GIVEN** a user with no registered devices
- **WHEN** a notification is created for that user
- **THEN** the inbox record exists and no push error is returned to the creating flow

### Requirement: No SMS or email delivery
The notification center SHALL NOT send SMS or email for these notifications.

#### Scenario: Delivery channels limited
- **GIVEN** a notification is created for a user
- **WHEN** delivery runs
- **THEN** only inbox persistence and optional OS push are used
