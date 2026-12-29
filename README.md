# term_calendar

A terminal UI for Google Calendar on macOS. It merges today's meetings from several calendars into one agenda, with live countdowns, a 5-minute warning before each meeting, and shortcuts to open or copy join links.

## Features

- **TODAY tab**: the full day across all selected calendars, with a line marking the current time.
- **NEXT tab**: the current or next meeting, with its join link.
- **Live status**: time until each meeting starts, or time left while it is in progress.
- **Alerts**: a banner and terminal bell 5 minutes before each timed meeting.
- **Join links**: Google Meet, Zoom and Microsoft Teams links, taken from the event's conference data, location or description.

Alerts only fire while the app is running. There is no background daemon.

## Requirements

- macOS (uses `open` and `pbcopy`)
- Go 1.27.1 or later
- A Google account with at least two calendars
- A Google Cloud project with the Google Calendar API enabled

## Setup

### 1. Create Google OAuth credentials

1. Open the [Google Cloud Console](https://console.cloud.google.com/) and create or select a project.
2. Enable the **Google Calendar API**.
3. Configure the OAuth consent screen. If the app is in testing, add your Google account as a test user.
4. Create an **OAuth client ID** with application type **Desktop app**.
5. Download the JSON file.

### 2. Install the credentials

```bash
mkdir -p ~/.config/term_calendar
mv ~/Downloads/client_secret_*.json ~/.config/term_calendar/credentials.json
chmod 600 ~/.config/term_calendar/credentials.json
```

### 3. Build and run

```bash
git clone https://github.com/felipecanol/term-calendar.git
cd term-calendar
go build -o term_calendar ./cmd/term_calendar
./term_calendar
```

The first launch opens your browser for Google sign-in, then asks you to choose **at least two** calendars. To change the selection later:

```bash
./term_calendar --setup
```

## Keybindings

### Agenda

| Key | Action |
|-----|--------|
| `Tab` / `→` / `l` / `2` | Switch to NEXT |
| `Shift+Tab` / `←` / `h` / `1` | Switch to TODAY |
| `↑` / `↓` or `k` / `j` | Navigate meetings (TODAY tab) |
| `r` | Refresh from Google |
| `o` | Open join link in browser |
| `c` | Copy join link to clipboard |
| `q` / `Ctrl+C` | Quit |

### Calendar selection

| Key | Action |
|-----|--------|
| `↑` / `↓` or `k` / `j` | Move |
| `Space` / `x` | Toggle calendar |
| `Enter` | Confirm |
| `q` / `Esc` / `Ctrl+C` | Cancel |

## Configuration

Files live in `~/.config/term_calendar/`, or `$XDG_CONFIG_HOME/term_calendar/` if that variable is set:

| File | Contents |
|------|----------|
| `credentials.json` | OAuth desktop client you downloaded |
| `token.json` | Access token, created after sign-in |
| `config.json` | Selected calendars and poll interval |

Events refresh every 5 minutes by default. To change that, set `pollInterval` in `config.json` to a Go duration such as `"2m"` or `"90s"`:

```json
{
  "calendarIds": ["you@example.com", "team@group.calendar.google.com"],
  "pollInterval": "2m"
}
```

## Privacy and security

- The app requests **read-only** access to Google Calendar.
- Tokens are stored locally in `token.json`, readable only by your user.
- Never commit `credentials.json` or `token.json`. Both are in `.gitignore`.

## Troubleshooting

- **Credentials file not found**: check that `credentials.json` is in the configuration directory.
- **Credentials invalid or revoked**: the app deletes the stored token. Run it again to sign in.
- **Configured calendar was not found**: run `./term_calendar --setup` to choose calendars again.

## Development

```bash
go test ./...
go vet ./...
```

```text
cmd/term_calendar/   entry point
internal/auth/       Google OAuth sign-in and token storage
internal/calendar/   event fetching, merging and join link extraction
internal/config/     paths and user preferences
internal/ui/         agenda and calendar selection screens
openspec/            specs and change history
```

## License

[GNU Affero General Public License v3.0](LICENSE)
