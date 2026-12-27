package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yatrio/backend/internal/database"
)

// Repository defines persistence operations for users, preferences, and favourites.
type Repository interface {
	UpsertUser(ctx context.Context, u AppUser) (AppUser, error)
	GetUserByID(ctx context.Context, userID string) (AppUser, error)
	GetPreferences(ctx context.Context, userID string) (Preferences, error)
	UpdatePreferences(ctx context.Context, prefs Preferences) (Preferences, error)
	GetFavourites(ctx context.Context, userID string) (Favourites, error)
	AddFavouriteStop(ctx context.Context, userID, stopID string) error
	RemoveFavouriteStop(ctx context.Context, userID, stopID string) error
	AddFavouriteRoute(ctx context.Context, userID, routeID string) error
	RemoveFavouriteRoute(ctx context.Context, userID, routeID string) error
}

// PostgresRepository implements Repository backed by cloud PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) UpsertUser(ctx context.Context, u AppUser) (AppUser, error) {
	var out AppUser
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, name, email, auth_provider)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			email = EXCLUDED.email,
			auth_provider = EXCLUDED.auth_provider,
			updated_at = NOW()
		RETURNING id, name, email, auth_provider, created_at, updated_at
	`, u.ID, u.Name, u.Email, u.AuthProvider).Scan(
		&out.ID, &out.Name, &out.Email, &out.AuthProvider, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return AppUser{}, fmt.Errorf("upsert user: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO user_preferences (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, out.ID)
	if err != nil {
		return AppUser{}, fmt.Errorf("ensure default preferences: %w", err)
	}

	return out, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, userID string) (AppUser, error) {
	var out AppUser
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, auth_provider, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID).Scan(&out.ID, &out.Name, &out.Email, &out.AuthProvider, &out.CreatedAt, &out.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return AppUser{}, database.ErrNotFound
	}
	if err != nil {
		return AppUser{}, fmt.Errorf("get user: %w", err)
	}
	return out, nil
}

func (r *PostgresRepository) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	var p Preferences
	err := r.pool.QueryRow(ctx, `
		SELECT user_id, onboarding_completed, selected_city_id, language_code,
		       notifications_enabled, voice_assistant_enabled, battery_saver_enabled, updated_at
		FROM user_preferences
		WHERE user_id = $1
	`, userID).Scan(
		&p.UserID, &p.OnboardingCompleted, &p.SelectedCityID, &p.LanguageCode,
		&p.NotificationsEnabled, &p.VoiceAssistantEnabled, &p.BatterySaverEnabled, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Preferences{}, database.ErrNotFound
	}
	if err != nil {
		return Preferences{}, fmt.Errorf("get preferences: %w", err)
	}
	return p, nil
}

func (r *PostgresRepository) UpdatePreferences(ctx context.Context, prefs Preferences) (Preferences, error) {
	var p Preferences
	err := r.pool.QueryRow(ctx, `
		INSERT INTO user_preferences (
			user_id, onboarding_completed, selected_city_id, language_code,
			notifications_enabled, voice_assistant_enabled, battery_saver_enabled, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			onboarding_completed = EXCLUDED.onboarding_completed,
			selected_city_id = EXCLUDED.selected_city_id,
			language_code = EXCLUDED.language_code,
			notifications_enabled = EXCLUDED.notifications_enabled,
			voice_assistant_enabled = EXCLUDED.voice_assistant_enabled,
			battery_saver_enabled = EXCLUDED.battery_saver_enabled,
			updated_at = NOW()
		RETURNING user_id, onboarding_completed, selected_city_id, language_code,
		          notifications_enabled, voice_assistant_enabled, battery_saver_enabled, updated_at
	`, prefs.UserID, prefs.OnboardingCompleted, prefs.SelectedCityID, prefs.LanguageCode,
		prefs.NotificationsEnabled, prefs.VoiceAssistantEnabled, prefs.BatterySaverEnabled,
	).Scan(
		&p.UserID, &p.OnboardingCompleted, &p.SelectedCityID, &p.LanguageCode,
		&p.NotificationsEnabled, &p.VoiceAssistantEnabled, &p.BatterySaverEnabled, &p.UpdatedAt,
	)
	if err != nil {
		return Preferences{}, fmt.Errorf("update preferences: %w", err)
	}
	return p, nil
}

func (r *PostgresRepository) GetFavourites(ctx context.Context, userID string) (Favourites, error) {
	favs := Favourites{
		SavedStopIDs:  []string{},
		SavedRouteIDs: []string{},
	}

	stopRows, err := r.pool.Query(ctx, `
		SELECT stop_id FROM user_favourite_stops WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return favs, fmt.Errorf("list favourite stops: %w", err)
	}
	defer stopRows.Close()
	for stopRows.Next() {
		var id string
		if err := stopRows.Scan(&id); err != nil {
			return favs, err
		}
		favs.SavedStopIDs = append(favs.SavedStopIDs, id)
	}
	if err := stopRows.Err(); err != nil {
		return favs, err
	}

	routeRows, err := r.pool.Query(ctx, `
		SELECT route_id FROM user_favourite_routes WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return favs, fmt.Errorf("list favourite routes: %w", err)
	}
	defer routeRows.Close()
	for routeRows.Next() {
		var id string
		if err := routeRows.Scan(&id); err != nil {
			return favs, err
		}
		favs.SavedRouteIDs = append(favs.SavedRouteIDs, id)
	}
	return favs, routeRows.Err()
}

func (r *PostgresRepository) AddFavouriteStop(ctx context.Context, userID, stopID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_favourite_stops (user_id, stop_id) VALUES ($1, $2)
		ON CONFLICT (user_id, stop_id) DO NOTHING
	`, userID, stopID)
	return err
}

func (r *PostgresRepository) RemoveFavouriteStop(ctx context.Context, userID, stopID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM user_favourite_stops WHERE user_id = $1 AND stop_id = $2
	`, userID, stopID)
	return err
}

func (r *PostgresRepository) AddFavouriteRoute(ctx context.Context, userID, routeID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_favourite_routes (user_id, route_id) VALUES ($1, $2)
		ON CONFLICT (user_id, route_id) DO NOTHING
	`, userID, routeID)
	return err
}

func (r *PostgresRepository) RemoveFavouriteRoute(ctx context.Context, userID, routeID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM user_favourite_routes WHERE user_id = $1 AND route_id = $2
	`, userID, routeID)
	return err
}
