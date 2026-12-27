package journey

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
	"yatrio/backend/internal/transit"
)

// Repository manages active and completed user journeys.
type Repository interface {
	ListJourneys(ctx context.Context, userID string) ([]Journey, error)
	CreateJourney(ctx context.Context, j Journey) (Journey, error)
	CompleteJourney(ctx context.Context, userID, journeyID string) (Journey, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListJourneys(ctx context.Context, userID string) ([]Journey, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT j.id, j.user_id, j.started_at, j.completed_at, j.status,
		       br.id, br.city_id, br.bus_number, br.duration_minutes, br.boarding_stop_id, br.boarding_stop_name,
		       br.destination_stop_id, br.destination_stop_name, br.stop_count, br.walking_distance_km,
		       br.key_stop_names, br.all_stop_names, br.polyline_points, br.sample_departures,
		       br.frequency_text, br.operating_hours
		FROM journeys j
		JOIN bus_routes br ON br.id = j.route_id
		WHERE j.user_id = $1
		ORDER BY j.started_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list journeys: %w", err)
	}
	defer rows.Close()

	var journeys []Journey
	for rows.Next() {
		j, err := scanJourney(rows)
		if err != nil {
			return nil, err
		}
		journeys = append(journeys, j)
	}
	return journeys, rows.Err()
}

func (r *PostgresRepository) CreateJourney(ctx context.Context, j Journey) (Journey, error) {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO journeys (id, user_id, route_id, started_at, completed_at, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, j.ID, j.UserID, j.Route.ID, j.StartedAt, j.CompletedAt, string(j.Status))
	if err != nil {
		return Journey{}, fmt.Errorf("create journey: %w", err)
	}
	return j, nil
}

func (r *PostgresRepository) CompleteJourney(ctx context.Context, userID, journeyID string) (Journey, error) {
	row := r.pool.QueryRow(ctx, `
		WITH updated AS (
			UPDATE journeys
			SET status = 'completed', completed_at = COALESCE(completed_at, NOW())
			WHERE id = $1 AND user_id = $2
			RETURNING id, user_id, route_id, started_at, completed_at, status
		)
		SELECT u.id, u.user_id, u.started_at, u.completed_at, u.status,
		       br.id, br.city_id, br.bus_number, br.duration_minutes, br.boarding_stop_id, br.boarding_stop_name,
		       br.destination_stop_id, br.destination_stop_name, br.stop_count, br.walking_distance_km,
		       br.key_stop_names, br.all_stop_names, br.polyline_points, br.sample_departures,
		       br.frequency_text, br.operating_hours
		FROM updated u
		JOIN bus_routes br ON br.id = u.route_id
	`, journeyID, userID)

	j, err := scanJourney(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Journey{}, database.ErrNotFound
	}
	if err != nil {
		return Journey{}, fmt.Errorf("complete journey %s: %w", journeyID, err)
	}
	return j, nil
}

func scanJourney(scanner transit.RowScanner) (Journey, error) {
	var j Journey
	var statusStr string
	var rt transit.BusRoute
	var keyStopsRaw, allStopsRaw, polylineRaw, departuresRaw []byte

	if err := scanner.Scan(
		&j.ID, &j.UserID, &j.StartedAt, &j.CompletedAt, &statusStr,
		&rt.ID, &rt.CityID, &rt.BusNumber, &rt.DurationMinutes,
		&rt.BoardingStopID, &rt.BoardingStopName,
		&rt.DestinationStopID, &rt.DestinationStopName,
		&rt.StopCount, &rt.WalkingDistanceKm,
		&keyStopsRaw, &allStopsRaw, &polylineRaw, &departuresRaw,
		&rt.FrequencyText, &rt.OperatingHours,
	); err != nil {
		return Journey{}, err
	}

	j.Status = Status(statusStr)
	if err := transit.DecodeRouteJSON(&rt, keyStopsRaw, allStopsRaw, polylineRaw, departuresRaw); err != nil {
		return Journey{}, err
	}
	j.Route = rt
	return j, nil
}
