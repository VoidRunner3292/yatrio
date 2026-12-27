package navigation

import "time"

type OrderedStop struct {
	StopName  string  `json:"stopName"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	StopOrder int     `json:"stopOrder"`
	OSMID     int64   `json:"osmId,omitempty"`
}

type Session struct {
	ID                   string        `json:"id"`
	UserID               string        `json:"userId"`
	FavouriteRouteID     *string       `json:"favouriteRouteId,omitempty"`
	OriginName           string        `json:"originName"`
	OriginLatitude       float64       `json:"originLatitude"`
	OriginLongitude      float64       `json:"originLongitude"`
	DestinationName      string        `json:"destinationName"`
	DestinationLatitude  float64       `json:"destinationLatitude"`
	DestinationLongitude float64       `json:"destinationLongitude"`
	Status               string        `json:"status"`
	Mode                 string        `json:"mode"`
	CurrentStopIndex     int           `json:"currentStopIndex"`
	OrderedStops         []OrderedStop `json:"orderedStops"`
	StartedAt            time.Time     `json:"startedAt"`
	UpdatedAt            time.Time     `json:"updatedAt"`
	EndedAt              *time.Time    `json:"endedAt,omitempty"`
}

type StartSessionRequest struct {
	FavouriteRouteID     *string       `json:"favouriteRouteId"`
	OriginName           string        `json:"originName"`
	OriginLatitude       float64       `json:"originLatitude"`
	OriginLongitude      float64       `json:"originLongitude"`
	DestinationName      string        `json:"destinationName"`
	DestinationLatitude  float64       `json:"destinationLatitude"`
	DestinationLongitude float64       `json:"destinationLongitude"`
	Mode                 string        `json:"mode"`
	OrderedStops         []OrderedStop `json:"orderedStops"`
}

type UpdateSessionRequest struct {
	Status           *string       `json:"status"`
	Mode             *string       `json:"mode"`
	CurrentStopIndex *int          `json:"currentStopIndex"`
	OrderedStops     []OrderedStop `json:"orderedStops"`
}
