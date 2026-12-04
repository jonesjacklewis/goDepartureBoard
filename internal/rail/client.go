package rail

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{BaseURL: baseURL, APIKey: apiKey,
		HTTPClient: &http.Client{Timeout: 10 * time.Second}}
}

// NormaliseCRS checks that code is a three-letter station (CRS) code, and
// returns it in capitals: "rhl" becomes "RHL".
func NormaliseCRS(code string) (string, error) {
	if len(code) != 3 {
		return "", fmt.Errorf("invalid CRS code %q: it should be three letters, like RHL", code)
	}
	for _, r := range code {
		if !('A' <= r && r <= 'Z' || 'a' <= r && r <= 'z') {
			return "", fmt.Errorf("invalid CRS code %q: it should be three letters, like RHL", code)
		}
	}
	return strings.ToUpper(code), nil
}

// FetchBoard gets the departure board for the station crs. If to isn't empty,
// only trains that call at that station are included, which the API works
// out for us, so trains going further (such as Holyhead trains for Bangor)
// still appear.
func (c *Client) FetchBoard(ctx context.Context, crs string, to string) (Board, error) {
	crs, err := NormaliseCRS(crs)
	if err != nil {
		return Board{}, err
	}

	endpoint := fmt.Sprintf("%s/%s", c.BaseURL, crs)

	if to != "" {
		to, err = NormaliseCRS(to)
		if err != nil {
			return Board{}, fmt.Errorf("--to: %w", err)
		}
		query := url.Values{}
		query.Set("filterCrs", to)
		query.Set("filterType", "to")
		endpoint += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)

	if err != nil {
		return Board{}, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("x-apikey", c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return Board{}, fmt.Errorf("performing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Board{}, fmt.Errorf("unexpected status code: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return Board{}, fmt.Errorf("reading response body: %w", err)
	}

	return parseBoard(data)

}

// reasonOpenings are the words the API puts at the start of almost every
// delay or cancellation reason. Only the part after them is useful on a board.
var reasonOpenings = []string{
	"This service has been delayed by ",
	"This train has been delayed by ",
	"This service has been cancelled because of ",
	"This train has been cancelled because of ",
}

// shortenReason removes a known opening from the start of a reason, so
// "This service has been delayed by signalling problems" becomes
// "signalling problems". Reasons worded any other way are left as they are.
func shortenReason(reason string) string {
	for _, opening := range reasonOpenings {
		if short, found := strings.CutPrefix(reason, opening); found {
			return short
		}
	}
	return reason
}

func parseBoard(data []byte) (Board, error) {
	var board boardResponse

	err := json.Unmarshal(data, &board)

	if err != nil {
		return Board{}, fmt.Errorf("parsing departure board: %w", err)
	}

	var departures []Departure

	for _, service := range board.TrainServices {

		var reason string

		if service.IsCancelled {
			reason = service.CancelReason
		} else {
			reason = service.DelayReason
		}

		reason = shortenReason(reason)

		var destinations = make([]string, 0, len(service.Destination))

		for _, dest := range service.Destination {
			destinations = append(destinations, dest.LocationName)
		}

		var destinationString string

		if len(destinations) > 0 {
			destinationString = strings.Join(destinations, " & ")
		} else {
			destinationString = "Unknown"
		}

		departures = append(departures, Departure{
			Cancelled:   service.IsCancelled,
			Scheduled:   service.Std,
			Expected:    service.Etd,
			Destination: destinationString,
			Platform:    service.Platform,
			Reason:      reason,
		})
	}

	stationName := board.LocationName

	boardStruct := Board{
		StationName: stationName,
		Departures:  departures,
	}

	return boardStruct, nil
}
