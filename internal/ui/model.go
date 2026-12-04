package ui

import (
	"context"
	"fmt"
	"strings"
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
	var b strings.Builder

	b.WriteString("== Departures ==\n")
	if m.updated.IsZero() {
		b.WriteString("Updated at: -\n")
	} else {
		fmt.Fprintf(&b, "Updated at: %s\n", m.updated.Format("15:04:05"))
	}
	fmt.Fprintf(&b, "Station: %s\n\n", m.crs)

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
			b.WriteString(d.String() + "\n")
		}
	case m.loading:
		b.WriteString("Loading…\n")
	case m.err == nil:
		b.WriteString("No departures found\n")
	}

	return tea.NewView(b.String())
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
