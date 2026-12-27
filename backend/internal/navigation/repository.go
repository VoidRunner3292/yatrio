package navigation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
)

type Repository interface {
	Create(ctx context.Context, s Session) (Session, error)
	GetByID(ctx context.Context, userID, id string) (Session, error)
	Update(ctx context.Context, userID, id string, req UpdateSessionRequest) (Session, error)
	End(ctx context.Context, userID, id string) (Session, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, s Session) (Session, error) {
	stopsJSON, _ := json.Marshal(s.OrderedStops)
	var out Session
	var rawStops []byte
	err := r.pool.QueryRow(ctx, `
		INSERT INTO navigation_sessions (
			id, user_id, favourite_route_id, origin_name, origin_latitude, origin_longitude,
			destination_name, destination_latitude, destination_longitude,
			status, mode, current_stop_index, ordered_stops
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, user_id, favourite_route_id, origin_name, origin_latitude, origin_longitude,
		          destination_name, destination_latitude, destination_longitude,
		          status, mode, current_stop_index, ordered_stops, started_at, updated_at, ended_at
	`,
		s.ID, s.UserID, s.FavouriteRouteID,
		s.OriginName, s.OriginLatitude, s.OriginLongitude,
		s.DestinationName, s.DestinationLatitude, s.DestinationLongitude,
		s.Status, s.Mode, s.CurrentStopIndex, stopsJSON,
	).Scan(
		&out.ID, &out.UserID, &out.FavouriteRouteID,
		&out.OriginName, &out.OriginLatitude, &out.OriginLongitude,
		&out.DestinationName, &out.DestinationLatitude, &out.DestinationLongitude,
		&out.Status, &out.Mode, &out.CurrentStopIndex, &rawStops,
		&out.StartedAt, &out.UpdatedAt, &out.EndedAt,
	)
	if err != nil {
		return Session{}, fmt.Errorf("insert navigation session: %w", err)
	}
	_ = json.Unmarshal(rawStops, &out.OrderedStops)
	if out.OrderedStops == nil {
		out.OrderedStops = []OrderedStop{}
	}
	return out, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, userID, id string) (Session, error) {
	var out Session
	var rawStops []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, favourite_route_id, origin_name, origin_latitude, origin_longitude,
		       destination_name, destination_latitude, destination_longitude,
		       status, mode, current_stop_index, ordered_stops, started_at, updated_at, ended_at
		FROM navigation_sessions
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&out.ID, &out.UserID, &out.FavouriteRouteID,
		&out.OriginName, &out.OriginLatitude, &out.OriginLongitude,
		&out.DestinationName, &out.DestinationLatitude, &out.DestinationLongitude,
		&out.Status, &out.Mode, &out.CurrentStopIndex, &rawStops,
		&out.StartedAt, &out.UpdatedAt, &out.EndedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, database.ErrNotFound
	}
	if err != nil {
		return Session{}, fmt.Errorf("get navigation session: %w", err)
	}
	_ = json.Unmarshal(rawStops, &out.OrderedStops)
	if out.OrderedStops == nil {
		out.OrderedStops = []OrderedStop{}
	}
	return out, nil
}

func (r *PostgresRepository) Update(ctx context.Context, userID, id string, req UpdateSessionRequest) (Session, error) {
	existing, err := r.GetByID(ctx, userID, id)
	if err != nil {
		return Session{}, err
	}
	if req.Status != nil {
		existing.Status = *req.Status
	}
	if req.Mode != nil {
		existing.Mode = *req.Mode
	}
	if req.CurrentStopIndex != nil {
		existing.CurrentStopIndex = *req.CurrentStopIndex
	}
	if req.OrderedStops != nil {
		existing.OrderedStops = req.OrderedStops
	}
	stopsJSON, _ := json.Marshal(existing.OrderedStops)

	_, err = r.pool.Exec(ctx, `
		UPDATE navigation_sessions
		SET status = $1, mode = $2, current_stop_index = $3, ordered_stops = $4, updated_at = NOW()
		WHERE id = $5 AND user_id = $6
	`, existing.Status, existing.Mode, existing.CurrentStopIndex, stopsJSON, id, userID)
	if err != nil {
		return Session{}, fmt.Errorf("update navigation session: %w", err)
	}
	return r.GetByID(ctx, userID, id)
}

func (r *PostgresRepository) End(ctx context.Context, userID, id string) (Session, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE navigation_sessions
		SET status = 'completed', ended_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return Session{}, fmt.Errorf("end navigation session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return Session{}, database.ErrNotFound
	}
	return r.GetByID(ctx, userID, id)
}
