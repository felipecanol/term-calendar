package ui

import (
	"time"

	"term_calendar/internal/calendar"
)

// NowMarkerPlacement describes where to draw the NOW line in a sorted day list.
type NowMarkerPlacement struct {
	// BeforeIndex is the event index to insert the marker before.
	// When equal to len(events), the marker goes after the last event.
	BeforeIndex int
	// Anchored is true when BeforeIndex points at an in-progress timed event.
	Anchored bool
	// Omit means no marker should be shown (empty list).
	Omit bool
}

// PlaceNowMarker returns where the NOW marker belongs among sorted events.
//
// Rules:
//   - Empty list → omit.
//   - First timed event with now in [start, end) wins as an anchored placement
//     (overlapping in-progress events: first match only).
//   - All-day events never take the in-progress anchor.
//   - Otherwise insert before the first event with start > now (gap / before-first).
//   - If none, insert after the last event.
func PlaceNowMarker(events []calendar.Event, now time.Time) NowMarkerPlacement {
	if len(events) == 0 {
		return NowMarkerPlacement{Omit: true}
	}

	for i, ev := range events {
		if ev.AllDay {
			continue
		}
		if !now.Before(ev.Start) && now.Before(ev.End) {
			return NowMarkerPlacement{BeforeIndex: i, Anchored: true}
		}
	}

	for i, ev := range events {
		if ev.Start.After(now) {
			return NowMarkerPlacement{BeforeIndex: i}
		}
	}

	return NowMarkerPlacement{BeforeIndex: len(events)}
}
