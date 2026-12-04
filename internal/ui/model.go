package ui

import (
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
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// on ctrl+c or q, quit the application
	if keyMsg, ok := msg.(tea.KeyPressMsg); ok {
		switch keyMsg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	return tea.NewView("Hello World")
}
