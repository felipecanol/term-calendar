package calendar

import (
	"testing"
	"time"

	gcal "google.golang.org/api/calendar/v3"
)

func TestMergeByStart(t *testing.T) {
	t1 := time.Date(2026, 9, 18, 9, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 9, 18, 11, 0, 0, 0, time.UTC)
	in := []Event{
		{Summary: "B", Start: t2},
		{Summary: "A", Start: t1},
	}
	out := MergeByStart(in)
	if out[0].Summary != "A" || out[1].Summary != "B" {
		t.Fatalf("order = %+v", out)
	}
}

func TestExtractJoinURLConferenceData(t *testing.T) {
	item := &gcal.Event{
		ConferenceData: &gcal.ConferenceData{
			EntryPoints: []*gcal.EntryPoint{
				{EntryPointType: "video", Uri: "https://meet.google.com/abc-defg-hij"},
			},
		},
	}
	if got := ExtractJoinURL(item); got != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractJoinURLHangoutLink(t *testing.T) {
	item := &gcal.Event{HangoutLink: "https://meet.google.com/zzz"}
	if got := ExtractJoinURL(item); got != "https://meet.google.com/zzz" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractJoinURLFromLocation(t *testing.T) {
	item := &gcal.Event{Location: "Join at https://zoom.us/j/123456 please"}
	if got := ExtractJoinURL(item); got != "https://zoom.us/j/123456" {
		t.Fatalf("got %q", got)
	}
}

func TestExtractJoinURLNone(t *testing.T) {
	if got := ExtractJoinURL(&gcal.Event{Summary: "Offline"}); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestStatusFor(t *testing.T) {
	start := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	ev := Event{Start: start, End: end}

	if s := StatusFor(ev, start.Add(-11*time.Minute)); s != "in 11m" {
		t.Fatalf("upcoming: %q", s)
	}
	if s := StatusFor(ev, start.Add(10*time.Minute)); !contains(s, "in progress") {
		t.Fatalf("in progress: %q", s)
	}
	if s := StatusFor(ev, end.Add(time.Minute)); s != "ended" {
		t.Fatalf("ended: %q", s)
	}
}

func TestInAlertWindow(t *testing.T) {
	start := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	ev := Event{Start: start, End: start.Add(time.Hour)}
	if InAlertWindow(ev, start.Add(-6*time.Minute)) {
		t.Fatal("6m before should be outside window")
	}
	if !InAlertWindow(ev, start.Add(-5*time.Minute)) {
		t.Fatal("5m before should be inside window")
	}
	if InAlertWindow(ev, start) {
		t.Fatal("at start should be outside window")
	}
}

func TestNextEventIndex(t *testing.T) {
	now := time.Date(2026, 9, 18, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{Summary: "past", Start: now.Add(-2 * time.Hour), End: now.Add(-time.Hour)},
		{Summary: "next", Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)},
		{Summary: "later", Start: now.Add(3 * time.Hour), End: now.Add(4 * time.Hour)},
	}
	if i := NextEventIndex(events, now); i != 1 {
		t.Fatalf("index = %d", i)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (len(s) > 0 && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()))
}
