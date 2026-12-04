package rail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testAPIKey = "test-key"

func fakeAPI(t *testing.T, handler http.HandlerFunc) (*Client, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return NewClient(server.URL, testAPIKey), &calls
}

func serveFile(t *testing.T, name string) http.HandlerFunc {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("reading test data: %v", err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}
}

func TestNewClientSetsATimeout(t *testing.T) {
	c := NewClient("https://example.com", testAPIKey)
	if c.HTTPClient == nil {
		t.Fatal("HTTPClient is nil")
	}
	if c.HTTPClient.Timeout <= 0 {
		t.Errorf("HTTPClient has no timeout, so a stalled API could hang the app")
	}
}

func TestFetchBoardReturnsDepartures(t *testing.T) {
	client, _ := fakeAPI(t, serveFile(t, "rhl.json"))

	board, err := client.FetchBoard(context.Background(), "RHL", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if board.StationName != "Rhyl" {
		t.Errorf("station name = %q, want %q", board.StationName, "Rhyl")
	}
	departures := board.Departures
	if len(departures) != 10 {
		t.Fatalf("got %d departures, want 10", len(departures))
	}
	if departures[0].Destination != "Holyhead" {
		t.Errorf("first departure = %+v", departures[0])
	}
}

func TestFetchBoardSendsTheRightRequest(t *testing.T) {
	var gotMethod, gotPath, gotKey string
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotKey = r.Method, r.URL.Path, r.Header.Get("x-apikey")
		w.Write([]byte(`{}`))
	})

	if _, err := client.FetchBoard(context.Background(), "RHL", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %s, want GET", gotMethod)
	}
	if gotPath != "/RHL" {
		t.Errorf("path = %q, want /RHL", gotPath)
	}
	if gotKey != testAPIKey {
		t.Errorf("x-apikey header = %q, want %q", gotKey, testAPIKey)
	}
}

func TestFetchBoardUppercasesTheStationCode(t *testing.T) {
	var gotPath string
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Write([]byte(`{}`))
	})

	if _, err := client.FetchBoard(context.Background(), "rhl", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/RHL" {
		t.Errorf("path = %q, want /RHL", gotPath)
	}
}

func TestFetchBoardRejectsInvalidStationCodes(t *testing.T) {
	codes := []string{"", "RH", "RHYL", "R1L", " RH", "R L", "../", "RH/", "ÅRH"}

	for _, code := range codes {
		t.Run(strconv.Quote(code), func(t *testing.T) {
			client, calls := fakeAPI(t, serveFile(t, "rhl.json"))

			if _, err := client.FetchBoard(context.Background(), code, ""); err == nil {
				t.Fatalf("expected an error for %q", code)
			}
			if n := calls.Load(); n != 0 {
				t.Errorf("made %d request(s); an invalid code shouldn't reach the API", n)
			}
		})
	}
}

func TestFetchBoardReportsHTTPErrors(t *testing.T) {
	statuses := []int{
		http.StatusUnauthorized,        // wrong or missing API key
		http.StatusForbidden,           // not subscribed to the product
		http.StatusNotFound,            // unknown station
		http.StatusTooManyRequests,     // rate limited
		http.StatusInternalServerError, // API broken
		http.StatusServiceUnavailable,  // API down for maintenance
	}

	for _, status := range statuses {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "nope", status)
			})

			_, err := client.FetchBoard(context.Background(), "RHL", "")
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), strconv.Itoa(status)) {
				t.Errorf("error should include the status code %d, got %q", status, err)
			}
		})
	}
}

func TestFetchBoardReportsBadJSON(t *testing.T) {
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>Service temporarily unavailable</html>`))
	})

	if _, err := client.FetchBoard(context.Background(), "RHL", ""); err == nil {
		t.Fatal("expected an error for a response that isn't JSON")
	}
}

func TestFetchBoardGivesUpOnASlowServer(t *testing.T) {
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done(): // the client gave up
		case <-time.After(5 * time.Second):
		}
	})
	client.HTTPClient.Timeout = 100 * time.Millisecond

	start := time.Now()
	_, err := client.FetchBoard(context.Background(), "RHL", "")
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %v; the 100ms timeout wasn't respected", elapsed)
	}
}

func TestFetchBoardStopsWhenTheContextIsCancelled(t *testing.T) {
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := client.FetchBoard(ctx, "RHL", "")
	if err == nil {
		t.Fatal("expected an error once the context was cancelled")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("took %v; cancelling the context didn't stop the request", elapsed)
	}
}

func TestFetchBoardWithoutAFilterSendsNoQuery(t *testing.T) {
	var gotQuery string
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Write([]byte(`{}`))
	})

	if _, err := client.FetchBoard(context.Background(), "RHL", ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotQuery != "" {
		t.Errorf("query = %q, want none", gotQuery)
	}
}

func TestFetchBoardAsksTheAPIToFilter(t *testing.T) {
	var gotPath, gotFilterCrs, gotFilterType string
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotFilterCrs = r.URL.Query().Get("filterCrs")
		gotFilterType = r.URL.Query().Get("filterType")
		w.Write([]byte(`{}`))
	})

	if _, err := client.FetchBoard(context.Background(), "rhl", "bng"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/RHL" {
		t.Errorf("path = %q, want /RHL", gotPath)
	}
	if gotFilterCrs != "BNG" {
		t.Errorf("filterCrs = %q, want BNG", gotFilterCrs)
	}
	if gotFilterType != "to" {
		t.Errorf("filterType = %q, want to", gotFilterType)
	}
}

func TestFetchBoardRejectsAnInvalidFilter(t *testing.T) {
	for _, code := range []string{"Bangor", "B", "BN1", "../"} {
		t.Run(strconv.Quote(code), func(t *testing.T) {
			client, calls := fakeAPI(t, serveFile(t, "rhl.json"))

			_, err := client.FetchBoard(context.Background(), "RHL", code)
			if err == nil {
				t.Fatalf("expected an error for --to %q", code)
			}
			if !strings.Contains(err.Error(), "--to") {
				t.Errorf("error should say it's about --to, got %q", err)
			}
			if n := calls.Load(); n != 0 {
				t.Errorf("made %d request(s); an invalid filter shouldn't reach the API", n)
			}
		})
	}
}

func TestNormaliseCRS(t *testing.T) {
	for input, want := range map[string]string{"RHL": "RHL", "rhl": "RHL", "BnG": "BNG"} {
		got, err := NormaliseCRS(input)
		if err != nil || got != want {
			t.Errorf("NormaliseCRS(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, bad := range []string{"", "RH", "RHYL", "R1L", " RH", "ÅRH"} {
		if got, err := NormaliseCRS(bad); err == nil {
			t.Errorf("NormaliseCRS(%q) = %q, want an error", bad, got)
		}
	}
}
