package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"term_calendar/internal/calendar"
)

func TestStatusUpdatesOnTick(t *testing.T) {
	start := time.Now().Add(2 * time.Minute)
	ev := calendar.Event{
		ID:      "e1",
		Summary: "Soon",
		Start:   start,
		End:     start.Add(30 * time.Minute),
		Color:   "#4986e7",
	}
	m := NewAgenda([]calendar.Event{ev}, nil, time.Hour)
	before := calendar.StatusFor(ev, m.now)

	m2, cmd := m.Update(tickMsg(start.Add(-90 * time.Second)))
	am := m2.(AgendaModel)
	_ = cmd
	after := calendar.StatusFor(am.events[0], am.now)
	if before == after && am.now.Equal(m.now) {
		t.Fatal("expected clock to advance on tick")
	}
	if after == "" {
		t.Fatal("expected status string")
	}
}

func TestAlertOncePerSession(t *testing.T) {
	start := time.Now().Add(4 * time.Minute)
	ev := calendar.Event{
		ID:      "alert-1",
		Summary: "Standup",
		Start:   start,
		End:     start.Add(time.Hour),
	}
	m := NewAgenda([]calendar.Event{ev}, nil, time.Hour)
	m.now = start.Add(-4 * time.Minute)
	m.checkAlerts()
	if m.alertBanner == "" {
		t.Fatal("expected alert banner")
	}
	if !m.alerted["alert-1"] {
		t.Fatal("expected alerted mark")
	}
	banner := m.alertBanner
	m.checkAlerts()
	if len(m.alerted) != 1 {
		t.Fatalf("alerted count = %d", len(m.alerted))
	}
	if m.alertBanner != banner {
		t.Fatal("banner should remain without re-trigger side effects")
	}
}

func TestQuitKey(t *testing.T) {
	m := NewAgenda(nil, nil, time.Hour)
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	am := m2.(AgendaModel)
	if !am.quitting {
		t.Fatal("expected quitting")
	}
	if cmd == nil {
		t.Fatal("expected Quit cmd")
	}
}

func TestNarrowEventLayoutSeparatesFields(t *testing.T) {
	start := time.Date(2026, 9, 18, 14, 0, 0, 0, time.Local)
	ev := calendar.Event{
		Summary: "Platform Sync - Long Meeting Title",
		Start:   start,
		End:     start.Add(time.Hour),
		Color:   "#4986e7",
		JoinURL: "https://meet.google.com/abc-defg-hij",
	}
	m := NewAgenda([]calendar.Event{ev, {
		Summary: "Another",
		Start:   start.Add(2 * time.Hour),
		End:     start.Add(3 * time.Hour),
		Color:   "#f83a22",
	}}, nil, time.Hour)
	m.width = 32
	m.tab = tabToday
	m.now = start.Add(-30 * time.Minute)
	view := m.View()
	if !strings.Contains(view, "14:00-15:00") {
		t.Fatalf("missing time in view:\n%s", view)
	}
	if !strings.Contains(view, "─") {
		t.Fatalf("expected divider between events:\n%s", view)
	}
}

func TestTabSwitchShowsOnePane(t *testing.T) {
	start := time.Date(2026, 9, 18, 14, 0, 0, 0, time.Local)
	events := []calendar.Event{
		{Summary: "Past", Start: start.Add(-3 * time.Hour), End: start.Add(-2 * time.Hour), Color: "#4986e7"},
		{Summary: "Next Meet", Start: start, End: start.Add(time.Hour), Color: "#4986e7"},
	}
	m := NewAgenda(events, nil, time.Hour)
	m.width = 40
	m.now = start.Add(-30 * time.Minute)

	if m.tab != tabToday {
		t.Fatal("expected default TODAY tab")
	}
	view := m.View()
	if !strings.Contains(view, "Past") || !strings.Contains(view, "Next Meet") {
		t.Fatalf("TODAY tab should list all events:\n%s", view)
	}

	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = m2.(AgendaModel)
	if m.tab != tabNext {
		t.Fatal("expected NEXT tab after tab key")
	}
	view = m.View()
	if !strings.Contains(view, "Next Meet") {
		t.Fatalf("NEXT tab missing event:\n%s", view)
	}
	if strings.Contains(view, "Past") {
		t.Fatalf("NEXT tab should not list past events:\n%s", view)
	}
	// Tabs render TODAY left, NEXT right.
	todayPos := strings.Index(view, "TODAY")
	nextPos := strings.Index(view, "NEXT")
	if todayPos < 0 || nextPos < 0 || todayPos > nextPos {
		t.Fatalf("expected TODAY left of NEXT in tabs:\n%s", view)
	}
}

