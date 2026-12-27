package favourites

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
)

type StopRepository interface {
	CreateStop(ctx context.Context, stop FavouriteStop) (FavouriteStop, error)
	ListStopsByUser(ctx context.Context, userID string) ([]FavouriteStop, error)
	DeleteStop(ctx context.Context, userID, id string) error
}

type PostgresStopRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresStopRepository(pool *pgxpool.Pool) *PostgresStopRepository {
	return &PostgresStopRepository{pool: pool}
}

func (r *PostgresStopRepository) CreateStop(ctx context.Context, stop FavouriteStop) (FavouriteStop, error) {
	tagsJSON, _ := json.Marshal(stop.Tags)
	var out FavouriteStop
	var rawTags []byte
	err := r.pool.QueryRow(ctx, `
		INSERT INTO favourite_osm_stops (
			id, user_id, osm_id, osm_type, stop_name, stop_category, latitude, longitude, tags
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, user_id, osm_id, osm_type, stop_name, stop_category, latitude, longitude, tags, created_at
	`,
		stop.ID, stop.UserID, stop.OSMID, stop.OSMType, stop.StopName,
		stop.StopCategory, stop.Latitude, stop.Longitude, tagsJSON,
	).Scan(
		&out.ID, &out.UserID, &out.OSMID, &out.OSMType, &out.StopName,
		&out.StopCategory, &out.Latitude, &out.Longitude, &rawTags, &out.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return FavouriteStop{}, ErrDuplicateFavourite
		}
		return FavouriteStop{}, fmt.Errorf("insert favourite stop: %w", err)
	}
	_ = json.Unmarshal(rawTags, &out.Tags)
	if out.Tags == nil {
		out.Tags = map[string]string{}
	}
	return out, nil
}

func (r *PostgresStopRepository) ListStopsByUser(ctx context.Context, userID string) ([]FavouriteStop, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, osm_id, osm_type, stop_name, stop_category, latitude, longitude, tags, created_at
		FROM favourite_osm_stops
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query favourite stops: %w", err)
	}
	defer rows.Close()

	stops := make([]FavouriteStop, 0)
	for rows.Next() {
		var s FavouriteStop
		var rawTags []byte
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.OSMID, &s.OSMType, &s.StopName,
			&s.StopCategory, &s.Latitude, &s.Longitude, &rawTags, &s.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan favourite stop: %w", err)
		}
		_ = json.Unmarshal(rawTags, &s.Tags)
		if s.Tags == nil {
			s.Tags = map[string]string{}
		}
		stops = append(stops, s)
	}
	return stops, rows.Err()
}

func (r *PostgresStopRepository) DeleteStop(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM favourite_osm_stops WHERE id = $1 AND user_id = $2
	`, strings.TrimSpace(id), userID)
	if err != nil {
		return fmt.Errorf("delete favourite stop: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return database.ErrNotFound
	}
	return nil
}
