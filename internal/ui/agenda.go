// Package ui implements the Bubble Tea terminal interface.
package ui

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"term_calendar/internal/calendar"
	"term_calendar/internal/config"
)

const tickInterval = time.Second

type agendaTab int

const (
	tabToday agendaTab = iota
	tabNext
)

type tickMsg time.Time
type pollMsg struct{}
type eventsMsg struct {
	events []calendar.Event
	err    error
}
type statusMsg string

// RefreshFunc loads today's events.
type RefreshFunc func() ([]calendar.Event, error)

// AgendaModel is the main day agenda TUI.
type AgendaModel struct {
	events      []calendar.Event
	cursor      int
	tab         agendaTab
	now         time.Time
	width       int
	height      int
	status      string
	alertBanner string
	alerted     map[string]bool
	refresh     RefreshFunc
	pollEvery   time.Duration
	err         error
	quitting    bool
}

// NewAgenda creates the agenda model.
func NewAgenda(events []calendar.Event, refresh RefreshFunc, pollEvery time.Duration) AgendaModel {
	if pollEvery <= 0 {
		pollEvery = config.DefaultPollInterval
	}
	m := AgendaModel{
		events:    events,
		tab:       tabToday,
		now:       time.Now(),
		refresh:   refresh,
		pollEvery: pollEvery,
		alerted:   make(map[string]bool),
		width:     40,
	}
	return m
}

func (m AgendaModel) Init() tea.Cmd {
	return tea.Batch(tickCmd(), pollCmd(0))
}

func tickCmd() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func pollCmd(after time.Duration) tea.Cmd {
	if after <= 0 {
		return func() tea.Msg { return pollMsg{} }
	}
	return tea.Tick(after, func(time.Time) tea.Msg { return pollMsg{} })
}

func (m AgendaModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		m.now = time.Time(msg)
		m.checkAlerts()
		return m, tickCmd()

	case pollMsg:
		return m, tea.Batch(m.doRefresh(), pollCmd(m.pollEvery))

	case eventsMsg:
		if msg.err != nil {
			m.err = msg.err
			m.status = fmt.Sprintf("Refresh failed: %v", msg.err)
		} else {
			m.err = nil
			m.events = msg.events
			m.status = fmt.Sprintf("Refreshed %s", m.now.Format("15:04:05"))
			if m.cursor >= len(m.events) && len(m.events) > 0 {
				m.cursor = len(m.events) - 1
			}
			if len(m.events) == 0 {
				m.cursor = 0
			}
			if m.tab == tabNext {
				m.focusNext()
			}
		}
		return m, nil

	case statusMsg:
		m.status = string(msg)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "tab", "right", "l", "2":
			m.setTab(tabNext)
		case "shift+tab", "left", "h", "1":
			m.setTab(tabToday)
		case "up", "k":
			if m.tab == tabToday && m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.tab == tabToday && m.cursor < len(m.events)-1 {
				m.cursor++
			}
		case "r":
			m.status = "Refreshing..."
			return m, m.doRefresh()
		case "o":
			return m, m.openLink()
		case "c":
			return m, m.copyLink()
		}
	}
	return m, nil
}

func (m *AgendaModel) setTab(tab agendaTab) {
	m.tab = tab
	if tab == tabNext {
		m.focusNext()
	}
}

func (m *AgendaModel) focusNext() {
	if idx := calendar.NextEventIndex(m.events, m.now); idx >= 0 {
		m.cursor = idx
	}
}

func (m *AgendaModel) checkAlerts() {
	for i, ev := range m.events {
		if !calendar.InAlertWindow(ev, m.now) {
			continue
		}
		key := ev.ID
		if key == "" {
			key = fmt.Sprintf("%s|%s", ev.CalendarID, ev.Start.Format(time.RFC3339))
		}
		if m.alerted[key] {
			continue
		}
		m.alerted[key] = true
		m.alertBanner = fmt.Sprintf("Starting in 5 min: %s", ev.Summary)
		m.tab = tabNext
		m.cursor = i
		fmt.Print("\a") // terminal bell
	}
}

func (m AgendaModel) doRefresh() tea.Cmd {
	refresh := m.refresh
	return func() tea.Msg {
		if refresh == nil {
			return eventsMsg{events: m.events}
		}
		evs, err := refresh()
		return eventsMsg{events: evs, err: err}
	}
}

func (m AgendaModel) selected() (calendar.Event, bool) {
	if len(m.events) == 0 || m.cursor < 0 || m.cursor >= len(m.events) {
		return calendar.Event{}, false
	}
	return m.events[m.cursor], true
}

func (m AgendaModel) openLink() tea.Cmd {
	ev, ok := m.selected()
	if !ok || ev.JoinURL == "" {
		return func() tea.Msg { return statusMsg("No join link available for this meeting") }
	}
	url := ev.JoinURL
	return func() tea.Msg {
		if err := exec.Command("open", url).Start(); err != nil {
			return statusMsg(fmt.Sprintf("Failed to open link: %v", err))
		}
		return statusMsg("Opened join link in browser")
	}
}

