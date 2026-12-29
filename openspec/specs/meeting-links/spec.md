# meeting-links Specification

## Purpose

Extracts conference join URLs from calendar events and lets the user open them in the browser or copy them to the clipboard from the TUI.

## Requirements

### Requirement: Extract join URL
For each event, the system SHALL determine a join URL when Google provides conference data (for example Meet) or when a recognizable meeting URL appears in the event location or description.

#### Scenario: Google Meet event
- **WHEN** an event includes Google Meet conference data with a join link
- **THEN** the system treats that link as the event's join URL

#### Scenario: URL in location or description
- **WHEN** an event has no conference data but contains a recognizable https meeting URL in location or description
- **THEN** the system may use that URL as the join URL

#### Scenario: No join URL
- **WHEN** an event has no conference data and no recognizable meeting URL
- **THEN** the system does not invent a link and indicates that no join URL is available

### Requirement: Display join URL
When a join URL exists for the focused or NEXT meeting, the system SHALL display it in the TUI.

#### Scenario: NEXT meeting with link
- **WHEN** the NEXT meeting has a join URL
- **THEN** that URL is visible in the NEXT section

### Requirement: Open join URL in browser
The system SHALL provide a keybinding to open the join URL of the selected or NEXT meeting in the system default browser.

#### Scenario: Open link
- **WHEN** the user presses the open-link keybinding on a meeting that has a join URL
- **THEN** the system opens that URL in the default browser

#### Scenario: Open with no link
- **WHEN** the user presses the open-link keybinding on a meeting with no join URL
- **THEN** the system shows an English message that no link is available and does not open a browser

### Requirement: Copy join URL to clipboard
The system SHALL provide a keybinding to copy the join URL of the selected or NEXT meeting to the system clipboard.

#### Scenario: Copy link
- **WHEN** the user presses the copy-link keybinding on a meeting that has a join URL
- **THEN** the join URL is placed on the system clipboard

#### Scenario: Copy with no link
- **WHEN** the user presses the copy-link keybinding on a meeting with no join URL
- **THEN** the system shows an English message that no link is available and does not change the clipboard to a fabricated URL
