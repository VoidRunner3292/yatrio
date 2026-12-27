package transit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
)

// Repository provides access to cities, bus stops, and bus routes.
type Repository interface {
	ListCities(ctx context.Context) ([]City, error)
	ListStops(ctx context.Context, cityID string) ([]BusStop, error)
	GetStopByID(ctx context.Context, stopID string) (BusStop, error)
	ListRoutes(ctx context.Context, cityID string) ([]BusRoute, error)
	GetRouteByID(ctx context.Context, routeID string) (BusRoute, error)
}

// FilteredRepository is an optional extension implemented by PostgresRepository
// to push stop/route filtering and LIMIT directly into SQL.
type FilteredRepository interface {
	SearchStopsFiltered(ctx context.Context, cityID, query string, limit int) ([]BusStop, error)
	SearchRoutesFiltered(ctx context.Context, cityID, destination string, limit int) ([]BusRoute, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListCities(ctx context.Context) ([]City, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, state, is_available, subtitle
		FROM cities
		ORDER BY is_available DESC, name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list cities: %w", err)
	}
	defer rows.Close()

	var cities []City
	for rows.Next() {
		var c City
		if err := rows.Scan(&c.ID, &c.Name, &c.State, &c.IsAvailable, &c.Subtitle); err != nil {
			return nil, fmt.Errorf("scan city: %w", err)
		}
		cities = append(cities, c)
	}
	return cities, rows.Err()
}

func (r *PostgresRepository) ListStops(ctx context.Context, cityID string) ([]BusStop, error) {
	return r.SearchStopsFiltered(ctx, cityID, "", 200)
}

func (r *PostgresRepository) SearchStopsFiltered(ctx context.Context, cityID, query string, limit int) ([]BusStop, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	trimmed := strings.TrimSpace(query)
	pattern := ""
	if trimmed != "" {
		pattern = "%" + trimmed + "%"
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, city_id, name, area, map_x, map_y, lat, lng, distance_from_user_km, is_landmark
		FROM bus_stops
		WHERE ($1 = '' OR city_id = $1)
		  AND ($2 = '' OR name ILIKE $2 OR area ILIKE $2)
		ORDER BY is_landmark DESC, name ASC
		LIMIT $3
	`, strings.TrimSpace(cityID), pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("list stops: %w", err)
	}
	defer rows.Close()

	var stops []BusStop
	for rows.Next() {
		var s BusStop
		if err := rows.Scan(
			&s.ID, &s.CityID, &s.Name, &s.Area,
			&s.MapPoint.X, &s.MapPoint.Y, &s.MapPoint.Lat, &s.MapPoint.Lng,
			&s.DistanceFromUserKm, &s.IsLandmark,
		); err != nil {
			return nil, fmt.Errorf("scan stop: %w", err)
		}
		stops = append(stops, s)
	}
	return stops, rows.Err()
}

func (r *PostgresRepository) GetStopByID(ctx context.Context, stopID string) (BusStop, error) {
	var s BusStop
	err := r.pool.QueryRow(ctx, `
		SELECT id, city_id, name, area, map_x, map_y, lat, lng, distance_from_user_km, is_landmark
		FROM bus_stops
		WHERE id = $1
	`, stopID).Scan(
		&s.ID, &s.CityID, &s.Name, &s.Area,
		&s.MapPoint.X, &s.MapPoint.Y, &s.MapPoint.Lat, &s.MapPoint.Lng,
		&s.DistanceFromUserKm, &s.IsLandmark,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BusStop{}, database.ErrNotFound
	}
	if err != nil {
		return BusStop{}, fmt.Errorf("get stop %s: %w", stopID, err)
	}
	return s, nil
}

func (r *PostgresRepository) ListRoutes(ctx context.Context, cityID string) ([]BusRoute, error) {
	return r.SearchRoutesFiltered(ctx, cityID, "", 50)
}

func (r *PostgresRepository) SearchRoutesFiltered(ctx context.Context, cityID, destination string, limit int) ([]BusRoute, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	trimmed := strings.TrimSpace(destination)
	pattern := ""
	if trimmed != "" {
		pattern = "%" + trimmed + "%"
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, city_id, bus_number, duration_minutes, boarding_stop_id, boarding_stop_name,
		       destination_stop_id, destination_stop_name, stop_count, walking_distance_km,
		       key_stop_names, all_stop_names, polyline_points, sample_departures,
		       frequency_text, operating_hours
		FROM bus_routes
		WHERE ($1 = '' OR city_id = $1)
		  AND (
		    $2 = ''
		    OR destination_stop_id ILIKE $2
		    OR destination_stop_name ILIKE $2
		    OR boarding_stop_name ILIKE $2
		    OR bus_number ILIKE $2
		  )
		ORDER BY duration_minutes ASC
		LIMIT $3
	`, strings.TrimSpace(cityID), pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("list routes: %w", err)
	}
	defer rows.Close()

	var routes []BusRoute
	for rows.Next() {
		rt, err := ScanRoute(rows)
		if err != nil {
			return nil, err
		}
		routes = append(routes, rt)
	}
	return routes, rows.Err()
}

func (r *PostgresRepository) GetRouteByID(ctx context.Context, routeID string) (BusRoute, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, city_id, bus_number, duration_minutes, boarding_stop_id, boarding_stop_name,
		       destination_stop_id, destination_stop_name, stop_count, walking_distance_km,
		       key_stop_names, all_stop_names, polyline_points, sample_departures,
		       frequency_text, operating_hours
		FROM bus_routes
		WHERE id = $1
	`, routeID)

	rt, err := ScanRoute(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return BusRoute{}, database.ErrNotFound
	}
	if err != nil {
		return BusRoute{}, fmt.Errorf("get route %s: %w", routeID, err)
	}
	return rt, nil
}

type RowScanner interface {
	Scan(dest ...any) error
}

// ScanRoute scans a BusRoute row from pgx.
func ScanRoute(scanner RowScanner) (BusRoute, error) {
	var rt BusRoute
	var keyStopsRaw, allStopsRaw, polylineRaw, departuresRaw []byte

	if err := scanner.Scan(
		&rt.ID, &rt.CityID, &rt.BusNumber, &rt.DurationMinutes,
		&rt.BoardingStopID, &rt.BoardingStopName,
		&rt.DestinationStopID, &rt.DestinationStopName,
		&rt.StopCount, &rt.WalkingDistanceKm,
		&keyStopsRaw, &allStopsRaw, &polylineRaw, &departuresRaw,
		&rt.FrequencyText, &rt.OperatingHours,
	); err != nil {
		return BusRoute{}, err
	}

	if err := DecodeRouteJSON(&rt, keyStopsRaw, allStopsRaw, polylineRaw, departuresRaw); err != nil {
		return BusRoute{}, err
	}
	return rt, nil
}

// DecodeRouteJSON unmarshals JSONB columns into BusRoute slice fields.
func DecodeRouteJSON(rt *BusRoute, keyStopsRaw, allStopsRaw, polylineRaw, departuresRaw []byte) error {
	if err := json.Unmarshal(keyStopsRaw, &rt.KeyStopNames); err != nil {
		return fmt.Errorf("unmarshal key_stop_names: %w", err)
	}
	if err := json.Unmarshal(allStopsRaw, &rt.AllStopNames); err != nil {
		return fmt.Errorf("unmarshal all_stop_names: %w", err)
	}
	if err := json.Unmarshal(polylineRaw, &rt.PolylinePoints); err != nil {
		return fmt.Errorf("unmarshal polyline_points: %w", err)
	}
	if err := json.Unmarshal(departuresRaw, &rt.SampleDepartures); err != nil {
		return fmt.Errorf("unmarshal sample_departures: %w", err)
	}
	return nil
}
