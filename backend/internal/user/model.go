package user

import (
	"context"
	"time"
)

type contextKey string

const userContextKey contextKey = "yatrio_auth_user"

// WithContext attaches an authenticated AppUser to the request context.
func WithContext(ctx context.Context, u AppUser) context.Context {
	return context.WithValue(ctx, userContextKey, u)
}

// FromContext retrieves the authenticated AppUser from the request context.
func FromContext(ctx context.Context) (AppUser, bool) {
	u, ok := ctx.Value(userContextKey).(AppUser)
	return u, ok
}

// AppUser represents an authenticated Yatrio user.
type AppUser struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	AuthProvider string    `json:"authProvider"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// Preferences stores user-level app settings in cloud PostgreSQL.
type Preferences struct {
	UserID                string    `json:"userId"`
	OnboardingCompleted   bool      `json:"onboardingCompleted"`
	SelectedCityID        string    `json:"selectedCityId"`
	LanguageCode          string    `json:"languageCode"`
	NotificationsEnabled  bool      `json:"notificationsEnabled"`
	VoiceAssistantEnabled bool      `json:"voiceAssistantEnabled"`
	BatterySaverEnabled   bool      `json:"batterySaverEnabled"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// PreferencesPatch represents partial updates to user preferences.
type PreferencesPatch struct {
	OnboardingCompleted   *bool   `json:"onboardingCompleted"`
	SelectedCityID        *string `json:"selectedCityId"`
	LanguageCode          *string `json:"languageCode"`
	NotificationsEnabled  *bool   `json:"notificationsEnabled"`
	VoiceAssistantEnabled *bool   `json:"voiceAssistantEnabled"`
	BatterySaverEnabled   *bool   `json:"batterySaverEnabled"`
}

// Favourites holds a user's saved stop IDs and route IDs.
type Favourites struct {
	SavedStopIDs  []string `json:"savedStopIds"`
	SavedRouteIDs []string `json:"savedRouteIds"`
}
