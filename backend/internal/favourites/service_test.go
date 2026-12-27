package favourites

import (
	"context"
	"errors"
	"strings"
	"testing"

	"yatrio/backend/internal/database"
)

type memoryRepo struct {
	items map[string]FavouriteRoute
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{items: make(map[string]FavouriteRoute)}
}

func (m *memoryRepo) Create(_ context.Context, r FavouriteRoute) (FavouriteRoute, error) {
	for _, existing := range m.items {
		if existing.UserID == r.UserID &&
			existing.OriginLatitude == r.OriginLatitude &&
			existing.DestinationLatitude == r.DestinationLatitude {
			return FavouriteRoute{}, ErrDuplicateFavourite
		}
	}
	m.items[r.ID] = r
	return r, nil
}

func (m *memoryRepo) ListByUser(_ context.Context, userID, query string) ([]FavouriteRoute, error) {
	out := make([]FavouriteRoute, 0)
	for _, r := range m.items {
		if r.UserID != userID {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(r.RouteName), strings.ToLower(query)) {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func (m *memoryRepo) GetByID(_ context.Context, userID, id string) (FavouriteRoute, error) {
	r, ok := m.items[id]
	if !ok || r.UserID != userID {
		return FavouriteRoute{}, database.ErrNotFound
	}
	return r, nil
}

func (m *memoryRepo) Update(_ context.Context, userID, id string, req UpdateFavouriteRequest) (FavouriteRoute, error) {
	r, ok := m.items[id]
	if !ok || r.UserID != userID {
		return FavouriteRoute{}, database.ErrNotFound
	}
	if req.RouteName != nil {
		r.RouteName = *req.RouteName
	}
	m.items[id] = r
	return r, nil
}

func (m *memoryRepo) Delete(_ context.Context, userID, id string) error {
	r, ok := m.items[id]
	if !ok || r.UserID != userID {
		return database.ErrNotFound
	}
	delete(m.items, id)
	return nil
}

func TestFavouriteService_CRUDAndIsolation(t *testing.T) {
	svc := NewService(newMemoryRepo())
	ctx := context.Background()

	created, err := svc.Create(ctx, "user-1", CreateFavouriteRequest{
		RouteName:            "Home to College",
		OriginName:           "MP Nagar",
		OriginLatitude:       23.2332,
		OriginLongitude:      77.4343,
		DestinationName:      "SIRT College",
		DestinationLatitude:  23.2712,
		DestinationLongitude: 77.4981,
		DistanceMeters:       8400,
		Stops: []RouteStop{
			{StopName: "MP Nagar", Latitude: 23.2332, Longitude: 77.4343},
			{StopName: "SIRT College", Latitude: 23.2712, Longitude: 77.4981},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if len(created.Stops) != 2 {
		t.Fatalf("expected 2 stops, got %d", len(created.Stops))
	}

	// Duplicate prevention
	_, err = svc.Create(ctx, "user-1", CreateFavouriteRequest{
		OriginName:           "MP Nagar",
		OriginLatitude:       23.2332,
		OriginLongitude:      77.4343,
		DestinationName:      "SIRT College",
		DestinationLatitude:  23.2712,
		DestinationLongitude: 77.4981,
	})
	if !errors.Is(err, ErrDuplicateFavourite) {
		t.Fatalf("expected ErrDuplicateFavourite, got %v", err)
	}

	// User isolation
	if _, err := svc.GetByID(ctx, "user-2", created.ID); !errors.Is(err, database.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for another user, got %v", err)
	}

	// Update
	newName := "Morning College Bus"
	updated, err := svc.Update(ctx, "user-1", created.ID, UpdateFavouriteRequest{RouteName: &newName})
	if err != nil || updated.RouteName != newName {
		t.Fatalf("update failed: %v", err)
	}

	// Delete
	if err := svc.Delete(ctx, "user-1", created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}