func TestTodayTabShowsNowMarker(t *testing.T) {
	base := time.Date(2026, 9, 18, 12, 0, 0, 0, time.Local)
	events := []calendar.Event{
		{Summary: "Past", Start: base.Add(-3 * time.Hour), End: base.Add(-2 * time.Hour), Color: "#4986e7"},
		{Summary: "Future", Start: base.Add(2 * time.Hour), End: base.Add(3 * time.Hour), Color: "#f83a22"},
	}
	m := NewAgenda(events, nil, time.Hour)
	m.width = 36
	m.tab = tabToday
	m.now = base
	view := m.View()
	if !strings.Contains(view, "NOW") || !strings.Contains(view, "12:00") {
		t.Fatalf("TODAY missing NOW marker:\n%s", view)
	}
	if !strings.Contains(view, "Past") || !strings.Contains(view, "Future") {
		t.Fatalf("TODAY missing events:\n%s", view)
	}
}

func TestNextTabHidesNowMarker(t *testing.T) {
	base := time.Date(2026, 9, 18, 12, 0, 0, 0, time.Local)
	events := []calendar.Event{
		{Summary: "Past", Start: base.Add(-3 * time.Hour), End: base.Add(-2 * time.Hour), Color: "#4986e7"},
		{Summary: "Future Meet", Start: base.Add(2 * time.Hour), End: base.Add(3 * time.Hour), Color: "#f83a22"},
	}
	m := NewAgenda(events, nil, time.Hour)
	m.width = 36
	m.tab = tabNext
	m.now = base
	m.focusNext()
	view := m.View()
	if strings.Contains(view, "NOW") {
		t.Fatalf("NEXT should not show NOW marker:\n%s", view)
	}
	if !strings.Contains(view, "Future Meet") {
		t.Fatalf("NEXT missing upcoming event:\n%s", view)
	}
}

func TestNowMarkerFollowsTick(t *testing.T) {
	base := time.Date(2026, 9, 18, 12, 0, 0, 0, time.Local)
	events := []calendar.Event{
		{Summary: "Past", Start: base.Add(-3 * time.Hour), End: base.Add(-2 * time.Hour)},
		{Summary: "Future", Start: base.Add(3 * time.Hour), End: base.Add(4 * time.Hour)},
	}
	m := NewAgenda(events, nil, time.Hour)
	m.width = 36
	m.tab = tabToday
	m.now = base
	if !strings.Contains(m.View(), "12:00") {
		t.Fatalf("expected 12:00 in view:\n%s", m.View())
	}
	m2, _ := m.Update(tickMsg(base.Add(90 * time.Second)))
	m = m2.(AgendaModel)
	if m.now.Format("15:04") != "12:01" {
		t.Fatalf("now = %s", m.now.Format("15:04:05"))
	}
	if !strings.Contains(m.View(), "12:01") || !strings.Contains(m.View(), "NOW") {
		t.Fatalf("expected marker to follow tick:\n%s", m.View())
	}
}

func TestSetupRequiresTwo(t *testing.T) {
	cals := []calendar.CalendarMeta{
		{ID: "a", Summary: "A", Color: "#f00"},
		{ID: "b", Summary: "B", Color: "#0f0"},
	}
	m := NewSetup(cals)
	m.selected[0] = true
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	sm := m2.(SetupModel)
	if sm.done || sm.err == "" {
		t.Fatalf("expected error requiring two calendars, got done=%v err=%q", sm.done, sm.err)
	}
	sm.selected[1] = true
	m3, _ := sm.Update(tea.KeyMsg{Type: tea.KeyEnter})
	sm = m3.(SetupModel)
	if !sm.done || len(sm.resultIDs) != 2 {
		t.Fatalf("expected success with 2 ids, got %+v", sm)
	}
}
