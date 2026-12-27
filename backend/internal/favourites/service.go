package favourites

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var ErrValidation = errors.New("validation error")

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID string, req CreateFavouriteRequest) (FavouriteRoute, error) {
	originName := strings.TrimSpace(req.OriginName)
	destName := strings.TrimSpace(req.DestinationName)
	if originName == "" || destName == "" {
		return FavouriteRoute{}, fmt.Errorf("%w: originName and destinationName are required", ErrValidation)
	}
	if req.OriginLatitude == 0 && req.OriginLongitude == 0 {
		return FavouriteRoute{}, fmt.Errorf("%w: valid origin coordinates are required", ErrValidation)
	}
	if req.DestinationLatitude == 0 && req.DestinationLongitude == 0 {
		return FavouriteRoute{}, fmt.Errorf("%w: valid destination coordinates are required", ErrValidation)
	}

	routeName := strings.TrimSpace(req.RouteName)
	if routeName == "" {
		routeName = fmt.Sprintf("%s to %s", originName, destName)
	}

	prefs := req.Preferences
	if prefs == nil {
		prefs = map[string]any{}
	}

	stops := make([]RouteStop, 0, len(req.Stops))
	for i, stop := range req.Stops {
		stopName := strings.TrimSpace(stop.StopName)
		if stopName == "" {
			stopName = fmt.Sprintf("Stop %d", i+1)
		}
		order := stop.StopOrder
		if order <= 0 {
			order = i + 1
		}
		stops = append(stops, RouteStop{
			ID:        newID("frs"),
			StopName:  stopName,
			Latitude:  stop.Latitude,
			Longitude: stop.Longitude,
			StopOrder: order,
			OSMID:     stop.OSMID,
		})
	}

	route := FavouriteRoute{
		ID:                       newID("fav"),
		UserID:                   userID,
		RouteName:                routeName,
		OriginName:               originName,
		OriginLatitude:           req.OriginLatitude,
		OriginLongitude:          req.OriginLongitude,
		DestinationName:          destName,
		DestinationLatitude:      req.DestinationLatitude,
		DestinationLongitude:     req.DestinationLongitude,
		RouteID:                  req.RouteID,
		DistanceMeters:           req.DistanceMeters,
		EstimatedDurationSeconds: req.EstimatedDurationSeconds,
		Preferences:              prefs,
		Stops:                    stops,
	}

	return s.repo.Create(ctx, route)
}

func (s *Service) List(ctx context.Context, userID, query string) ([]FavouriteRoute, error) {
	return s.repo.ListByUser(ctx, userID, query)
}

func (s *Service) GetByID(ctx context.Context, userID, id string) (FavouriteRoute, error) {
	if strings.TrimSpace(id) == "" {
		return FavouriteRoute{}, fmt.Errorf("%w: route id is required", ErrValidation)
	}
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Update(ctx context.Context, userID, id string, req UpdateFavouriteRequest) (FavouriteRoute, error) {
	if strings.TrimSpace(id) == "" {
		return FavouriteRoute{}, fmt.Errorf("%w: route id is required", ErrValidation)
	}
	if req.RouteName != nil && strings.TrimSpace(*req.RouteName) == "" {
		return FavouriteRoute{}, fmt.Errorf("%w: routeName cannot be empty", ErrValidation)
	}
	return s.repo.Update(ctx, userID, id, req)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: route id is required", ErrValidation)
	}
	return s.repo.Delete(ctx, userID, id)
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
