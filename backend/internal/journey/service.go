package journey

import (
	"context"
	"fmt"
	"time"

	"yatrio/backend/internal/transit"
)

type Service struct {
	repo    Repository
	transit *transit.Service
}

func NewService(repo Repository, transitSvc *transit.Service) *Service {
	return &Service{repo: repo, transit: transitSvc}
}

func (s *Service) ListJourneys(ctx context.Context, userID string) ([]Journey, error) {
	return s.repo.ListJourneys(ctx, userID)
}

func (s *Service) StartJourney(ctx context.Context, userID, routeID string) (Journey, error) {
	rt, err := s.transit.GetRouteByID(ctx, routeID)
	if err != nil {
		return Journey{}, err
	}

	now := time.Now().UTC()
	j := Journey{
		ID:        fmt.Sprintf("journey_%d", now.UnixNano()),
		UserID:    userID,
		Route:     rt,
		StartedAt: now,
		Status:    StatusActive,
	}
	return s.repo.CreateJourney(ctx, j)
}

func (s *Service) CompleteJourney(ctx context.Context, userID, journeyID string) (Journey, error) {
	return s.repo.CompleteJourney(ctx, userID, journeyID)
}
