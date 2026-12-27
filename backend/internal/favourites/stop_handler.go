package favourites

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"yatrio/backend/internal/database"
	"yatrio/backend/internal/server"
	"yatrio/backend/internal/user"
)

type StopService struct {
	repo StopRepository
}

func NewStopService(repo StopRepository) *StopService {
	return &StopService{repo: repo}
}

func (s *StopService) Create(ctx context.Context, userID string, req CreateFavouriteStopRequest) (FavouriteStop, error) {
	name := strings.TrimSpace(req.StopName)
	if name == "" {
		return FavouriteStop{}, fmt.Errorf("%w: stopName is required", ErrValidation)
	}
	if req.Latitude == 0 && req.Longitude == 0 {
		return FavouriteStop{}, fmt.Errorf("%w: valid coordinates are required", ErrValidation)
	}
	osmType := strings.TrimSpace(req.OSMType)
	if osmType == "" {
		osmType = "node"
	}
	category := strings.TrimSpace(req.StopCategory)
	if category == "" {
		category = "bus_stop"
	}
	tags := req.Tags
	if tags == nil {
		tags = map[string]string{}
	}
	return s.repo.CreateStop(ctx, FavouriteStop{
		ID:           newID("fvs"),
		UserID:       userID,
		OSMID:        req.OSMID,
		OSMType:      osmType,
		StopName:     name,
		StopCategory: category,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		Tags:         tags,
	})
}

func (s *StopService) List(ctx context.Context, userID string) ([]FavouriteStop, error) {
	return s.repo.ListStopsByUser(ctx, userID)
}

func (s *StopService) Delete(ctx context.Context, userID, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: stop id is required", ErrValidation)
	}
	return s.repo.DeleteStop(ctx, userID, id)
}

type StopHandler struct {
	svc *StopService
}

func NewStopHandler(svc *StopService) *StopHandler {
	return &StopHandler{svc: svc}
}

func (h *StopHandler) List(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	stops, err := h.svc.List(r.Context(), u.ID)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "list_favourite_stops_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"stops": stops})
}

func (h *StopHandler) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	var req CreateFavouriteStopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	created, err := h.svc.Create(r.Context(), u.ID, req)
	if errors.Is(err, ErrValidation) {
		server.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if errors.Is(err, ErrDuplicateFavourite) {
		server.WriteError(w, http.StatusConflict, "duplicate_favourite_stop", "This bus stop is already in your favourites.")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "create_favourite_stop_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusCreated, created)
}

func (h *StopHandler) Delete(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	id := r.PathValue("id")
	err := h.svc.Delete(r.Context(), u.ID, id)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "favourite_stop_not_found", "favourite stop not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "delete_favourite_stop_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}
