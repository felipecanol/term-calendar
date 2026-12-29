package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"term_calendar/internal/calendar"
)

// SetupModel is a multi-select screen for choosing calendars (≥2 required).
type SetupModel struct {
	calendars []calendar.CalendarMeta
	selected  map[int]bool
	cursor    int
	err       string
	done      bool
	canceled  bool
	resultIDs []string
}

// NewSetup creates the calendar picker.
func NewSetup(calendars []calendar.CalendarMeta) SetupModel {
	return SetupModel{
		calendars: calendars,
		selected:  make(map[int]bool),
	}
}

func (m SetupModel) Init() tea.Cmd { return nil }

func (m SetupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.canceled = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.calendars)-1 {
				m.cursor++
			}
		case " ", "x":
			m.selected[m.cursor] = !m.selected[m.cursor]
			m.err = ""
		case "enter":
			ids := m.selectedIDs()
			if len(ids) < 2 {
				m.err = "Select at least two calendars, then press Enter"
				return m, nil
			}
			m.resultIDs = ids
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m SetupModel) selectedIDs() []string {
	var ids []string
	for i, cal := range m.calendars {
		if m.selected[i] {
			ids = append(ids, cal.ID)
		}
	}
	return ids
}

func (m SetupModel) View() string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Render("Select calendars"))
	b.WriteString("\n")
	b.WriteString(mutedStyle().Render("Choose at least two calendars to merge into today's agenda."))
	b.WriteString("\n\n")

	for i, cal := range m.calendars {
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}
		mark := "[ ]"
		if m.selected[i] {
			mark = "[x]"
		}
		name := cal.Summary
		if cal.Primary {
			name += " (primary)"
		}
		line := fmt.Sprintf("%s %s %s", cursor, mark, name)
		style := lipgloss.NewStyle().Foreground(colorFromHex(cal.Color))
		if i == m.cursor {
			style = style.Bold(true)
		}
		b.WriteString(style.Render(line))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.err != "" {
		b.WriteString(alertStyle().Render(m.err))
		b.WriteString("\n")
	}
	b.WriteString(mutedStyle().Render("space toggle  enter confirm  q cancel"))
	return b.String()
}

// SelectedIDs returns calendar IDs after a successful setup.
func (m SetupModel) SelectedIDs() []string { return m.resultIDs }

// Canceled reports whether the user aborted setup.
func (m SetupModel) Canceled() bool { return m.canceled }

// RunSetup runs the calendar multi-select TUI.
func RunSetup(calendars []calendar.CalendarMeta) (SetupModel, error) {
	m := NewSetup(calendars)
	p := tea.NewProgram(m)
	final, err := p.Run()
	if err != nil {
		return m, err
	}
	out, ok := final.(SetupModel)
	if !ok {
		return m, fmt.Errorf("unexpected setup model type")
	}
	return out, nil
}
