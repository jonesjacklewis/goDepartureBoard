# Departures

Live UK train departures in your terminal, written in Go.

```
== Departures ==
Updated at: 13:02:52


Station: RHL

Sched  Dest                       Expct      Pltfrm     Rsn
12:54  Holyhead                   13:16      2          This service has been delayed by signalling staff being unavailable
13:04  Liverpool Lime Street      On time    1
13:08  Llandudno                  13:22      2          This service has been delayed by the train departing late to maintain customer connections
13:11  Manchester Airport         On time    1
```

> Work in progress: the board works, and the next steps are listed below.

## Features

- The next departures from any National Rail station, by its three-letter code
- For each train: scheduled time, destination, expected time (or "On time", "Delayed" or "Cancelled"), platform, and the reason for any delay or cancellation
- Trains that split show both destinations, such as "Llandudno & Holyhead"
- Refreshes automatically every 30 seconds, or straight away with `r`

Coming next:

- Keeping the last board on screen during a refresh, or if a refresh fails
- Delays in amber, cancellations in red and on-time trains in green
- Shorter delay reasons, without the repeated "This service has been delayed by…"
- The station's name as well as its code, such as "Rhyl (RHL)"
- Showing only trains to one destination, with `--to`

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

Add that line to your `~/.zshrc` (or your shell's equivalent) to keep it between sessions.

When working on the project itself, you can put the key in a `.env` file in the project folder instead, which is loaded automatically:

```sh
cp .env.example .env    # then add your key to .env
```

`.env` is in `.gitignore`. A variable set in your shell takes priority over `.env`. Never commit the key to a repository.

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
| `q` or `Ctrl+C` | Quit |

The station code isn't case-sensitive, so `departures rhl` works too. An invalid code, a missing API key or a problem reaching the API is reported with a clear message.

## How it works

The app is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2, which follows the Elm architecture: every event (a key press, a timer tick, a response from the API) becomes a message, `Update` turns the current state and that message into a new state, and `View` draws it. Fetching departures runs as a command in the background, so the interface never freezes while it waits for the network.

```
cmd/departures/      entry point: reads flags and RAILDATA_API_KEY, starts the app
internal/rail/       calls the Live Departure Board API and parses the response
internal/ui/         the Bubble Tea model: Init, Update and View
```

`internal/rail` has no terminal code in it, so it's tested without touching the network: against a saved real response from Rhyl, small hand-written responses for cases like cancellations and splitting trains, and a fake API server (with `net/http/httptest`) for requests, HTTP errors, timeouts and invalid station codes.

## Development

```sh
cp .env.example .env    # add your API key
go test ./...
go run ./cmd/departures RHL
```

The tests don't need an API key.

## Data

Train times come from Darwin, National Rail's real-time train information system, through the Rail Data Marketplace's Live Departure Board API. This project isn't affiliated with National Rail or the Rail Delivery Group.

## Licence

MIT

---

Made by [Jack Jones](https://jackljones.com).
