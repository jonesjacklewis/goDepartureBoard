package rail

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestParseBoard(t *testing.T) {
	data, err := os.ReadFile("./testdata/rhl.json")

	if err != nil {
		t.Fatalf("reading test data: %v", err)
	}

	board, err := parseBoard(data)
	if err != nil {
		t.Fatalf("parsing board: %v", err)
	}

	if board.StationName != "Rhyl" {
		t.Errorf("station name = %q, want %q", board.StationName, "Rhyl")
	}

	departures := board.Departures

	if len(departures) == 0 {
		t.Fatalf("expected departures, got none")
	}

	if len(departures) != 10 {
		t.Fatalf("expected 10 departures, got %d", len(departures))
	}

	first := departures[0]
	if first.Scheduled != "12:54" || first.Expected != "13:16" ||
		first.Destination != "Holyhead" || first.Platform != "2" || first.Cancelled {
		t.Errorf("first departure = %+v", first)
	}
	if first.Reason != "signalling staff being unavailable" {
		t.Errorf("reason = %q, want %q", first.Reason, "signalling staff being unavailable")
	}
}

// Cases the real Rhyl sample doesn't include, each with a small piece of
// hand-written JSON in the same shape as the API's response.
func TestParseBoardCases(t *testing.T) {
	tests := []struct {
		name string
		json string
		want []Departure
	}{
		{
			name: "cancelled train uses the cancellation reason",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "Cancelled", "platform": "1",
				"isCancelled": true,
				"cancelReason": "This train has been cancelled because of a fault on this train",
				"delayReason": "This train has been delayed by a fault on this train",
				"destination": [{"locationName": "Bangor"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "Cancelled", Destination: "Bangor", Platform: "1",
				Cancelled: true,
				Reason:    "a fault on this train",
			}},
		},
		{
			name: "delayed train uses the delay reason",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "10:12", "platform": "1",
				"isCancelled": false,
				"delayReason": "This train has been delayed by a fault on this train",
				"destination": [{"locationName": "Bangor"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "10:12", Destination: "Bangor", Platform: "1",
				Reason: "a fault on this train",
			}},
		},
		{
			name: "no reason given",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "On time", "platform": "1",
				"destination": [{"locationName": "Bangor"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Bangor", Platform: "1",
			}},
		},
		{
			name: "platform not announced yet",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "On time",
				"destination": [{"locationName": "Bangor"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Bangor", Platform: "",
			}},
		},
		{
			name: "platform with a letter",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "On time", "platform": "13a",
				"destination": [{"locationName": "Bangor"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Bangor", Platform: "13a",
			}},
		},
		{
			name: "train that splits has both destinations",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "On time", "platform": "2",
				"destination": [{"locationName": "Llandudno"}, {"locationName": "Holyhead"}]
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Llandudno & Holyhead", Platform: "2",
			}},
		},
		{
			name: "empty destination list",
			json: `{"trainServices": [{
				"std": "10:00", "etd": "On time", "platform": "2",
				"destination": []
			}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Unknown", Platform: "2",
			}},
		},
		{
			name: "destination missing altogether",
			json: `{"trainServices": [{"std": "10:00", "etd": "On time", "platform": "2"}]}`,
			want: []Departure{{
				Scheduled: "10:00", Expected: "On time", Destination: "Unknown", Platform: "2",
			}},
		},
		{
			name: "keeps the order the API gives",
			json: `{"trainServices": [
				{"std": "10:00", "etd": "On time", "destination": [{"locationName": "Bangor"}]},
				{"std": "10:05", "etd": "On time", "destination": [{"locationName": "Chester"}]},
				{"std": "10:10", "etd": "On time", "destination": [{"locationName": "Crewe"}]}
			]}`,
			want: []Departure{
				{Scheduled: "10:00", Expected: "On time", Destination: "Bangor"},
				{Scheduled: "10:05", Expected: "On time", Destination: "Chester"},
				{Scheduled: "10:10", Expected: "On time", Destination: "Crewe"},
			},
		},
		{
			name: "no trains, e.g. late at night",
			json: `{"locationName": "Rhyl", "crs": "RHL"}`,
			want: nil,
		},
		{
			name: "empty list of trains",
			json: `{"trainServices": []}`,
			want: nil,
		},
		{
			name: "null list of trains",
			json: `{"trainServices": null}`,
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			board, err := parseBoard([]byte(tc.json))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := board.Departures
			if len(got) != len(tc.want) {
				t.Fatalf("got %d departures, want %d: %+v", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("departure %d:\n got  %+v\n want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestParseBoardRejectsBadJSON(t *testing.T) {
	tests := map[string]string{
		"not JSON":             `this is not json`,
		"empty input":          ``,
		"cut off part way":     `{"trainServices": [{"std": "10:00"`,
		"time is a number":     `{"trainServices": [{"std": 1000}]}`,
		"trains is not a list": `{"trainServices": "none"}`,
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := parseBoard([]byte(input))
			if err == nil {
				t.Fatalf("expected an error, got %+v", got)
			}
			if !strings.Contains(err.Error(), "parsing departure board") {
				t.Errorf("error should say where it came from, got %q", err)
			}
		})
	}
}

// The API starts almost every reason with the same few words. Only the useful
// part should be kept, so it fits on the board.
func TestParseBoardShortensReasons(t *testing.T) {
	tests := []struct {
		name      string
		cancelled bool
		reason    string
		want      string
	}{
		{"service delayed", false,
			"This service has been delayed by signalling staff being unavailable",
			"signalling staff being unavailable"},
		{"train delayed", false,
			"This train has been delayed by a fault on this train",
			"a fault on this train"},
		{"service cancelled", true,
			"This service has been cancelled because of a shortage of train crew",
			"a shortage of train crew"},
		{"train cancelled", true,
			"This train has been cancelled because of a broken down train",
			"a broken down train"},
		{"different wording is left alone", false,
			"Delays are expected because of a late running freight train",
			"Delays are expected because of a late running freight train"},
		{"only removed from the start", false,
			"Signalling problems: this service has been delayed by signalling problems",
			"Signalling problems: this service has been delayed by signalling problems"},
		{"no reason", false, "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := "delayReason"
			if tc.cancelled {
				field = "cancelReason"
			}
			service := map[string]any{
				"std": "10:00", "etd": "10:12", "isCancelled": tc.cancelled,
				field:         tc.reason,
				"destination": []map[string]string{{"locationName": "Bangor"}},
			}
			data, err := json.Marshal(map[string]any{"trainServices": []any{service}})
			if err != nil {
				t.Fatal(err)
			}

			board, err := parseBoard(data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := board.Departures[0].Reason; got != tc.want {
				t.Errorf("reason = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseBoardStationName(t *testing.T) {
	board, err := parseBoard([]byte(`{"locationName": "Bangor (Gwynedd)", "crs": "BNG"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if board.StationName != "Bangor (Gwynedd)" {
		t.Errorf("station name = %q, want %q", board.StationName, "Bangor (Gwynedd)")
	}

	board, err = parseBoard([]byte(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if board.StationName != "" {
		t.Errorf("station name = %q, want empty when the API doesn't give one", board.StationName)
	}
}
