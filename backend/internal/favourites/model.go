package favourites

import "time"

type RouteStop struct {
	ID               string  `json:"id"`
	FavouriteRouteID string  `json:"favouriteRouteId,omitempty"`
	StopName         string  `json:"stopName"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	StopOrder        int     `json:"stopOrder"`
	OSMID            int64   `json:"osmId,omitempty"`
}

type FavouriteRoute struct {
	ID                       string         `json:"id"`
	UserID                   string         `json:"userId"`
	RouteName                string         `json:"routeName"`
	OriginName               string         `json:"originName"`
	OriginLatitude           float64        `json:"originLatitude"`
	OriginLongitude          float64        `json:"originLongitude"`
	DestinationName          string         `json:"destinationName"`
	DestinationLatitude      float64        `json:"destinationLatitude"`
	DestinationLongitude     float64        `json:"destinationLongitude"`
	RouteID                  *string        `json:"routeId,omitempty"`
	DistanceMeters           float64        `json:"distanceMeters"`
	EstimatedDurationSeconds float64        `json:"estimatedDurationSeconds"`
	Preferences              map[string]any `json:"preferences"`
	Stops                    []RouteStop    `json:"stops"`
	CreatedAt                time.Time      `json:"createdAt"`
	UpdatedAt                time.Time      `json:"updatedAt"`
}

type CreateFavouriteRequest struct {
	RouteName                string         `json:"routeName"`
	OriginName               string         `json:"originName"`
	OriginLatitude           float64        `json:"originLatitude"`
	OriginLongitude          float64        `json:"originLongitude"`
	DestinationName          string         `json:"destinationName"`
	DestinationLatitude      float64        `json:"destinationLatitude"`
	DestinationLongitude     float64        `json:"destinationLongitude"`
	RouteID                  *string        `json:"routeId"`
	DistanceMeters           float64        `json:"distanceMeters"`
	EstimatedDurationSeconds float64        `json:"estimatedDurationSeconds"`
	Preferences              map[string]any `json:"preferences"`
	Stops                    []RouteStop    `json:"stops"`
}

type UpdateFavouriteRequest struct {
	RouteName   *string        `json:"routeName"`
	Preferences map[string]any `json:"preferences"`
}
