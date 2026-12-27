package osm

// Place represents a geocoded place returned by Nominatim.
type Place struct {
	PlaceID     int64   `json:"placeId"`
	DisplayName string  `json:"displayName"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Type        string  `json:"type"`
}

// TransitStop represents a bus stop returned by Overpass API.
type TransitStop struct {
	ID   int64   `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}
