package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type seedCity struct {
	ID          string
	Name        string
	State       string
	IsAvailable bool
	Subtitle    *string
}

type seedPoint struct {
	X   float64  `json:"x"`
	Y   float64  `json:"y"`
	Lat *float64 `json:"lat,omitempty"`
	Lng *float64 `json:"lng,omitempty"`
}

type seedStop struct {
	ID                 string
	CityID             string
	Name               string
	Area               string
	MapX               float64
	MapY               float64
	Lat                float64
	Lng                float64
	DistanceFromUserKm float64
	IsLandmark         bool
}

type seedRoute struct {
	ID                  string
	CityID              string
	BusNumber           string
	DurationMinutes     int
	BoardingStopID      string
	BoardingStopName    string
	DestinationStopID   string
	DestinationStopName string
	StopCount           int
	WalkingDistanceKm   float64
	KeyStopNames        []string
	AllStopNames        []string
	PolylinePoints      []seedPoint
	SampleDepartures    []string
	FrequencyText       string
	OperatingHours      string
}

func strPtr(s string) *string    { return &s }
func f64Ptr(v float64) *float64 { return &v }

// SeedTransitData ensures the default Delhi city record exists in cloud PostgreSQL.
// Authoritative stops and routes are imported from staticData via cmd/gtfs-import.
func SeedTransitData(ctx context.Context, pool *pgxpool.Pool) error {
	cities := []seedCity{
		{ID: "delhi", Name: "Delhi", State: "Delhi NCR", IsAvailable: true, Subtitle: strPtr("Offline GTFS (DTC & DIMTS)")},
	}

	for _, c := range cities {
		_, err := pool.Exec(ctx, `
			INSERT INTO cities (id, name, state, is_available, subtitle)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				state = EXCLUDED.state,
				is_available = EXCLUDED.is_available,
				subtitle = EXCLUDED.subtitle
		`, c.ID, c.Name, c.State, c.IsAvailable, c.Subtitle)
		if err != nil {
			return fmt.Errorf("seed city %s: %w", c.ID, err)
		}
	}

	return nil
}
