package osm

import (
	"net/http"
	"strconv"

	"yatrio/backend/internal/server"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) SearchPlaces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		server.WriteError(w, http.StatusBadRequest, "missing_query", "query parameter q is required")
		return
	}
	city := r.URL.Query().Get("city")

	places, err := h.svc.SearchPlaces(r.Context(), q, city)
	if err != nil {
		server.WriteError(w, http.StatusBadGateway, "osm_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"places": places})
}

func (h *Handler) NearbyStops(w http.ResponseWriter, r *http.Request) {
	latParam := r.URL.Query().Get("latitude")
	if latParam == "" {
		latParam = r.URL.Query().Get("lat")
	}
	lat, err := strconv.ParseFloat(latParam, 64)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_lat", "valid lat/latitude query parameter is required")
		return
	}
	lngParam := r.URL.Query().Get("longitude")
	if lngParam == "" {
		lngParam = r.URL.Query().Get("lon")
	}
	if lngParam == "" {
		lngParam = r.URL.Query().Get("lng")
	}
	lng, err := strconv.ParseFloat(lngParam, 64)
	if err != nil {
		server.WriteError(w, http.StatusBadRequest, "invalid_lng", "valid lng/lon/longitude query parameter is required")
		return
	}

	radius := 1500
	if raw := r.URL.Query().Get("radius"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			radius = parsed
		}
	}

	stops, err := h.svc.NearbyStops(r.Context(), lat, lng, radius)
	if err != nil {
		server.WriteError(w, http.StatusBadGateway, "osm_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"stops": stops})
}
