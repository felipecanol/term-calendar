# Spec Delta

## Purpose

Provides an English-language terminal UI that highlights the next meeting and lists today's events with live time-remaining status while the app stays open.

## ADDED Requirements

### Requirement: Hybrid day view
While running, the system SHALL display a hybrid view consisting of a highlighted NEXT meeting section and a full list of today's events from the selected calendars.

#### Scenario: Day with upcoming meetings
- **WHEN** the user has at least one meeting later today that has not ended
- **THEN** the NEXT section shows the soonest upcoming (or in-progress) meeting and the day list shows all of today's events

#### Scenario: No remaining meetings today
- **WHEN** all of today's events have ended (or there are none)
- **THEN** the UI indicates in English that there is no next meeting and still shows today's events if any exist

### Requirement: Per-event countdown and status
The system SHALL show for each event how much time remains until it starts, or an English status when it is in progress or has ended, and SHALL update these displays while the app is open without requiring a Google refresh for clock ticks.

#### Scenario: Upcoming event
- **WHEN** an event's start time is in the future
- **THEN** the UI shows remaining time until start in English (for example, "in 11 min")

#### Scenario: Event in progress
- **WHEN** the current time is between the event's start and end
- **THEN** the UI shows an English in-progress status for that event

#### Scenario: Event ended
- **WHEN** the current time is after the event's end
- **THEN** the UI shows an English ended status for that event and keeps the event visible in today's list

### Requirement: English UI copy
All user-visible strings in the TUI (labels, help text, statuses, errors) SHALL be in English.

#### Scenario: Help and status labels
- **WHEN** the user views the agenda or help/keybinding hints
- **THEN** all visible copy is in English

### Requirement: Session lifetime
The system SHALL run only for the lifetime of the terminal process; closing the app or exiting the TUI SHALL stop updates and alerts.

#### Scenario: User quits the TUI
- **WHEN** the user exits the application
- **THEN** no further agenda updates or meeting alerts occur until the user starts the app again

### Requirement: Keyboard navigation
The system SHALL allow the user to navigate the day list with the keyboard and quit the app with a documented keybinding.

#### Scenario: Quit
- **WHEN** the user presses the quit keybinding
- **THEN** the application exits cleanly
