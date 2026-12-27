package transit_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"yatrio/backend/internal/database"
	"yatrio/backend/internal/transit"
)

type mockRepo struct {
	cities []transit.City
	stops  []transit.BusStop
	routes []transit.BusRoute
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		cities: []transit.City{
			{ID: "bhopal", Name: "Bhopal", State: "Madhya Pradesh", IsAvailable: true},
			{ID: "indore", Name: "Coming Soon:", State: "Indore, Jabalpur...", IsAvailable: false},
		},
		stops: []transit.BusStop{
			{ID: "manit", CityID: "bhopal", Name: "MANIT", Area: "Link Road No. 3", DistanceFromUserKm: 3.6, IsLandmark: true},
			{ID: "lalghati", CityID: "bhopal", Name: "Lalghati", Area: "VIP Road Junction", DistanceFromUserKm: 0.4},
			{ID: "new_market", CityID: "bhopal", Name: "New Market", Area: "TT Nagar", DistanceFromUserKm: 0.7},
			{ID: "bhel", CityID: "bhopal", Name: "BHEL", Area: "Piplani", DistanceFromUserKm: 1.8},
			{ID: "habibganj", CityID: "bhopal", Name: "Habibganj", Area: "Rani Kamalapati", DistanceFromUserKm: 1.5},
			{ID: "mp_nagar", CityID: "bhopal", Name: "MP Nagar", Area: "Zone-1", DistanceFromUserKm: 0.9},
			{ID: "kolar_road", CityID: "bhopal", Name: "Kolar Road", Area: "Kolar", DistanceFromUserKm: 4.9},
		},
		routes: []transit.BusRoute{
			{
				ID: "route_12a", CityID: "bhopal", BusNumber: "12A", DurationMinutes: 32,
				DestinationStopID: "manit", DestinationStopName: "MANIT", StopCount: 12,
				KeyStopNames: []string{"Lalghati", "Bhopal Talkies", "Patrakar Colony", "MANIT"},
				AllStopNames: []string{"Lalghati", "Bhopal Talkies", "New Market", "MANIT"},
			},
			{
				ID: "route_21", CityID: "bhopal", BusNumber: "21", DurationMinutes: 35,
				DestinationStopID: "manit", DestinationStopName: "MANIT", StopCount: 14,
				KeyStopNames: []string{"BHEL", "Board Office", "New Market", "MANIT"},
				AllStopNames: []string{"BHEL", "New Market", "MANIT"},
			},
		},
	}
}

func (m *mockRepo) ListCities(_ context.Context) ([]transit.City, error) { return m.cities, nil }
func (m *mockRepo) ListStops(_ context.Context, _ string) ([]transit.BusStop, error) {
	return m.stops, nil
}
func (m *mockRepo) GetStopByID(_ context.Context, id string) (transit.BusStop, error) {
	for _, s := range m.stops {
		if s.ID == id {
			return s, nil
		}
	}
	return transit.BusStop{}, database.ErrNotFound
}
func (m *mockRepo) ListRoutes(_ context.Context, _ string) ([]transit.BusRoute, error) {
	return m.routes, nil
}
func (m *mockRepo) GetRouteByID(_ context.Context, id string) (transit.BusRoute, error) {
	for _, r := range m.routes {
		if r.ID == id {
			return r, nil
		}
	}
	return transit.BusRoute{}, database.ErrNotFound
}

func TestServiceAndHandler(t *testing.T) {
	svc := transit.NewService(newMockRepo())
	h := transit.NewHandler(svc)
	ctx := context.Background()

	stops, err := svc.SearchStops(ctx, "bhopal", "")
	if err != nil || len(stops) != 6 {
		t.Fatalf("expected 6 default stops, got %d (err=%v)", len(stops), err)
	}

	routes, err := svc.GetRoutes(ctx, "bhopal", "MANIT")
	if err != nil || len(routes) != 2 {
		t.Fatalf("expected 2 MANIT routes, got %d (err=%v)", len(routes), err)
	}

	kolar, err := svc.GetRoutes(ctx, "bhopal", "Kolar Road")
	if err != nil || len(kolar) != 0 {
		t.Fatalf("expected 0 Kolar routes, got %d (err=%v)", len(kolar), err)
	}

	status, err := svc.GetLiveBusStatus(ctx, "route_12a", 1)
	if err != nil || !strings.Contains(status.NextStopName, "Patrakar") {
		t.Fatalf("unexpected live status: %+v (err=%v)", status, err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routes?destination=MANIT", nil)
	rec := httptest.NewRecorder()
	h.GetRoutes(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp struct {
		Routes []transit.BusRoute `json:"routes"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(resp.Routes) != 2 {
		t.Fatalf("expected 2 routes in JSON response, got %d", len(resp.Routes))
	}
}
