package favourites

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
)

var ErrDuplicateFavourite = errors.New("favourite route already exists")

type Repository interface {
	Create(ctx context.Context, route FavouriteRoute) (FavouriteRoute, error)
	ListByUser(ctx context.Context, userID, query string) ([]FavouriteRoute, error)
	GetByID(ctx context.Context, userID, id string) (FavouriteRoute, error)
	Update(ctx context.Context, userID, id string, req UpdateFavouriteRequest) (FavouriteRoute, error)
	Delete(ctx context.Context, userID, id string) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, route FavouriteRoute) (FavouriteRoute, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return FavouriteRoute{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	prefsJSON, err := json.Marshal(route.Preferences)
	if err != nil {
		prefsJSON = []byte("{}")
	}

	var out FavouriteRoute
	var rawPrefs []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO favourite_routes (
			id, user_id, route_name, origin_name, origin_latitude, origin_longitude,
			destination_name, destination_latitude, destination_longitude,
			route_id, distance_meters, estimated_duration_seconds, preferences
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, user_id, route_name, origin_name, origin_latitude, origin_longitude,
		          destination_name, destination_latitude, destination_longitude,
		          route_id, distance_meters, estimated_duration_seconds, preferences,
		          created_at, updated_at
	`,
		route.ID, route.UserID, route.RouteName,
		route.OriginName, route.OriginLatitude, route.OriginLongitude,
		route.DestinationName, route.DestinationLatitude, route.DestinationLongitude,
		route.RouteID, route.DistanceMeters, route.EstimatedDurationSeconds, prefsJSON,
	).Scan(
		&out.ID, &out.UserID, &out.RouteName,
		&out.OriginName, &out.OriginLatitude, &out.OriginLongitude,
		&out.DestinationName, &out.DestinationLatitude, &out.DestinationLongitude,
		&out.RouteID, &out.DistanceMeters, &out.EstimatedDurationSeconds, &rawPrefs,
		&out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return FavouriteRoute{}, ErrDuplicateFavourite
		}
		return FavouriteRoute{}, fmt.Errorf("insert favourite route: %w", err)
	}

	_ = json.Unmarshal(rawPrefs, &out.Preferences)
	if out.Preferences == nil {
		out.Preferences = map[string]any{}
	}

	out.Stops = make([]RouteStop, 0, len(route.Stops))
	for _, stop := range route.Stops {
		_, err := tx.Exec(ctx, `
			INSERT INTO favourite_route_stops (
				id, favourite_route_id, stop_name, latitude, longitude, stop_order, osm_id
			) VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, stop.ID, out.ID, stop.StopName, stop.Latitude, stop.Longitude, stop.StopOrder, stop.OSMID)
		if err != nil {
			return FavouriteRoute{}, fmt.Errorf("insert favourite stop: %w", err)
		}
		stop.FavouriteRouteID = out.ID
		out.Stops = append(out.Stops, stop)
	}

	if err := tx.Commit(ctx); err != nil {
		return FavouriteRoute{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (r *PostgresRepository) ListByUser(ctx context.Context, userID, query string) ([]FavouriteRoute, error) {
	trimmed := strings.TrimSpace(query)
	var rows pgx.Rows
	var err error
	if trimmed == "" {
		rows, err = r.pool.Query(ctx, `
			SELECT id, user_id, route_name, origin_name, origin_latitude, origin_longitude,
			       destination_name, destination_latitude, destination_longitude,
			       route_id, distance_meters, estimated_duration_seconds, preferences,
			       created_at, updated_at
			FROM favourite_routes
			WHERE user_id = $1
			ORDER BY updated_at DESC
		`, userID)
	} else {
		pattern := "%" + strings.ToLower(trimmed) + "%"
		rows, err = r.pool.Query(ctx, `
			SELECT id, user_id, route_name, origin_name, origin_latitude, origin_longitude,
			       destination_name, destination_latitude, destination_longitude,
			       route_id, distance_meters, estimated_duration_seconds, preferences,
			       created_at, updated_at
			FROM favourite_routes
			WHERE user_id = $1
			  AND (LOWER(route_name) LIKE $2 OR LOWER(destination_name) LIKE $2 OR LOWER(origin_name) LIKE $2)
			ORDER BY updated_at DESC
		`, userID, pattern)
	}
	if err != nil {
		return nil, fmt.Errorf("query favourite routes: %w", err)
	}
	defer rows.Close()

	routes := make([]FavouriteRoute, 0)
	for rows.Next() {
		var item FavouriteRoute
		var rawPrefs []byte
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.RouteName,
			&item.OriginName, &item.OriginLatitude, &item.OriginLongitude,
			&item.DestinationName, &item.DestinationLatitude, &item.DestinationLongitude,
			&item.RouteID, &item.DistanceMeters, &item.EstimatedDurationSeconds, &rawPrefs,
			&item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan favourite route: %w", err)
		}
		_ = json.Unmarshal(rawPrefs, &item.Preferences)
		if item.Preferences == nil {
			item.Preferences = map[string]any{}
		}
		stops, err := r.loadStops(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		item.Stops = stops
		routes = append(routes, item)
	}
	return routes, rows.Err()
}

func (r *PostgresRepository) GetByID(ctx context.Context, userID, id string) (FavouriteRoute, error) {
	var item FavouriteRoute
	var rawPrefs []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, route_name, origin_name, origin_latitude, origin_longitude,
		       destination_name, destination_latitude, destination_longitude,
		       route_id, distance_meters, estimated_duration_seconds, preferences,
		       created_at, updated_at
		FROM favourite_routes
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&item.ID, &item.UserID, &item.RouteName,
		&item.OriginName, &item.OriginLatitude, &item.OriginLongitude,
		&item.DestinationName, &item.DestinationLatitude, &item.DestinationLongitude,
		&item.RouteID, &item.DistanceMeters, &item.EstimatedDurationSeconds, &rawPrefs,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return FavouriteRoute{}, database.ErrNotFound
	}
	if err != nil {
		return FavouriteRoute{}, fmt.Errorf("get favourite route: %w", err)
	}
	_ = json.Unmarshal(rawPrefs, &item.Preferences)
	if item.Preferences == nil {
		item.Preferences = map[string]any{}
	}
	stops, err := r.loadStops(ctx, item.ID)
	if err != nil {
		return FavouriteRoute{}, err
	}
	item.Stops = stops
	return item, nil
}

func (r *PostgresRepository) Update(ctx context.Context, userID, id string, req UpdateFavouriteRequest) (FavouriteRoute, error) {
	existing, err := r.GetByID(ctx, userID, id)
	if err != nil {
		return FavouriteRoute{}, err
	}

	if req.RouteName != nil && strings.TrimSpace(*req.RouteName) != "" {
		existing.RouteName = strings.TrimSpace(*req.RouteName)
	}
	if req.Preferences != nil {
		existing.Preferences = req.Preferences
	}
	prefsJSON, _ := json.Marshal(existing.Preferences)

	_, err = r.pool.Exec(ctx, `
		UPDATE favourite_routes
		SET route_name = $1, preferences = $2, updated_at = NOW()
		WHERE id = $3 AND user_id = $4
	`, existing.RouteName, prefsJSON, id, userID)
	if err != nil {
		return FavouriteRoute{}, fmt.Errorf("update favourite route: %w", err)
	}
	return r.GetByID(ctx, userID, id)
}

func (r *PostgresRepository) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM favourite_routes WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return fmt.Errorf("delete favourite route: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return database.ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) loadStops(ctx context.Context, favouriteRouteID string) ([]RouteStop, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, favourite_route_id, stop_name, latitude, longitude, stop_order, osm_id
		FROM favourite_route_stops
		WHERE favourite_route_id = $1
		ORDER BY stop_order ASC
	`, favouriteRouteID)
	if err != nil {
		return nil, fmt.Errorf("load favourite stops: %w", err)
	}
	defer rows.Close()

	stops := make([]RouteStop, 0)
	for rows.Next() {
		var s RouteStop
		if err := rows.Scan(
			&s.ID, &s.FavouriteRouteID, &s.StopName, &s.Latitude, &s.Longitude, &s.StopOrder, &s.OSMID,
		); err != nil {
			return nil, fmt.Errorf("scan favourite stop: %w", err)
		}
		stops = append(stops, s)
	}
	return stops, rows.Err()
}
