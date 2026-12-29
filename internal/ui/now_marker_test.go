package ui

import (
	"testing"
	"time"

	"term_calendar/internal/calendar"
)

func TestPlaceNowMarkerEmpty(t *testing.T) {
	p := PlaceNowMarker(nil, time.Now())
	if !p.Omit {
		t.Fatalf("expected omit, got %+v", p)
	}
}

func TestPlaceNowMarkerBeforeFirst(t *testing.T) {
	now := time.Date(2026, 9, 18, 8, 0, 0, 0, time.UTC)
	events := []calendar.Event{
		{Summary: "A", Start: now.Add(2 * time.Hour), End: now.Add(3 * time.Hour)},
		{Summary: "B", Start: now.Add(4 * time.Hour), End: now.Add(5 * time.Hour)},
	}
	p := PlaceNowMarker(events, now)
	if p.Omit || p.BeforeIndex != 0 || p.Anchored {
		t.Fatalf("got %+v", p)
	}
}

func TestPlaceNowMarkerGap(t *testing.T) {
	base := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	events := []calendar.Event{
		{Summary: "past", Start: base.Add(-3 * time.Hour), End: base.Add(-2 * time.Hour)},
		{Summary: "future", Start: base.Add(2 * time.Hour), End: base.Add(3 * time.Hour)},
	}
	p := PlaceNowMarker(events, base)
	if p.Omit || p.BeforeIndex != 1 || p.Anchored {
		t.Fatalf("got %+v", p)
	}
}

func TestPlaceNowMarkerInProgressAnchored(t *testing.T) {
	start := time.Date(2026, 9, 18, 14, 0, 0, 0, time.UTC)
	events := []calendar.Event{
		{Summary: "past", Start: start.Add(-4 * time.Hour), End: start.Add(-3 * time.Hour)},
		{Summary: "live", Start: start, End: start.Add(time.Hour)},
		{Summary: "later", Start: start.Add(2 * time.Hour), End: start.Add(3 * time.Hour)},
	}
	p := PlaceNowMarker(events, start.Add(20*time.Minute))
	if p.Omit || p.BeforeIndex != 1 || !p.Anchored {
		t.Fatalf("got %+v", p)
	}
}

func TestPlaceNowMarkerAfterLast(t *testing.T) {
	base := time.Date(2026, 9, 18, 20, 0, 0, 0, time.UTC)
	events := []calendar.Event{
		{Summary: "A", Start: base.Add(-6 * time.Hour), End: base.Add(-5 * time.Hour)},
		{Summary: "B", Start: base.Add(-3 * time.Hour), End: base.Add(-2 * time.Hour)},
	}
	p := PlaceNowMarker(events, base)
	if p.Omit || p.BeforeIndex != 2 || p.Anchored {
		t.Fatalf("got %+v", p)
	}
}

func TestPlaceNowMarkerAllDayDoesNotAnchor(t *testing.T) {
	day := time.Date(2026, 9, 18, 0, 0, 0, 0, time.Local)
	now := day.Add(10 * time.Hour)
	events := []calendar.Event{
		{Summary: "Holiday", Start: day, End: day.Add(24 * time.Hour), AllDay: true},
		{Summary: "Standup", Start: day.Add(14 * time.Hour), End: day.Add(15 * time.Hour)},
	}
	p := PlaceNowMarker(events, now)
	if p.Omit || p.BeforeIndex != 1 || p.Anchored {
		t.Fatalf("expected gap before timed event, got %+v", p)
	}
}

func TestPlaceNowMarkerOverlappingPicksFirst(t *testing.T) {
	start := time.Date(2026, 9, 18, 14, 0, 0, 0, time.UTC)
	events := []calendar.Event{
		{Summary: "first", Start: start, End: start.Add(2 * time.Hour)},
		{Summary: "second", Start: start.Add(30 * time.Minute), End: start.Add(90 * time.Minute)},
	}
	p := PlaceNowMarker(events, start.Add(45*time.Minute))
	if p.BeforeIndex != 0 || !p.Anchored {
		t.Fatalf("expected first overlap, got %+v", p)
	}
}
