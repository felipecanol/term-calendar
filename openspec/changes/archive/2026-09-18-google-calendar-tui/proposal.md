# Proposal

## Why

Checking Google Calendar from a browser or phone breaks terminal-focused workflows. A local TUI that shows today's meetings, countdowns, join links, and a short warning before each meeting starts keeps scheduling awareness in the same place as day-to-day work—without a background daemon.

## What Changes

- Add a Go terminal app (Bubble Tea) that runs only while the terminal session is open
- Authenticate to Google Calendar via desktop OAuth and persist tokens locally
- Let the user select and persist at least two calendars; merge their events into one day agenda
- Show a hybrid view: highlighted NEXT meeting plus the full day list
- Show per-event time remaining (or in progress / ended); warn 5 minutes before start (in-app)
- Color events by source calendar; support open and copy for conference join links
- Use English for all UI strings and code comments

## Capabilities

### New Capabilities

- `google-auth`: Desktop OAuth against Google Calendar, local token persistence, and re-auth when needed
- `calendar-sources`: List calendars, select/persist two or more, map colors, fetch and merge today's events
- `agenda-tui`: Hybrid NEXT + day agenda TUI with live countdowns and English UI copy
- `meeting-alerts`: In-app warning 5 minutes before each meeting while the TUI is open
- `meeting-links`: Extract join URLs and support open-in-browser and copy-to-clipboard

### Modified Capabilities

- (none — greenfield project)

## Impact

- New Go module and CLI entrypoint (project is currently empty aside from OpenSpec scaffolding)
- Dependencies: Google Calendar API client, OAuth2, Bubble Tea / Lip Gloss, macOS helpers for open/clipboard (and optional system toast later)
- Requires a Google Cloud OAuth desktop client with Calendar API enabled (user setup)
- No server, daemon, or launchd component in this change
