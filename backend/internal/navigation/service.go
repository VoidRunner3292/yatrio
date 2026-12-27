package navigation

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

func (s *Service) Start(ctx context.Context, userID string, req StartSessionRequest) (Session, error) {
	if strings.TrimSpace(req.OriginName) == "" || strings.TrimSpace(req.DestinationName) == "" {
		return Session{}, fmt.Errorf("%w: originName and destinationName are required", ErrValidation)
	}
	stops := req.OrderedStops
	if stops == nil {
		stops = []OrderedStop{}
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "demo" {
		mode = "live"
	}
	session := Session{
		ID:                   newID("nav"),
		UserID:               userID,
		FavouriteRouteID:     req.FavouriteRouteID,
		OriginName:           strings.TrimSpace(req.OriginName),
		OriginLatitude:       req.OriginLatitude,
		OriginLongitude:      req.OriginLongitude,
		DestinationName:      strings.TrimSpace(req.DestinationName),
		DestinationLatitude:  req.DestinationLatitude,
		DestinationLongitude: req.DestinationLongitude,
		Status:               "active",
		Mode:                 mode,
		CurrentStopIndex:     0,
		OrderedStops:         stops,
	}
	return s.repo.Create(ctx, session)
}

func (s *Service) GetByID(ctx context.Context, userID, id string) (Session, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *Service) Update(ctx context.Context, userID, id string, req UpdateSessionRequest) (Session, error) {
	if req.Status != nil {
		switch *req.Status {
		case "active", "paused", "completed", "cancelled":
		default:
			return Session{}, fmt.Errorf("%w: invalid status", ErrValidation)
		}
	}
	if req.Mode != nil {
		switch strings.ToLower(strings.TrimSpace(*req.Mode)) {
		case "live", "demo":
		default:
			return Session{}, fmt.Errorf("%w: invalid mode", ErrValidation)
		}
	}
	if req.CurrentStopIndex != nil && *req.CurrentStopIndex < 0 {
		return Session{}, fmt.Errorf("%w: currentStopIndex must be >= 0", ErrValidation)
	}
	return s.repo.Update(ctx, userID, id, req)
}

func (s *Service) End(ctx context.Context, userID, id string) (Session, error) {
	return s.repo.End(ctx, userID, id)
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