func (m AgendaModel) copyLink() tea.Cmd {
	ev, ok := m.selected()
	if !ok || ev.JoinURL == "" {
		return func() tea.Msg { return statusMsg("No join link available for this meeting") }
	}
	url := ev.JoinURL
	return func() tea.Msg {
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(url)
		if err := cmd.Run(); err != nil {
			return statusMsg(fmt.Sprintf("Failed to copy link: %v", err))
		}
		return statusMsg("Copied join link to clipboard")
	}
}

func (m AgendaModel) contentWidth() int {
	w := m.width
	if w <= 0 {
		w = 40
	}
	if w < 20 {
		w = 20
	}
	return w
}

func (m AgendaModel) narrow() bool {
	return m.contentWidth() < 56
}

func (m AgendaModel) View() string {
	if m.quitting {
		return ""
	}

	w := m.contentWidth()
	var b strings.Builder

	b.WriteString(m.renderHeader(w))
	b.WriteString("\n")

	if m.alertBanner != "" {
		b.WriteString(alertStyle().Width(w).Render(wrapPlain("! "+m.alertBanner, w)))
		b.WriteString("\n\n")
	}

	b.WriteString(m.renderTabs(w))
	b.WriteString("\n\n")

	switch m.tab {
	case tabNext:
		b.WriteString(m.renderNextTab(w))
	default:
		b.WriteString(m.renderTodayTab(w))
	}

	b.WriteString("\n")
	b.WriteString(m.renderHelp(w))
	if m.status != "" {
		b.WriteString("\n")
		b.WriteString(mutedStyle().Render(truncate(m.status, w)))
	}
	return b.String()
}

func (m AgendaModel) renderTabs(w int) string {
	active := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("69")).Padding(0, 1)
	inactive := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Padding(0, 1)

	var today, next string
	if m.tab == tabToday {
		today = active.Render("TODAY")
		next = inactive.Render("NEXT")
	} else {
		today = inactive.Render("TODAY")
		next = active.Render("NEXT")
	}
	row := today + " " + next
	underline := mutedStyle().Faint(true).Render(strings.Repeat("─", min(w, max(lipgloss.Width(row), 16))))
	return row + "\n" + underline
}

func (m AgendaModel) renderNextTab(w int) string {
	nextIdx := calendar.NextEventIndex(m.events, m.now)
	if nextIdx < 0 {
		return mutedStyle().Render(truncate("No upcoming meetings today", w)) + "\n"
	}
	return m.renderEventBlock(m.events[nextIdx], true, true, w)
}

func (m AgendaModel) renderTodayTab(w int) string {
	if len(m.events) == 0 {
		return mutedStyle().Render(truncate("No events today", w)) + "\n"
	}

	place := PlaceNowMarker(m.events, m.now)
	var b strings.Builder
	for i, ev := range m.events {
		if !place.Omit && place.BeforeIndex == i {
			b.WriteString(renderNowMarker(w, m.now))
		}
		b.WriteString(m.renderEventBlock(ev, false, i == m.cursor, w))
		if i < len(m.events)-1 {
			// Skip hairline when the NOW marker is the next visual separator.
			if !place.Omit && place.BeforeIndex == i+1 {
				continue
			}
			b.WriteString(divider(w))
		}
	}
	if !place.Omit && place.BeforeIndex == len(m.events) {
		b.WriteString(renderNowMarker(w, m.now))
	}
	return b.String()
}

func renderNowMarker(w int, now time.Time) string {
	label := " " + now.Format("15:04") + " NOW "
	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196")) // vivid red
	if w < 8 {
		return style.Render(truncate(label, w)) + "\n"
	}
	inner := w
	if inner > 48 {
		inner = 48
	}
	side := (inner - lipgloss.Width(label)) / 2
	if side < 1 {
		return style.Render(truncate(strings.TrimSpace(label), w)) + "\n"
	}
	line := strings.Repeat("═", side) + label + strings.Repeat("═", inner-side-lipgloss.Width(label))
	return style.Render(truncate(line, w)) + "\n"
}

func (m AgendaModel) renderHeader(w int) string {
	title := lipgloss.NewStyle().Bold(true).Render("Calendar")
	if m.narrow() {
		date := m.now.Format("Mon 15:04")
		return title + "\n\n" + mutedStyle().Render(truncate(date, w)) + "\n"
	}
	date := m.now.Format("Mon 02 Jan 2006 15:04")
	line := title + "  " + mutedStyle().Render(date)
	if lipgloss.Width(line) <= w {
		return line
	}
	return title + "\n" + mutedStyle().Render(truncate(date, w))
}

