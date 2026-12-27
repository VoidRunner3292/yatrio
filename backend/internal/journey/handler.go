package journey

import (
	"encoding/json"
	"errors"
	"net/http"

	"yatrio/backend/internal/database"
	"yatrio/backend/internal/server"
	"yatrio/backend/internal/user"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	journeys, err := h.svc.ListJourneys(r.Context(), u.ID)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "journeys_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"journeys": journeys})
}

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	var req StartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RouteID == "" {
		server.WriteError(w, http.StatusBadRequest, "invalid_request", "routeId is required")
		return
	}

	j, err := h.svc.StartJourney(r.Context(), u.ID, req.RouteID)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "route_not_found", "bus route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "journey_start_error", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusCreated, j)
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	journeyID := r.PathValue("id")
	j, err := h.svc.CompleteJourney(r.Context(), u.ID, journeyID)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "journey_not_found", "journey not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "journey_complete_error", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, j)
}
