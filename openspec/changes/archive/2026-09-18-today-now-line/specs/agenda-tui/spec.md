# Spec Delta

## ADDED Requirements

### Requirement: Current-time marker on TODAY tab
While the TODAY tab is visible, the system SHALL display a current-time marker in the day event list that indicates where the present moment falls relative to today's events. The marker SHALL NOT appear on the NEXT tab.

#### Scenario: Marker between past and upcoming events
- **WHEN** the TODAY tab is shown and the current time is after at least one ended event and before the next event's start
- **THEN** the list shows a NOW marker between those events that includes the current clock time

#### Scenario: Marker anchored to an in-progress event
- **WHEN** the TODAY tab is shown and the current time falls within an event's start and end
- **THEN** the NOW marker is shown anchored with that in-progress event (not merely as a distant gap separator elsewhere)

#### Scenario: Before the first event of the day
- **WHEN** the TODAY tab is shown and the current time is before every event's start
- **THEN** the NOW marker appears above the first upcoming event

#### Scenario: After the last event of the day
- **WHEN** the TODAY tab is shown and the current time is after every event's end
- **THEN** the NOW marker appears below the last event

#### Scenario: Empty day
- **WHEN** the TODAY tab is shown and there are no events today
- **THEN** the system may omit the NOW marker or show it alone without implying event boundaries

#### Scenario: Marker absent on NEXT tab
- **WHEN** the NEXT tab is shown
- **THEN** the NOW list marker is not rendered as part of that tab's content

### Requirement: Eye-catching NOW marker styling
The NOW marker SHALL use a high-contrast, eye-catching color distinct from ordinary event and divider styling, and SHALL include an English label indicating the current time (for example, including "NOW").

#### Scenario: Visual distinction
- **WHEN** the TODAY tab renders the NOW marker among events
- **THEN** the marker is visually distinct via a vivid color and readable English time/NOW labeling

### Requirement: Marker advances with the UI clock
The NOW marker position and displayed time SHALL update while the app remains open as the UI clock advances, without requiring a Google Calendar refresh solely to move the marker.

#### Scenario: Tick updates marker
- **WHEN** the UI clock advances while the TODAY tab is visible
- **THEN** the marker's displayed time and placement relative to events stay consistent with the new current time
