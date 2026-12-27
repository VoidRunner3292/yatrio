package favourites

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

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	var req CreateFavouriteRequest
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
		server.WriteError(w, http.StatusConflict, "duplicate_favourite", "This route is already in your favourites.")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "create_favourite_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	query := r.URL.Query().Get("q")
	items, err := h.svc.List(r.Context(), u.ID, query)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "list_favourites_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, map[string]any{"routes": items})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	id := r.PathValue("id")
	item, err := h.svc.GetByID(r.Context(), u.ID, id)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "favourite_not_found", "favourite route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "get_favourite_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	var req UpdateFavouriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	id := r.PathValue("id")
	updated, err := h.svc.Update(r.Context(), u.ID, id, req)
	if errors.Is(err, ErrValidation) {
		server.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "favourite_not_found", "favourite route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "update_favourite_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	id := r.PathValue("id")
	err := h.svc.Delete(r.Context(), u.ID, id)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "favourite_not_found", "favourite route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "delete_favourite_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})
}
