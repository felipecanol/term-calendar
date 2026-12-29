# Proposal

## Why

In a chronological event list it is hard to see at a glance where “now” sits relative to past and upcoming meetings. Google Calendar’s moving now-line solves that on a time grid; the TODAY tab needs the same orientation cue adapted to a terminal list.

## What Changes

- Add a current-time (“NOW”) marker on the TODAY tab only
- Place the marker between past and future events when the clock is in a gap
- When an event is in progress, anchor the marker to that event
- Style the marker with a high-contrast, eye-catching color and show the current clock time
- Update the marker as the existing 1-second UI tick advances (no extra Google API calls)

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `agenda-tui`: Add a TODAY-tab current-time indicator that inserts/anchors a vivid NOW line in the day list

## Impact

- Primarily `internal/ui` (TODAY tab rendering) and small helpers/tests for marker placement
- Possibly a tiny pure helper in `internal/calendar` or `internal/ui` for “where does now fall in the sorted list”
- No auth, calendar fetch, alerts, or link-handling changes
- English UI copy remains required (`NOW` / time label)
