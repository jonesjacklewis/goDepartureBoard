package rail

import (
	"fmt"
)

type xmlns struct {
	Count int `json:"Count"`
}

type nrccMessage struct {
	Value string `json:"Value"`
}

type originDestination struct {
	AssocIsCancelled bool   `json:"assocIsCancelled"`
	LocationName     string `json:"locationName"`
	Crs              string `json:"crs"`
}

type trainService struct {
	FutureCancellation      bool                `json:"futureCancellation"`
	FutureDelay             bool                `json:"futureDelay"`
	IsCircularRoute         bool                `json:"isCircularRoute"`
	IsCancelled             bool                `json:"isCancelled"`
	FilterLocationCancelled bool                `json:"filterLocationCancelled"`
	DetachFront             bool                `json:"detachFront"`
	IsReverseFormation      bool                `json:"isReverseFormation"`
	Length                  int                 `json:"length"`
	Rsid                    string              `json:"rsid"`
	Std                     string              `json:"std"`
	Etd                     string              `json:"etd"`
	Platform                string              `json:"platform"`
	Operator                string              `json:"operator"`
	OperatorCode            string              `json:"operatorCode"`
	ServiceType             string              `json:"serviceType"`
	DelayReason             string              `json:"delayReason"`
	ServiceID               string              `json:"serviceID"`
	CancelReason            string              `json:"cancelReason"`
	Origin                  []originDestination `json:"origin"`
	Destination             []originDestination `json:"destination"`
}

type boardResponse struct {
	PlatformAvailable    bool           `json:"platformAvailable"`
	AreServicesAvailable bool           `json:"areServicesAvailable"`
	GeneratedAt          string         `json:"generatedAt"`
	LocationName         string         `json:"locationName"`
	Crs                  string         `json:"crs"`
	FilterType           string         `json:"filterType"`
	Xmlns                xmlns          `json:"xmlns"`
	NrccMessages         []nrccMessage  `json:"nrccMessages"`
	TrainServices        []trainService `json:"trainServices"`
}

type Departure struct {
	Cancelled   bool
	Scheduled   string
	Expected    string
	Destination string
	Platform    string
	Reason      string
}

type Board struct {
	StationName string
	Departures  []Departure
}

func (d Departure) String() string {
	return fmt.Sprintf("%-5s  %-25s  %-9s  %-9s  %3s", d.Scheduled, d.Destination, d.Expected, d.Platform, d.Reason)
}
