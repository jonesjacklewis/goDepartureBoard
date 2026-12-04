package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/joho/godotenv"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/rail"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/ui"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: departures <CRS>")
		os.Exit(1)
	}

	_ = godotenv.Load()

	apiKey := os.Getenv("RAILDATA_API_KEY")

	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "RAILDATA_API_KEY environment variable is not set")
		os.Exit(1)
	}

	client := rail.NewClient("https://api1.raildata.org.uk/1010-live-departure-board-dep1_2/LDBWS/api/20220120/GetDepartureBoard", apiKey)

	if _, err := tea.NewProgram(ui.New(client, os.Args[1])).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error running program:", err)
		os.Exit(1)
	}

}
