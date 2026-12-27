package transit

import (
	"errors"
	"net/http"
	"strconv"

	"yatrio/backend/internal/database"
	"yatrio/backend/internal/server"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListCities(w http.ResponseWriter, r *http.Request) {
	cities, err := h.svc.ListCities(r.Context())
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "cities_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"cities": cities})
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func (h *Handler) SearchStops(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cityID := firstNonEmpty(q.Get("cityId"), q.Get("city_id"))
	query := q.Get("q")
	stops, err := h.svc.SearchStops(r.Context(), cityID, query)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "stops_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"stops": stops})
}

func (h *Handler) NearbyStops(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cityID := firstNonEmpty(q.Get("cityId"), q.Get("city_id"))
	stops, err := h.svc.GetNearbyStops(r.Context(), cityID)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "stops_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"stops": stops})
}

func (h *Handler) GetStop(w http.ResponseWriter, r *http.Request) {
	stopID := r.PathValue("id")
	stop, err := h.svc.GetStopByID(r.Context(), stopID)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "stop_not_found", "bus stop not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "stop_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, stop)
}

func (h *Handler) GetRoutes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cityID := firstNonEmpty(q.Get("cityId"), q.Get("city_id"))
	dest := q.Get("destination")
	routes, err := h.svc.GetRoutes(r.Context(), cityID, dest)
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "routes_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{"routes": routes})
}

func (h *Handler) GetRoute(w http.ResponseWriter, r *http.Request) {
	routeID := r.PathValue("id")
	route, err := h.svc.GetRouteByID(r.Context(), routeID)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "route_not_found", "bus route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "route_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, route)
}

func (h *Handler) GetRouteStatus(w http.ResponseWriter, r *http.Request) {
	routeID := r.PathValue("id")
	step := 0
	if raw := r.URL.Query().Get("step"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			step = parsed
		}
	}

	status, err := h.svc.GetLiveBusStatus(r.Context(), routeID, step)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "route_not_found", "bus route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "status_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, status)
}

func (h *Handler) GetRouteSchedule(w http.ResponseWriter, r *http.Request) {
	routeID := r.PathValue("id")
	route, err := h.svc.GetRouteByID(r.Context(), routeID)
	if errors.Is(err, database.ErrNotFound) {
		server.WriteError(w, http.StatusNotFound, "route_not_found", "bus route not found")
		return
	}
	if err != nil {
		server.WriteError(w, http.StatusInternalServerError, "schedule_error", err.Error())
		return
	}
	server.WriteJSON(w, http.StatusOK, map[string]any{
		"routeId":          route.ID,
		"busNumber":        route.BusNumber,
		"frequencyText":    route.FrequencyText,
		"operatingHours":   route.OperatingHours,
		"sampleDepartures": route.SampleDepartures,
	})
}
