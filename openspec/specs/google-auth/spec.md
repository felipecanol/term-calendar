# google-auth Specification

## Purpose

Authenticates the user to Google Calendar with a desktop OAuth flow and keeps credentials available for later sessions without repeating login every launch.

## Requirements

### Requirement: Desktop OAuth sign-in
The system SHALL authenticate the user to Google Calendar using an OAuth 2.0 desktop (installed-app) flow that opens the system browser for consent.

#### Scenario: First launch without stored credentials
- **WHEN** the user starts the app and no valid credentials are stored
- **THEN** the system initiates the OAuth consent flow in the system browser and obtains access to Calendar data after successful consent

#### Scenario: User denies consent
- **WHEN** the user denies OAuth consent in the browser
- **THEN** the system does not store credentials and presents an English error explaining that Calendar access is required

### Requirement: Persist and reuse tokens
The system SHALL persist OAuth tokens on the local filesystem after successful sign-in and SHALL reuse them on subsequent launches, refreshing access tokens when expired without requiring browser consent when the refresh token remains valid.

#### Scenario: Subsequent launch with valid tokens
- **WHEN** the user starts the app and stored credentials are still valid (or refreshable)
- **THEN** the system authenticates without prompting the browser for consent again

#### Scenario: Refresh token revoked or invalid
- **WHEN** stored credentials cannot be refreshed
- **THEN** the system clears or ignores the invalid credentials and requires a new OAuth sign-in

### Requirement: Credential storage location
The system SHALL store credentials under a per-user application config directory on the local machine (not in the project working tree).

#### Scenario: Credentials written after sign-in
- **WHEN** OAuth completes successfully
- **THEN** tokens are written only under the application config directory for the current user
