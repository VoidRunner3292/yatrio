package favourites

import "time"

type FavouriteStop struct {
	ID           string            `json:"id"`
	UserID       string            `json:"userId"`
	OSMID        int64             `json:"osmId"`
	OSMType      string            `json:"osmType"`
	StopName     string            `json:"stopName"`
	StopCategory string            `json:"stopCategory"`
	Latitude     float64           `json:"latitude"`
	Longitude    float64           `json:"longitude"`
	Tags         map[string]string `json:"tags"`
	CreatedAt    time.Time         `json:"createdAt"`
}

type CreateFavouriteStopRequest struct {
	OSMID        int64             `json:"osmId"`
	OSMType      string            `json:"osmType"`
	StopName     string            `json:"stopName"`
	StopCategory string            `json:"stopCategory"`
	Latitude     float64           `json:"latitude"`
	Longitude    float64           `json:"longitude"`
	Tags         map[string]string `json:"tags"`
}
