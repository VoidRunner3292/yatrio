package user

import (
	"encoding/json"
	"net/http"

	"yatrio/backend/internal/server"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	prefs, err := h.svc.GetPreferences(r.Context(), u.ID)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "preferences_error", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, map[string]any{
		"user":        u,
		"preferences": prefs,
	})
}

func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	var patch PreferencesPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	updated, err := h.svc.UpdatePreferences(r.Context(), u.ID, patch)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, "preferences_update_failed", err.Error())
		return
	}

	server.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) GetFavourites(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}

	favs, err := h.svc.GetFavourites(r.Context(), u.ID)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "favourites_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, favs)
}

func (h *Handler) AddFavouriteStop(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	stopID := r.PathValue("id")
	if err := h.svc.AddFavouriteStop(r.Context(), u.ID, stopID); err != nil {
		server.WriteError(w, http.StatusInternalServerError, "favourite_stop_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]string{"status": "saved", "stopId": stopID})
}

func (h *Handler) RemoveFavouriteStop(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	stopID := r.PathValue("id")
	if err := h.svc.RemoveFavouriteStop(r.Context(), u.ID, stopID); err != nil {
		server.WriteError(w, http.StatusInternalServerError, "favourite_stop_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]string{"status": "removed", "stopId": stopID})
}

func (h *Handler) AddFavouriteRoute(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	routeID := r.PathValue("id")
	if err := h.svc.AddFavouriteRoute(r.Context(), u.ID, routeID); err != nil {
		server.WriteError(w, http.StatusInternalServerError, "favourite_route_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]string{"status": "saved", "routeId": routeID})
}

func (h *Handler) RemoveFavouriteRoute(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		server.WriteError(w, http.StatusUnauthorized, "unauthorized", "user not authenticated")
		return
	}
	routeID := r.PathValue("id")
	if err := h.svc.RemoveFavouriteRoute(r.Context(), u.ID, routeID); err != nil {
		server.WriteError(w, http.StatusInternalServerError, "favourite_route_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]string{"status": "removed", "routeId": routeID})
}
