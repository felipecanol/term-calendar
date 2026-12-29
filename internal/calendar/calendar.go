// Package calendar fetches and merges Google Calendar events for the agenda.
package calendar

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// CalendarMeta describes a calendar available to the signed-in user.
type CalendarMeta struct {
	ID      string
	Summary string
	Color   string // hex background color when available
	Primary bool
}

// Event is a normalized calendar event for the TUI.
type Event struct {
	ID           string
	CalendarID   string
	CalendarName string
	Color        string
	Summary      string
	Start        time.Time
	End          time.Time
	AllDay       bool
	JoinURL      string
}

// Service wraps the Google Calendar API.
type Service struct {
	svc *gcal.Service
}

// NewService builds a Calendar API client from an authenticated HTTP client.
func NewService(ctx context.Context, hc *http.Client) (*Service, error) {
	svc, err := gcal.NewService(ctx, option.WithHTTPClient(hc))
	if err != nil {
		return nil, fmt.Errorf("create calendar service: %w", err)
	}
	return &Service{svc: svc}, nil
}

// ListCalendars returns calendars the user can read.
func (s *Service) ListCalendars(ctx context.Context) ([]CalendarMeta, error) {
	var out []CalendarMeta
	err := s.svc.CalendarList.List().Context(ctx).Pages(ctx, func(page *gcal.CalendarList) error {
		for _, item := range page.Items {
			if item == nil {
				continue
			}
			color := item.BackgroundColor
			if color == "" {
				color = item.ColorId
			}
			out = append(out, CalendarMeta{
				ID:      item.Id,
				Summary: item.Summary,
				Color:   color,
				Primary: item.Primary,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list calendars: %w", err)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		return strings.ToLower(out[i].Summary) < strings.ToLower(out[j].Summary)
	})
	return out, nil
}

// FetchToday loads today's events from the given calendars and merges them by start time.
func (s *Service) FetchToday(ctx context.Context, calendars []CalendarMeta, now time.Time) ([]Event, error) {
	loc := now.Location()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	dayEnd := dayStart.Add(24 * time.Hour)

	byID := make(map[string]CalendarMeta, len(calendars))
	for _, c := range calendars {
		byID[c.ID] = c
	}

	var all []Event
	for _, cal := range calendars {
		events, err := s.fetchRange(ctx, cal, dayStart, dayEnd)
		if err != nil {
			return nil, err
		}
		all = append(all, events...)
	}
	return MergeByStart(all), nil
}

func (s *Service) fetchRange(ctx context.Context, cal CalendarMeta, from, to time.Time) ([]Event, error) {
	call := s.svc.Events.List(cal.ID).
		Context(ctx).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(from.Format(time.RFC3339)).
		TimeMax(to.Format(time.RFC3339)).
		OrderBy("startTime")

	var out []Event
	err := call.Pages(ctx, func(page *gcal.Events) error {
		for _, item := range page.Items {
			if item == nil {
				continue
			}
			ev, ok := normalizeEvent(item, cal)
			if ok {
				out = append(out, ev)
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list events for %s: %w", cal.Summary, err)
	}
	return out, nil
}

func normalizeEvent(item *gcal.Event, cal CalendarMeta) (Event, bool) {
	start, end, allDay, ok := parseEventTimes(item)
	if !ok {
		return Event{}, false
	}
	summary := item.Summary
	if summary == "" {
		summary = "(No title)"
	}
	return Event{
		ID:           item.Id,
		CalendarID:   cal.ID,
		CalendarName: cal.Summary,
		Color:        cal.Color,
		Summary:      summary,
		Start:        start,
		End:          end,
		AllDay:       allDay,
		JoinURL:      ExtractJoinURL(item),
	}, true
}

func parseEventTimes(item *gcal.Event) (start, end time.Time, allDay bool, ok bool) {
	if item.Start == nil {
		return time.Time{}, time.Time{}, false, false
	}
	if item.Start.DateTime != "" {
		start, err := time.Parse(time.RFC3339, item.Start.DateTime)
		if err != nil {
			return time.Time{}, time.Time{}, false, false
		}
		end = start.Add(time.Hour)
		if item.End != nil && item.End.DateTime != "" {
			if e, err := time.Parse(time.RFC3339, item.End.DateTime); err == nil {
				end = e
			}
		}
		return start, end, false, true
	}
	if item.Start.Date != "" {
		start, err := time.ParseInLocation("2006-01-02", item.Start.Date, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, false, false
		}
		end = start.Add(24 * time.Hour)
		if item.End != nil && item.End.Date != "" {
			if e, err := time.ParseInLocation("2006-01-02", item.End.Date, time.Local); err == nil {
				end = e
			}
		}
		return start, end, true, true
	}
	return time.Time{}, time.Time{}, false, false
}

// MergeByStart sorts events by start time, then summary.
func MergeByStart(events []Event) []Event {
	out := append([]Event(nil), events...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].Start.Equal(out[j].Start) {
			return out[i].Start.Before(out[j].Start)
		}
		return out[i].Summary < out[j].Summary
	})
	return out
}

var meetingURLPattern = regexp.MustCompile(`(?i)https?://[^\s<>"']*(?:meet\.google\.com|zoom\.us|teams\.microsoft\.com|teams\.live\.com)[^\s<>"']*`)

// ExtractJoinURL picks a conference join URL from an API event.
func ExtractJoinURL(item *gcal.Event) string {
	if item == nil {
		return ""
	}
	if item.ConferenceData != nil {
		for _, ep := range item.ConferenceData.EntryPoints {
			if ep == nil {
				continue
			}
			if strings.EqualFold(ep.EntryPointType, "video") && ep.Uri != "" {
				return ep.Uri
			}
		}
		for _, ep := range item.ConferenceData.EntryPoints {
			if ep != nil && ep.Uri != "" {
				return ep.Uri
			}
		}
	}
	if item.HangoutLink != "" {
		return item.HangoutLink
	}
	if u := firstMeetingURL(item.Location); u != "" {
		return u
	}
	return firstMeetingURL(item.Description)
}

func firstMeetingURL(text string) string {
	if text == "" {
		return ""
	}
	m := meetingURLPattern.FindString(text)
	return strings.TrimRight(m, ".,);]")
}

// StatusFor returns an English status string for an event at time now.
func StatusFor(ev Event, now time.Time) string {
	if ev.AllDay {
		return "all day"
	}
	if now.Before(ev.Start) {
		return formatRemaining(ev.Start.Sub(now))
	}
	if now.Before(ev.End) {
		left := ev.End.Sub(now)
		return fmt.Sprintf("in progress (%s left)", formatDurationShort(left))
	}
	return "ended"
}

func formatRemaining(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return "in " + formatDurationShort(d)
}

func formatDurationShort(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%dh %dm", h, m)
	case h > 0:
		return fmt.Sprintf("%dh", h)
	case m > 0 && s > 0 && m < 5:
		return fmt.Sprintf("%dm %ds", m, s)
	case m > 0:
		return fmt.Sprintf("%dm", m)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

// NextEventIndex returns the index of the soonest not-ended timed/all-day relevant event, or -1.
func NextEventIndex(events []Event, now time.Time) int {
	best := -1
	for i, ev := range events {
		if !ev.End.After(now) {
			continue
		}
		if best < 0 {
			best = i
			continue
		}
		// Prefer in-progress or earliest upcoming by start, but keep chronological "current" focus:
		// the first not-ended in sorted list is NEXT.
		return best
	}
	return best
}

// InAlertWindow reports whether now is in [start-5m, start) for a timed event.
func InAlertWindow(ev Event, now time.Time) bool {
	if ev.AllDay {
		return false
	}
	windowStart := ev.Start.Add(-5 * time.Minute)
	return !now.Before(windowStart) && now.Before(ev.Start)
}
