package navigation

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

func (h *Handler) Start(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	var req StartSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	created, err := h.svc.Start(r.Context(), u.ID, req)
	if errors.Is(err, ErrValidation) {
		server.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "navigation_start_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusCreated, created)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	s, err := h.svc.GetByID(r.Context(), u.ID, r.PathValue("id"))
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "session_not_found", "navigation session not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "navigation_get_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, s)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	var req UpdateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	updated, err := h.svc.Update(r.Context(), u.ID, r.PathValue("id"), req)
	if errors.Is(err, ErrValidation) {
		server.WriteError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "session_not_found", "navigation session not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "navigation_update_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) End(w http.ResponseWriter, r *http.Request) {
	u, ok := user.FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	ended, err := h.svc.End(r.Context(), u.ID, r.PathValue("id"))
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "session_not_found", "navigation session not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "navigation_end_failed", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, ended)
}
