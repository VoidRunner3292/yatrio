package transit

// Point represents a normalized (0.0..1.0) map coordinate or geographic point.
type Point struct {
	X   float64  `json:"x"`
	Y   float64  `json:"y"`
	Lat *float64 `json:"lat,omitempty"`
	Lng *float64 `json:"lng,omitempty"`
}

// City represents a transit city option in Yatrio.
type City struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	State       string  `json:"state"`
	IsAvailable bool    `json:"isAvailable"`
	Subtitle    *string `json:"subtitle,omitempty"`
}

// BusStop represents a bus stop or landmark within a city.
type BusStop struct {
	ID                 string  `json:"id"`
	CityID             string  `json:"cityId"`
	Name               string  `json:"name"`
	Area               string  `json:"area"`
	MapPoint           Point   `json:"mapPoint"`
	DistanceFromUserKm float64 `json:"distanceFromUserKm"`
	IsLandmark         bool    `json:"isLandmark"`
}

// BusRoute represents a bus route with stops, polyline waypoints, and schedule metadata.
type BusRoute struct {
	ID                  string   `json:"id"`
	CityID              string   `json:"cityId"`
	BusNumber           string   `json:"busNumber"`
	DurationMinutes     int      `json:"durationMinutes"`
	BoardingStopID      string   `json:"boardingStopId"`
	BoardingStopName    string   `json:"boardingStopName"`
	DestinationStopID   string   `json:"destinationStopId"`
	DestinationStopName string   `json:"destinationStopName"`
	StopCount           int      `json:"stopCount"`
	WalkingDistanceKm   float64  `json:"walkingDistanceKm"`
	KeyStopNames        []string `json:"keyStopNames"`
	AllStopNames        []string `json:"allStopNames"`
	PolylinePoints      []Point  `json:"polylinePoints"`
	SampleDepartures    []string `json:"sampleDepartures"`
	FrequencyText       string   `json:"frequencyText"`
	OperatingHours      string   `json:"operatingHours"`
}

// BusStatus represents a live status snapshot for a bus route.
type BusStatus struct {
	RouteID                 string  `json:"routeId"`
	BusNumber               string  `json:"busNumber"`
	IsOnTime                bool    `json:"isOnTime"`
	ETAMinutes              int     `json:"etaMinutes"`
	DistanceMeters          int     `json:"distanceMeters"`
	PrimaryMarkerProgress   float64 `json:"primaryMarkerProgress"`
	SecondaryMarkerProgress float64 `json:"secondaryMarkerProgress"`
	NextStopName            string  `json:"nextStopName"`
	StopsRemaining          int     `json:"stopsRemaining"`
}
