package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/joho/godotenv"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/rail"
	"github.com/jonesjacklewis/goDeparturesBoard/internal/ui"
)

const baseURL = "https://api1.raildata.org.uk/1010-live-departure-board-dep1_2/LDBWS/api/20220120/GetDepartureBoard"

const usage = `Usage: departures [--to CRS] CRS

Shows live departures from a National Rail station.

  CRS          the station's three-letter code, such as RHL for Rhyl
  --to CRS     only show trains that call at this station

Examples:
  departures RHL
  departures RHL --to BNG
`

// options are the station and filter given on the command line.
type options struct {
	crs string
	to  string
}

// parseArgs reads the command-line arguments. Go's flag package stops at the
// first argument that isn't a flag, so it's run repeatedly to allow --to
// either before or after the station: "departures --to BNG RHL" and
// "departures RHL --to BNG" both work.
func parseArgs(args []string) (options, error) {
	fs := flag.NewFlagSet("departures", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported by main, with the usage text
	to := fs.String("to", "", "only show trains that call at this station")

	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return options{}, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		positional = append(positional, args[0])
		args = args[1:]
	}

	if len(positional) != 1 {
		return options{}, errors.New("give exactly one station code")
	}

	crs, err := rail.NormaliseCRS(positional[0])
	if err != nil {
		return options{}, err
	}

	opts := options{crs: crs}
	if *to != "" {
		opts.to, err = rail.NormaliseCRS(*to)
		if err != nil {
			return options{}, fmt.Errorf("--to: %w", err)
		}
	}
	return opts, nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Print(usage)
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n\n%s", err, usage)
		os.Exit(2)
	}

	_ = godotenv.Load()

	apiKey := os.Getenv("RAILDATA_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "RAILDATA_API_KEY environment variable is not set. See the README for how to get a key.")
		os.Exit(1)
	}

	client := rail.NewClient(baseURL, apiKey)

	if _, err := tea.NewProgram(ui.New(client, opts.crs, opts.to)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error running program:", err)
		os.Exit(1)
	}
}