func (m AgendaModel) renderHelp(w int) string {
	help := "tab switch  j/k nav  r refresh  o open  c copy  q quit"
	if !m.narrow() {
		help = "tab/1/2 switch tabs  ↑/↓ navigate  r refresh  o open  c copy  q quit"
	}
	return mutedStyle().Render(wrapPlain(help, w))
}

func (m AgendaModel) renderEventBlock(ev calendar.Event, detailed, selected bool, w int) string {
	color := colorFromHex(ev.Color)
	bar := lipgloss.NewStyle().Foreground(color).Bold(true).Render("┃")
	innerW := w - 2
	if innerW < 12 {
		innerW = 12
	}

	timePart := formatTimeRange(ev)
	status := calendar.StatusFor(ev, m.now)
	summary := ev.Summary

	var body strings.Builder
	if m.narrow() || lipgloss.Width(timePart+"  "+summary+"  "+status) > innerW {
		body.WriteString(mutedStyle().Render(truncate(timePart, innerW)))
		body.WriteString("\n")
		titleStyle := lipgloss.NewStyle().Foreground(color)
		if selected {
			titleStyle = titleStyle.Bold(true)
		}
		body.WriteString(titleStyle.Render(truncate(summary, innerW)))
		body.WriteString("\n")
		body.WriteString(mutedStyle().Render(truncate(status, innerW)))
	} else {
		titleStyle := lipgloss.NewStyle().Foreground(color)
		if selected {
			titleStyle = titleStyle.Bold(true)
		}
		line := mutedStyle().Render(timePart) + "  " + titleStyle.Render(summary)
		pad := innerW - lipgloss.Width(timePart+"  "+summary+"  "+status)
		if pad < 1 {
			pad = 1
		}
		line += strings.Repeat(" ", pad) + mutedStyle().Render(status)
		body.WriteString(line)
	}

	showLink := detailed || selected
	if showLink {
		body.WriteString("\n")
		link := ev.JoinURL
		if link == "" {
			link = "No join link"
		}
		body.WriteString(mutedStyle().Render(truncate(link, innerW)))
	}

	if selected {
		marker := lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Bold(true).Render("›")
		return joinPrefixed(marker, body.String()) + "\n"
	}
	return joinPrefixed(bar, body.String()) + "\n"
}

func joinPrefixed(prefix, body string) string {
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	for i, line := range lines {
		lines[i] = prefix + " " + line
	}
	return strings.Join(lines, "\n")
}

func divider(w int) string {
	if w < 8 {
		return "\n"
	}
	line := strings.Repeat("─", min(w, 48))
	return mutedStyle().Faint(true).Render(line) + "\n"
}

func formatTimeRange(ev calendar.Event) string {
	if ev.AllDay {
		return "all-day"
	}
	return fmt.Sprintf("%s-%s", ev.Start.Format("15:04"), ev.End.Format("15:04"))
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(s)
	return string(runes[:width-1]) + "…"
}

func wrapPlain(s string, width int) string {
	if width <= 0 || lipgloss.Width(s) <= width {
		return s
	}
	var lines []string
	words := strings.Fields(s)
	var cur string
	for _, word := range words {
		candidate := word
		if cur != "" {
			candidate = cur + " " + word
		}
		if lipgloss.Width(candidate) <= width {
			cur = candidate
			continue
		}
		if cur != "" {
			lines = append(lines, cur)
		}
		if lipgloss.Width(word) > width {
			lines = append(lines, truncate(word, width))
			cur = ""
		} else {
			cur = word
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return strings.Join(lines, "\n")
}

func mutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
}

func alertStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196")).Background(lipgloss.Color("230"))
}

func colorFromHex(hex string) lipgloss.Color {
	hex = strings.TrimSpace(hex)
	if hex == "" {
		return lipgloss.Color("15")
	}
	if !strings.HasPrefix(hex, "#") {
		palette := map[string]string{
			"1": "#ac725e", "2": "#d06b64", "3": "#f83a22", "4": "#fa573c",
			"5": "#ff7537", "6": "#ffad46", "7": "#42d729", "8": "#7bd148",
			"9": "#b3dc6c", "10": "#fbe983", "11": "#fad165", "12": "#92e1c0",
			"13": "#9fe1e7", "14": "#9fc6e7", "15": "#4986e7", "16": "#9a9cff",
			"17": "#b99aff", "18": "#c2c2c2", "19": "#cabdbf", "20": "#cca6ac",
			"21": "#f691b2", "22": "#cd74e6", "23": "#a47ae2", "24": "#9a9a9a",
		}
		if c, ok := palette[hex]; ok {
			return lipgloss.Color(c)
		}
		return lipgloss.Color("12")
	}
	return lipgloss.Color(hex)
}

// RunAgenda starts the agenda TUI and blocks until quit.
func RunAgenda(m AgendaModel) error {
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
