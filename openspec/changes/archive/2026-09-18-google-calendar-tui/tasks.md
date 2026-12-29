# Tasks

## 1. Project scaffold

- [x] 1.1 Initialize Go module `term_calendar` with `cmd/term_calendar` and `internal/{auth,calendar,config,ui}` packages; verify `go build ./...` succeeds
- [x] 1.2 Add Bubble Tea, Lip Gloss, Google Calendar API, and OAuth2 dependencies; verify `go mod tidy` completes without errors
- [x] 1.3 Add a short README covering Google Cloud Desktop OAuth setup, Calendar API enablement, and where to place `credentials.json`; verify the documented paths match `internal/config`

## 2. Config and auth

- [x] 2.1 Implement config dir resolution under `~/.config/term_calendar/` for credentials, token, and app config; verify unit tests for path helpers
- [x] 2.2 Implement OAuth2 desktop (loopback) sign-in, token save/load, and refresh; verify first-run browser consent stores `token.json` and a second launch skips the browser when the token is valid
- [x] 2.3 Surface English errors when credentials are missing, consent is denied, or refresh fails and forces re-auth; verify each path shows a clear English message

## 3. Calendar sources

- [x] 3.1 Implement calendar list fetch from Google; verify authenticated call returns calendar id/summary/color fields used by the UI
- [x] 3.2 Implement first-run (and `--setup`) multi-select requiring ≥2 calendars and persist selection to `config.json`; verify rejecting <2 selections and successful save of ≥2
- [x] 3.3 Implement fetch of today's events for all selected calendars, merge by start time, and map calendar colors; verify unit tests for merge ordering and join-URL extraction helpers
- [x] 3.4 Implement periodic poll (default 5m) and force-refresh API used by the TUI; verify a refresh updates the in-memory event list

## 4. Agenda TUI

- [x] 4.1 Build Bubble Tea model/view for hybrid NEXT + today's list with English labels and keybinding hints (`q` quit, arrows navigate, `r` refresh); verify manual run shows the layout with fixture or live data
- [x] 4.2 Implement 1s tick updating per-event remaining / in progress / ended statuses without calling Google; verify statuses change as the clock advances in a unit or bubbletea test
- [x] 4.3 Apply per-calendar colors in the list and emphasize the NEXT section; verify two calendars render with distinct colors
- [x] 4.4 Wire quit to exit the process cleanly so alerts and ticks stop; verify process exit after `q`

## 5. Meeting links

- [x] 5.1 Display join URL on NEXT / selected event when present, or an English “no link” state; verify Meet conferenceData and location/description URL cases
- [x] 5.2 Implement `o` to open join URL via macOS `open`, with English feedback when missing; verify open is invoked only when a URL exists
- [x] 5.3 Implement `c` to copy join URL via `pbcopy`, with English feedback when missing; verify clipboard contents match the URL

## 6. Meeting alerts

- [x] 6.1 On each tick, detect crossing into the 5-minute-before-start window and show an in-app English banner (optional terminal bell); verify alert fires once per event instance per session
- [x] 6.2 Ensure no alerts are scheduled outside the running process; verify documentation/tests state alerts require an open TUI
- [x] 6.3 When alerting a meeting with a join URL, keep that meeting focused or otherwise make the link immediately visible/actionable; verify alerted meeting exposes open/copy

## 7. Integration polish

- [x] 7.1 Connect main: auth → calendar setup if needed → load today → run TUI loop; verify end-to-end smoke on a real account with two calendars
- [x] 7.2 Confirm all user-visible strings and code comments are English; verify a quick grep pass on UI packages for non-English copy
