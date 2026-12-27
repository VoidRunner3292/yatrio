package osm_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"yatrio/backend/internal/osm"
)

func TestOSMClient_SearchPlacesAndNearbyStops(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"place_id":101,"display_name":"MANIT, Bhopal","lat":"23.2167","lon":"77.4085","type":"university"}]`))
		case "/overpass":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"elements":[{"id":501,"lat":23.217,"lon":77.409,"tags":{"name":"MANIT Gate"}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := osm.NewClient(srv.URL, srv.URL+"/overpass", "YatrioTest/1.0")
	ctx := context.Background()

	places, err := client.SearchPlaces(ctx, "MANIT", "Bhopal")
	if err != nil {
		t.Fatalf("SearchPlaces error: %v", err)
	}
	if len(places) != 1 || places[0].PlaceID != 101 {
		t.Fatalf("unexpected places: %+v", places)
	}

	stops, err := client.FetchNearbyBusStops(ctx, 23.2167, 77.4085, 1000)
	if err != nil {
		t.Fatalf("FetchNearbyBusStops error: %v", err)
	}
	if len(stops) != 1 || stops[0].Name != "MANIT Gate" {
		t.Fatalf("unexpected stops: %+v", stops)
	}
}
