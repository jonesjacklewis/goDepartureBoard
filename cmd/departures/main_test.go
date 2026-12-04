package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want options
	}{
		{"station only", []string{"RHL"}, options{crs: "RHL"}},
		{"lowercase station", []string{"rhl"}, options{crs: "RHL"}},
		{"--to after the station", []string{"RHL", "--to", "BNG"}, options{crs: "RHL", to: "BNG"}},
		{"--to before the station", []string{"--to", "BNG", "RHL"}, options{crs: "RHL", to: "BNG"}},
		{"--to=CODE form", []string{"RHL", "--to=bng"}, options{crs: "RHL", to: "BNG"}},
		{"single dash", []string{"-to", "BNG", "RHL"}, options{crs: "RHL", to: "BNG"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseArgs(tc.args)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestParseArgsRejectsMistakes(t *testing.T) {
	tests := map[string][]string{
		"no station":                 {},
		"two stations":               {"RHL", "BNG"},
		"station name, not a code":   {"Rhyl"},
		"--to with a station name":   {"RHL", "--to", "Bangor"},
		"--to with nothing after it": {"RHL", "--to"},
		"unknown flag":               {"RHL", "--from", "BNG"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			if got, err := parseArgs(args); err == nil {
				t.Errorf("expected an error, got %+v", got)
			}
		})
	}
}
