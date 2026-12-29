# calendar-sources Specification

## Purpose

Lets the user choose two or more Google calendars, remember that selection, and load a single merged list of today's events colored by source calendar.

## Requirements

### Requirement: List available calendars
After authentication, the system SHALL list calendars available to the signed-in account so the user can choose which ones to include.

#### Scenario: Calendars returned from Google
- **WHEN** the user is authenticated and calendar selection is needed
- **THEN** the system presents the account's calendars with identifiable names

### Requirement: Select and persist at least two calendars
The system SHALL require the user to select at least two calendars before showing the day agenda, and SHALL persist that selection for later launches.

#### Scenario: First-time selection of two calendars
- **WHEN** no calendar selection is stored and the user selects two or more calendars
- **THEN** the system saves the selection and uses those calendars for the agenda

#### Scenario: Fewer than two calendars selected
- **WHEN** the user attempts to confirm a selection with fewer than two calendars
- **THEN** the system rejects the confirmation and prompts the user to select at least two

#### Scenario: Launch with stored selection
- **WHEN** the user starts the app and a valid selection of two or more calendars is stored
- **THEN** the system loads events from those calendars without asking for selection again

### Requirement: Merge today's events
The system SHALL fetch events for the current local day from all selected calendars and present them as one chronologically ordered list.

#### Scenario: Overlapping events from two calendars
- **WHEN** two selected calendars each have an event today
- **THEN** both events appear in the merged list ordered by start time

### Requirement: Color by source calendar
The system SHALL visually distinguish each event by the color associated with its source calendar in the terminal UI.

#### Scenario: Events from different calendars
- **WHEN** the agenda shows events from two different selected calendars
- **THEN** events from each calendar use distinct colors derived from that calendar's color

### Requirement: Refresh events while the app is open
The system SHALL periodically refresh events from Google while the TUI remains open so newly created or changed meetings appear without restarting the app.

#### Scenario: Manual or periodic refresh
- **WHEN** a refresh occurs (user-triggered or on the configured interval)
- **THEN** the agenda updates from the selected calendars' current data for today
