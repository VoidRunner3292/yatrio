package navigation

import (
	"context"
	"errors"
	"testing"

	"yatrio/backend/internal/database"
)

type memNavRepo struct {
	sessions map[string]Session
}

func (m *memNavRepo) Create(_ context.Context, s Session) (Session, error) {
	m.sessions[s.ID] = s
	return s, nil
}

func (m *memNavRepo) GetByID(_ context.Context, userID, id string) (Session, error) {
	s, ok := m.sessions[id]
	if !ok || s.UserID != userID {
		return Session{}, database.ErrNotFound
	}
	return s, nil
}

func (m *memNavRepo) Update(_ context.Context, userID, id string, req UpdateSessionRequest) (Session, error) {
	s, ok := m.sessions[id]
	if !ok || s.UserID != userID {
		return Session{}, database.ErrNotFound
	}
	if req.Status != nil {
		s.Status = *req.Status
	}
	if req.CurrentStopIndex != nil {
		s.CurrentStopIndex = *req.CurrentStopIndex
	}
	m.sessions[id] = s
	return s, nil
}

func (m *memNavRepo) End(_ context.Context, userID, id string) (Session, error) {
	s, ok := m.sessions[id]
	if !ok || s.UserID != userID {
		return Session{}, database.ErrNotFound
	}
	s.Status = "completed"
	m.sessions[id] = s
	return s, nil
}

func TestNavigationService_Lifecycle(t *testing.T) {
	svc := NewService(&memNavRepo{sessions: make(map[string]Session)})
	ctx := context.Background()

	s, err := svc.Start(ctx, "user-1", StartSessionRequest{
		OriginName:           "Stop A",
		OriginLatitude:       23.23,
		OriginLongitude:      77.41,
		DestinationName:      "Stop B",
		DestinationLatitude:  23.25,
		DestinationLongitude: 77.45,
		OrderedStops: []OrderedStop{
			{StopName: "Stop A", Latitude: 23.23, Longitude: 77.41, StopOrder: 1},
			{StopName: "Stop B", Latitude: 23.25, Longitude: 77.45, StopOrder: 2},
		},
	})
	if err != nil {
		t.Fatalf("start error: %v", err)
	}

	idx := 1
	updated, err := svc.Update(ctx, "user-1", s.ID, UpdateSessionRequest{CurrentStopIndex: &idx})
	if err != nil || updated.CurrentStopIndex != 1 {
		t.Fatalf("update failed: %v", err)
	}

	badStatus := "invalid"
	if _, err := svc.Update(ctx, "user-1", s.ID, UpdateSessionRequest{Status: &badStatus}); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}

	ended, err := svc.End(ctx, "user-1", s.ID)
	if err != nil || ended.Status != "completed" {
		t.Fatalf("end failed: %v", err)
	}
}
