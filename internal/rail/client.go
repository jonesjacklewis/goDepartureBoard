package rail

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

func (c *Client) FetchBoard(ctx context.Context, crs string) (Board, error) {

	if len(crs) != 3 {
		return Board{}, fmt.Errorf("invalid CRS code: %s", crs)
	}

	// make sure all chars in crs are alphabetic

	for _, r := range crs {
		if !('A' <= r && r <= 'Z' || 'a' <= r && r <= 'z') {
			return Board{}, fmt.Errorf("invalid CRS code: %s", crs)
		}
	}

	crs = strings.ToUpper(crs)

	url := fmt.Sprintf("%s/%s", c.BaseURL, crs)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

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
