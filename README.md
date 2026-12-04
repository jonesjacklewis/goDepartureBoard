# Departures

Live UK train departures in your terminal, written in Go.

```
 Rhyl (RHL)                                     Updated 08:42:10
 ──────────────────────────────────────────────────────────────
 08:45  Holyhead             Plat 2   On time
 08:51  Manchester Airport   Plat 1   Exp 08:58
 09:02  Llandudno            Plat 2   On time
 09:10  Cardiff Central      Plat 1   Cancelled
```

> Work in progress.

## Features

- The next departures from any National Rail station, by its three-letter code
- Time, destination, platform and status for each train
- Refreshes automatically every 30 seconds

Coming next:

- Delays highlighted in amber and cancellations in red
- Filtering by destination
- Switching between saved stations
- Keeping the last board on screen, marked as out of date, if the network drops

## Requirements

- Go 1.26 or newer
- A free API key from the [Rail Data Marketplace](https://raildata.org.uk)

## Getting an API key

1. Register for free at the [Rail Data Marketplace](https://raildata.org.uk).
2. Subscribe to the **Live Departure Board** data product. It's free, with no usage limit.
3. In your subscriptions, open **Live Departure Board → Specification** and copy the **Consumer key**.
4. Make it available to the app as an environment variable:

```sh
export RAILDATA_API_KEY="your consumer key"
```

Add that line to your `~/.zshrc` (or your shell's equivalent) to keep it between sessions. Never commit the key to a repository.

## Installation

```sh
go install github.com/jonesjacklewis/goDeparturesBoard/cmd/departures@latest
```

That gives you the `departures` command.

## Usage

```sh
departures RHL
```

Station codes are the three-letter CRS codes used across National Rail, such as `RHL` for Rhyl, `BNG` for Bangor or `MAN` for Manchester Piccadilly. You can look any station up on [National Rail Enquiries](https://www.nationalrail.co.uk/stations/).

| Key | Action |
|:---|:---|
| `r` | Refresh now |
| `q` | Quit |

## How it works

The app is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2, which follows the Elm architecture: every event (a key press, a timer tick, a response from the API) becomes a message, `Update` turns the current state and that message into a new state, and `View` draws it. Fetching departures runs as a command in the background, so the interface never freezes while it waits for the network.

```
cmd/departures/      entry point: reads flags and RAILDATA_API_KEY, starts the app
internal/rail/       calls the Live Departure Board API and parses the response
internal/ui/         the Bubble Tea model: Init, Update and View
```

`internal/rail` has no terminal code in it, so it's tested against saved API responses without touching the network.

## Development

```sh
go test ./...
go run ./cmd/departures RHL
```

## Data

Train times come from Darwin, National Rail's real-time train information system, through the Rail Data Marketplace's Live Departure Board API. This project isn't affiliated with National Rail or the Rail Delivery Group.

## Licence

MIT

---

Made by [Jack Jones](https://jackljones.com).
