# meeting-alerts Specification

## Purpose

Warns the user five minutes before each meeting starts with an in-app alert while the terminal UI is open, without requiring a background daemon.

## Requirements

### Requirement: Five-minute warning
While the TUI is open, the system SHALL issue an in-app alert when an upcoming meeting from a selected calendar reaches five minutes before its start time.

#### Scenario: Meeting approaching
- **WHEN** the TUI is open and a selected-calendar meeting is five minutes from start
- **THEN** the system shows an in-app alert that identifies the meeting in English

#### Scenario: Alert only once per meeting instance
- **WHEN** a meeting has already triggered its five-minute alert in the current session
- **THEN** the system does not repeatedly re-alert for that same meeting instance solely because time continues to pass

### Requirement: Alerts only while open
The system SHALL NOT deliver meeting alerts when the application is not running.

#### Scenario: App closed before the five-minute mark
- **WHEN** the application is not running at the five-minute-before-start moment
- **THEN** no alert is delivered for that meeting until and unless the app is open at a later eligible time and the product rules for late join still apply (MVP: no catch-up alerts after the window if the app was closed)

### Requirement: Include join context in alert when available
When the meeting has a known join link, the five-minute in-app alert SHALL surface that link or make it immediately actionable from the alert context (for example, via the NEXT section focus).

#### Scenario: Meeting with join link
- **WHEN** a five-minute alert fires for a meeting that has a join URL
- **THEN** the user can see or reach that join URL from the alerted meeting without leaving the TUI workflow
