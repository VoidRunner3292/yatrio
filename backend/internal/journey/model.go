package journey

import (
	"time"

	"yatrio/backend/internal/transit"
)

// Status represents whether a journey is active or completed.
type Status string

const (
	StatusActive    Status = "active"
	StatusCompleted Status = "completed"
)

// Journey represents an active or completed bus journey for a user.
type Journey struct {
	ID          string           `json:"id"`
	UserID      string           `json:"userId"`
	Route       transit.BusRoute `json:"route"`
	StartedAt   time.Time        `json:"startedAt"`
	CompletedAt *time.Time       `json:"completedAt,omitempty"`
	Status      Status           `json:"status"`
}

// StartRequest is the payload for starting a new journey.
type StartRequest struct {
	RouteID string `json:"routeId"`
}
