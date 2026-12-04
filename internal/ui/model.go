package ui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/rail"
)

type Model struct {
	loading    bool
	crs        string
	updated    time.Time
	err        error
	client     *rail.Client
	departures []rail.Departure
}

type boardMsg struct{ departures []rail.Departure }
type errMsg struct{ err error }
type tickMsg time.Time

func New(client *rail.Client, crs string) Model {
	return Model{client: client, crs: crs, loading: true}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.fetch(), m.tick())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case boardMsg:
		m.departures = msg.departures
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

	if m.loading {
		return tea.NewView("Loading...")
	}

	if m.err != nil {
		return tea.NewView("Error: " + m.err.Error())
	}

	if len(m.departures) == 0 {
		return tea.NewView("No departures found")
	}

	view := "== Departures ==\n"

	view += fmt.Sprintf("Updated at: %s\n\n", m.updated.Format("15:04:05"))
	view += "\n"

	view += fmt.Sprintf("Station: %s\n\n", m.crs)

	view += fmt.Sprintf("%-5s  %-25s  %-9s  %-9s  %3s", "Sched", "Dest", "Expct", "Pltfrm", "Rsn") + "\n"

	for _, d := range m.departures {
		view += d.String() + "\n"
	}

	return tea.NewView(view)
}

func (m Model) fetch() tea.Cmd {
	return func() tea.Msg {
		departures, err := m.client.FetchBoard(context.Background(), m.crs)
		if err != nil {
			return errMsg{err}
		}
		return boardMsg{departures}
	}
}

func (m Model) tick() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}
