package rail

import (
	"encoding/json"
	"fmt"
	"strings"
)

func parseBoard(data []byte) ([]Departure, error) {
	var board boardResponse

	err := json.Unmarshal(data, &board)

	if err != nil {
		return nil, fmt.Errorf("parsing departure board: %w", err)
	}

	var departures []Departure

	for _, service := range board.TrainServices {

		var reason string

		if service.IsCancelled {
			reason = service.CancelReason
		} else {
			reason = service.DelayReason
		}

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

	return departures, nil
}
