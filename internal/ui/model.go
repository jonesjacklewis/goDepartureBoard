package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/rail"
)

// Standard terminal colours, so they suit whatever colour scheme the terminal uses.
var (
	greenStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	amberStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	redStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

type Model struct {
	loading     bool
	crs         string
	stationName string // from the API, e.g. "Rhyl"; empty until the first board arrives
	updated     time.Time
	err         error
	client      *rail.Client
	departures  []rail.Departure
	to          string
}

type boardMsg struct{ board rail.Board }
type errMsg struct{ err error }
type tickMsg time.Time

func New(client *rail.Client, crs string, to string) Model {
	return Model{client: client, crs: crs, to: to, loading: true}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.fetch(), m.tick())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case boardMsg:
		m.departures = msg.board.Departures
		if msg.board.StationName != "" {
			m.stationName = msg.board.StationName
		}
		m.err = nil
		m.loading = false
		m.updated = time.Now()
	case errMsg:
		m.err = msg.err
		m.loading = false
	case tickMsg:
		return m, tea.Batch(m.fetch(), m.tick())
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.loading = true
			return m, m.fetch()
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	var b strings.Builder

	b.WriteString("== Departures ==\n")
	if m.updated.IsZero() {
		b.WriteString("Updated at: -\n")
	} else {
		fmt.Fprintf(&b, "Updated at: %s\n", m.updated.Format("15:04:05"))
	}
	fmt.Fprintf(&b, "Station: %s\n\n", m.stationLabel())

	switch {
	case m.loading && len(m.departures) > 0:
		b.WriteString("Refreshing…\n\n")
	case m.err != nil:
		fmt.Fprintf(&b, "⚠ Couldn't get departures: %v\n\n", m.err)
	}

	switch {
	case len(m.departures) > 0:
		fmt.Fprintf(&b, "%-5s  %-25s  %-9s  %-9s  %3s\n", "Sched", "Dest", "Expct", "Pltfrm", "Rsn")
		for _, d := range m.departures {
			b.WriteString(renderRow(d) + "\n")
		}
	case m.loading:
		b.WriteString("Loading…\n")
	case m.err == nil:
		b.WriteString("No departures found\n")
	}

	return tea.NewView(b.String())
}

// stationLabel is how the station appears in the header: "Rhyl (RHL)" once
// the API has given its name, or just "RHL" before that, followed by the
// --to filter if there is one: "Rhyl (RHL) · calling at BNG".
func (m Model) stationLabel() string {
	label := strings.ToUpper(m.crs)
	if m.stationName != "" {
		label = fmt.Sprintf("%s (%s)", m.stationName, label)
	}
	if m.to != "" {
		label += " · calling at " + strings.ToUpper(m.to)
	}
	return label
}

func (m Model) fetch() tea.Cmd {
	return func() tea.Msg {
		board, err := m.client.FetchBoard(context.Background(), m.crs, m.to)
		if err != nil {
			return errMsg{err}
		}
		return boardMsg{board}
	}
}

func (m Model) tick() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// getColour picks the colour for a departure's expected time:
// red if cancelled, green if on time, amber otherwise (late or "Delayed").
func getColour(d rail.Departure) lipgloss.Style {
	if d.Cancelled {
		return redStyle
	}

	if strings.ToLower(d.Expected) == "on time" {
		return greenStyle
	}

	return amberStyle
}

// renderRow formats one line of the board, with the expected time coloured.
// The expected time is padded before it's coloured: colour codes are invisible,
// but they'd otherwise count towards the padding and push the columns out of line.
func renderRow(d rail.Departure) string {
	expected := getColour(d).Render(fmt.Sprintf("%-9s", d.Expected))
	return fmt.Sprintf("%-5s  %-25s  %s  %-9s  %3s", d.Scheduled, d.Destination, expected, d.Platform, d.Reason)
}
