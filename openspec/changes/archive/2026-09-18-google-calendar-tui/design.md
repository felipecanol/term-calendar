# Design

## Context

Greenfield repo (`term_calendar`) with OpenSpec only—no application code yet. Target platform for MVP is macOS. See `proposal.md` for product motivation and agreed MVP scope (TUI-only lifetime, hybrid day view, multi-calendar colors, T-5m in-app alerts, open/copy links, English UI and comments).

## Goals / Non-Goals

**Goals:**
- Ship a single Go binary TUI that authenticates to Google Calendar, merges ≥2 calendars for today, and stays useful while left open
- Clear module boundaries so auth, Google I/O, and UI stay testable
- Sensible local config layout for tokens and calendar selection

**Non-Goals:**
- Background daemon / launchd / alerts when the app is closed
- Creating, editing, or deleting events
- Week/month views or multi-day navigation in MVP
- macOS Notification Center toasts (optional follow-up; in-app alert is enough for MVP)
- Cross-platform packaging beyond “runs on the developer’s Mac”
- Multi-account Google support

## Decisions

### 1. Language and TUI stack: Go + Bubble Tea + Lip Gloss
- **Choice:** Go module with Bubble Tea for the event loop/model and Lip Gloss for styling (calendar colors, NEXT emphasis).
- **Why:** Matches the agreed “single binary” preference; Bubble Tea fits a long-lived process with tickers (countdown + poll).
- **Alternatives:** Python/Textual (faster Google SDK path, weaker distribution); TypeScript/Ink (Node runtime).

### 2. Google API access: official Go client + OAuth2 installed-app flow
- **Choice:** `google.golang.org/api/calendar/v3` with OAuth2 desktop client; loopback redirect for consent; scopes limited to Calendar read (`calendar.readonly` unless write is later required—MVP is read-only).
- **Why:** Read-only is enough for view/alert/link; least privilege.
- **Alternatives:** Service account (wrong for personal user calendars); full `calendar` scope (unnecessary for MVP).

### 3. Config and secrets on disk
- **Choice:** Store under `~/.config/term_calendar/` (XDG-style on macOS):
  - `credentials.json` — OAuth client secrets file path or contents supplied by the user (from Google Cloud Console); document that the user must create a Desktop OAuth client
  - `token.json` — user tokens after consent
  - `config.json` — selected calendar IDs and any UI prefs (refresh interval)
- **Why:** Keeps secrets out of the git working tree; standard CLI pattern.
- **Alternatives:** Keychain-only storage (nicer security, more setup); project-local `.env` (easy to commit by mistake).

### 4. Process model: one process, two timers
```
+---------------------------+
| Bubble Tea program        |
|  - UI model (agenda)      |
|  - tick ~1s: countdowns   |
|  - tick ~N min: API sync  |
|  - alert checker on tick  |
+-------------+-------------+
              |
              v
     +--------+--------+
     | Google Calendar |
     | (selected IDs)  |
     +-----------------+
```
- **Choice:** Local clock ticks update countdowns/statuses/alerts; separate slower poll refreshes events from Google; manual `r` refresh.
- **Why:** Avoids hammering the API while keeping countdowns smooth.
- **Default poll:** 5 minutes (configurable later); countdown tick: 1 second.

### 5. Calendar selection UX
- **Choice:** First-run (or missing config) full-screen multi-select of calendars; require ≥2; persist IDs. No in-agenda live toggles in MVP (re-run setup via a flag or key later if needed—MVP can use `--setup` / delete config).
- **Why:** Matches “setup once” preference from exploration.
- **Color:** Map Google calendar `backgroundColor` / colorId to the nearest Lip Gloss/ANSI color; fall back to a small palette if mapping fails.

### 6. Join URL resolution order
1. `conferenceData.entryPoints` (video)
2. `hangoutLink`
3. First plausible `https://` meeting URL in `location`, then `description` (Meet/Zoom/Teams patterns)
- **Why:** Covers Meet-native and pasted third-party links without brittle parsing of every vendor.

### 7. Open / copy on macOS
- **Choice:** `open <url>` for browser; `pbcopy` for clipboard (via `os/exec`), with keybindings `o` and `c`.
- **Why:** Zero extra dependencies; good enough for personal MVP.

### 8. Alert semantics
- **Choice:** When `now` crosses into the window `[start-5m, start)` for an event instance not yet alerted this session, show an in-app banner/beep and mark that instance alerted. No catch-up if the app starts after the window.
- **Why:** Simple, predictable; matches “only while open.”

### 9. Module layout (initial)
```
cmd/term_calendar/main.go
internal/auth/
internal/calendar/   # list, fetch, merge, link extract
internal/config/
internal/ui/         # bubbletea models/views
```
English comments and UI strings throughout.

## Risks / Trade-offs

- **[Risk] Google Cloud OAuth setup friction** → Mitigate with clear README steps (enable Calendar API, Desktop client, download credentials to config path).
- **[Risk] OAuth client secret in `credentials.json` is not truly secret for desktop apps** → Accept Google’s installed-app model; never commit user tokens; document threat model briefly.
- **[Risk] Terminal color fidelity vs Google’s hex colors** → Approximate to ANSI; optional later tweak in config.
- **[Risk] API quota / rate limits if poll too aggressive** → Default 5m poll + manual refresh; backoff on errors.
- **[Risk] All-day events clutter the list** → Include them with a clear “all day” label; no countdown-to-start in the same sense as timed events (show date-bound status).
- **[Trade-off] Read-only scope** → Cannot RSVP or edit from the TUI (out of scope).

## Migration Plan

N/A for greenfield. Adoption path: install Go toolchain → place Google OAuth desktop credentials → `go run` / build → first-run auth + calendar pick.

## Open Questions

- Exact default keybindings beyond `q` quit, `r` refresh, `o` open, `c` copy (arrow navigation assumed)—finalize during implementation.
- Whether `--setup` vs a TUI key to re-open calendar picker is enough for MVP (prefer `--setup` flag first).
