# Design

## Context

See `proposal.md` for motivation. The agenda TUI already keeps `m.now` on a 1s Bubble Tea tick and renders TODAY as a chronological list with per-event status (`internal/ui/agenda.go`, `calendar.StatusFor`). Tabs already isolate TODAY vs NEXT.

## Goals / Non-Goals

**Goals:**
- Insert a vivid NOW marker into the TODAY list based on `now` vs event start/end
- Pure placement logic that is unit-testable without Google
- Reuse the existing tick; no new poll interval

**Non-Goals:**
- Pixel-accurate time-proportional spacing (not a minute grid)
- NOW marker on NEXT tab
- Auto-scrolling the list to keep NOW in view (nice-to-have later)
- Changing alert or link behavior

## Decisions

### 1. Placement model: insert index + in-progress anchor
- Walk the sorted event list once:
  - If `now` is inside `[start, end)` of an event → **anchor** mode: render marker immediately before (or visually attached above) that event block
  - Else find the first event with `start > now` → insert marker **before** that index (gap / before-first)
  - If none → insert **after** the last event (after-last)
- Empty list: omit marker (simplest; matches “may omit” in spec)
- **Alternatives:** always gap-only (weaker during meetings); full minute grid (too heavy for narrow panes)

### 2. Rendering
- New `renderNowMarker(w, now)` using Lip Gloss with a vivid red/coral foreground (and optional bold), English text like `── 15:04 NOW ──` truncated/fitted to width
- `renderTodayTab` interleaves marker with event blocks; keep existing event dividers, but avoid double-separators looking noisy (skip hairline immediately adjacent to the NOW line if needed)

### 3. Logic location
- Prefer a small pure function in `internal/ui` or `internal/calendar` e.g. `NowMarkerIndex(events, now) (index int, anchored bool)` returning the event index to place the marker before, plus whether that index is an in-progress anchor
- Keeps View thin and tests fast

### 4. Cursor / selection
- NOW marker is not a selectable row; `j`/`k` continue to move only among events
- Open/copy unchanged

## Risks / Trade-offs

- **[Risk] Overlapping concurrent events** → Anchor to the first in-progress in sorted order; document as acceptable MVP
- **[Risk] All-day events** → Treat all-day as spanning the local day for “in progress” if `now` is that day; or skip anchoring into all-day and only use timed events for placement—**prefer**: all-day does not capture the NOW anchor (timed events only for in-progress); gaps still consider timed bounds. All-day rows still list above/below by sort order.
- **[Trade-off] Not proportional to minutes** → Marker jumps between events rather than sliding inside a block; clear enough for a list UI

## Migration Plan

N/A — UI-only additive behavior on rebuild.

## Open Questions

- Exact ANSI/Lip Gloss color token (default red `196` / `#ea4335`-like) — finalize during implementation.
