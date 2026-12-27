package user

import (
	"context"
	"errors"
	"fmt"

	"yatrio/backend/internal/database"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) EnsureUser(ctx context.Context, u AppUser) (AppUser, error) {
	return s.repo.UpsertUser(ctx, u)
}

func (s *Service) GetByID(ctx context.Context, userID string) (AppUser, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *Service) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	prefs, err := s.repo.GetPreferences(ctx, userID)
	if errors.Is(err, database.ErrNotFound) {
		return Preferences{
			UserID:                userID,
			SelectedCityID:        "delhi",
			LanguageCode:          "en",
			NotificationsEnabled:  true,
			VoiceAssistantEnabled: true,
			BatterySaverEnabled:   true,
		}, nil
	}
	return prefs, err
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, patch PreferencesPatch) (Preferences, error) {
	current, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return Preferences{}, err
	}

	if patch.OnboardingCompleted != nil {
		current.OnboardingCompleted = *patch.OnboardingCompleted
	}
	if patch.SelectedCityID != nil && *patch.SelectedCityID != "" {
		current.SelectedCityID = *patch.SelectedCityID
	}
	if patch.LanguageCode != nil {
		if *patch.LanguageCode != "en" && *patch.LanguageCode != "hi" {
			return Preferences{}, fmt.Errorf("unsupported languageCode: %s", *patch.LanguageCode)
		}
		current.LanguageCode = *patch.LanguageCode
	}
	if patch.NotificationsEnabled != nil {
		current.NotificationsEnabled = *patch.NotificationsEnabled
	}
	if patch.VoiceAssistantEnabled != nil {
		current.VoiceAssistantEnabled = *patch.VoiceAssistantEnabled
	}
	if patch.BatterySaverEnabled != nil {
		current.BatterySaverEnabled = *patch.BatterySaverEnabled
	}

	return s.repo.UpdatePreferences(ctx, current)
}

func (s *Service) GetFavourites(ctx context.Context, userID string) (Favourites, error) {
	return s.repo.GetFavourites(ctx, userID)
}

func (s *Service) AddFavouriteStop(ctx context.Context, userID, stopID string) error {
	return s.repo.AddFavouriteStop(ctx, userID, stopID)
}

func (s *Service) RemoveFavouriteStop(ctx context.Context, userID, stopID string) error {
	return s.repo.RemoveFavouriteStop(ctx, userID, stopID)
}

func (s *Service) AddFavouriteRoute(ctx context.Context, userID, routeID string) error {
	return s.repo.AddFavouriteRoute(ctx, userID, routeID)
}

func (s *Service) RemoveFavouriteRoute(ctx context.Context, userID, routeID string) error {
	return s.repo.RemoveFavouriteRoute(ctx, userID, routeID)
}
