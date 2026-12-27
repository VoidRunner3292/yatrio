package server

import (
	"log/slog"
	"net/http"
)

// RouterDeps groups all feature handlers and auth middleware needed by the HTTP router.
type RouterDeps struct {
	Logger      *slog.Logger
	RequireAuth func(http.Handler) http.Handler

	HealthCheck func(w http.ResponseWriter, r *http.Request)

	AuthFirebase func(w http.ResponseWriter, r *http.Request)
	AuthRefresh  func(w http.ResponseWriter, r *http.Request)

	ListCities       func(w http.ResponseWriter, r *http.Request)
	SearchStops      func(w http.ResponseWriter, r *http.Request)
	NearbyStops      func(w http.ResponseWriter, r *http.Request)
	GetStop          func(w http.ResponseWriter, r *http.Request)
	GetRoutes        func(w http.ResponseWriter, r *http.Request)
	GetRoute         func(w http.ResponseWriter, r *http.Request)
	GetRouteStatus   func(w http.ResponseWriter, r *http.Request)
	GetRouteSchedule func(w http.ResponseWriter, r *http.Request)

	OSMSearchPlaces func(w http.ResponseWriter, r *http.Request)
	OSMNearbyStops  func(w http.ResponseWriter, r *http.Request)

	UserMe                func(w http.ResponseWriter, r *http.Request)
	UserUpdatePreferences func(w http.ResponseWriter, r *http.Request)
	UserGetFavourites     func(w http.ResponseWriter, r *http.Request)
	UserAddFavStop        func(w http.ResponseWriter, r *http.Request)
	UserRemoveFavStop     func(w http.ResponseWriter, r *http.Request)
	UserAddFavRoute       func(w http.ResponseWriter, r *http.Request)
	UserRemoveFavRoute    func(w http.ResponseWriter, r *http.Request)

	JourneyList     func(w http.ResponseWriter, r *http.Request)
	JourneyStart    func(w http.ResponseWriter, r *http.Request)
	JourneyComplete func(w http.ResponseWriter, r *http.Request)

	FavRouteCreate func(w http.ResponseWriter, r *http.Request)
	FavRouteList   func(w http.ResponseWriter, r *http.Request)
	FavRouteGet    func(w http.ResponseWriter, r *http.Request)
	FavRouteUpdate func(w http.ResponseWriter, r *http.Request)
	FavRouteDelete func(w http.ResponseWriter, r *http.Request)

	FavStopList   func(w http.ResponseWriter, r *http.Request)
	FavStopCreate func(w http.ResponseWriter, r *http.Request)
	FavStopDelete func(w http.ResponseWriter, r *http.Request)

	NavStart  func(w http.ResponseWriter, r *http.Request)
	NavGet    func(w http.ResponseWriter, r *http.Request)
	NavUpdate func(w http.ResponseWriter, r *http.Request)
	NavEnd    func(w http.ResponseWriter, r *http.Request)
}

// NewRouter builds the standard library net/http ServeMux wrapped with global middleware.
func NewRouter(d RouterDeps) http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /healthz", d.HealthCheck)

	// Auth (Firebase ID token -> backend JWT pair, and JWT refresh)
	mux.HandleFunc("POST /api/v1/auth/firebase", d.AuthFirebase)
	mux.HandleFunc("POST /api/v1/auth/refresh", d.AuthRefresh)

	// Public Transit Catalog
	mux.HandleFunc("GET /api/v1/cities", d.ListCities)
	mux.HandleFunc("GET /api/v1/stops", d.SearchStops)
	mux.HandleFunc("GET /api/v1/stops/nearby", d.NearbyStops)
	mux.HandleFunc("GET /api/v1/stops/{id}", d.GetStop)
	mux.HandleFunc("GET /api/v1/routes", d.GetRoutes)
	mux.HandleFunc("GET /api/v1/routes/{id}", d.GetRoute)
	mux.HandleFunc("GET /api/v1/routes/{id}/status", d.GetRouteStatus)
	mux.HandleFunc("GET /api/v1/routes/{id}/schedule", d.GetRouteSchedule)

	// OpenStreetMap & Stop/Route Aliases
	mux.HandleFunc("GET /api/v1/osm/places", d.OSMSearchPlaces)
	mux.HandleFunc("GET /api/v1/osm/stops/nearby", d.OSMNearbyStops)
	mux.HandleFunc("GET /api/stops/nearby", d.OSMNearbyStops)
	mux.HandleFunc("GET /api/stops/{id}", d.GetStop)
	mux.HandleFunc("GET /api/routes/{id}/stops", d.GetRoute)

	// Authenticated User, Favourites, and Journeys
	mux.Handle("GET /api/v1/me", d.RequireAuth(http.HandlerFunc(d.UserMe)))
	mux.Handle("PATCH /api/v1/me/preferences", d.RequireAuth(http.HandlerFunc(d.UserUpdatePreferences)))

	mux.Handle("GET /api/v1/favourites", d.RequireAuth(http.HandlerFunc(d.UserGetFavourites)))
	mux.Handle("POST /api/v1/favourites/stops/{id}", d.RequireAuth(http.HandlerFunc(d.UserAddFavStop)))
	mux.Handle("DELETE /api/v1/favourites/stops/{id}", d.RequireAuth(http.HandlerFunc(d.UserRemoveFavStop)))
	mux.Handle("POST /api/v1/favourites/routes/{id}", d.RequireAuth(http.HandlerFunc(d.UserAddFavRoute)))
	mux.Handle("DELETE /api/v1/favourites/routes/{id}", d.RequireAuth(http.HandlerFunc(d.UserRemoveFavRoute)))

	mux.Handle("GET /api/v1/journeys", d.RequireAuth(http.HandlerFunc(d.JourneyList)))
	mux.Handle("POST /api/v1/journeys", d.RequireAuth(http.HandlerFunc(d.JourneyStart)))
	mux.Handle("POST /api/v1/journeys/{id}/complete", d.RequireAuth(http.HandlerFunc(d.JourneyComplete)))

	// Favourite Routes (/api/favourites, /api/favourites/routes, and /api/v1/favourite-routes)
	for _, prefix := range []string{"/api/favourites", "/api/v1/favourite-routes"} {
		mux.Handle("POST "+prefix, d.RequireAuth(http.HandlerFunc(d.FavRouteCreate)))
		mux.Handle("GET "+prefix, d.RequireAuth(http.HandlerFunc(d.FavRouteList)))
		mux.Handle("GET "+prefix+"/{id}", d.RequireAuth(http.HandlerFunc(d.FavRouteGet)))
		mux.Handle("PUT "+prefix+"/{id}", d.RequireAuth(http.HandlerFunc(d.FavRouteUpdate)))
		mux.Handle("DELETE "+prefix+"/{id}", d.RequireAuth(http.HandlerFunc(d.FavRouteDelete)))
	}
	mux.Handle("GET /api/favourites/routes", d.RequireAuth(http.HandlerFunc(d.FavRouteList)))

	// Favourite OSM Bus Stops
	for _, prefix := range []string{"/api/favourites/stops", "/api/v1/favourites/osm-stops"} {
		mux.Handle("GET "+prefix, d.RequireAuth(http.HandlerFunc(d.FavStopList)))
		mux.Handle("POST "+prefix, d.RequireAuth(http.HandlerFunc(d.FavStopCreate)))
		mux.Handle("DELETE "+prefix+"/{id}", d.RequireAuth(http.HandlerFunc(d.FavStopDelete)))
	}

	// Navigation Sessions
	mux.Handle("POST /api/v1/navigation/sessions", d.RequireAuth(http.HandlerFunc(d.NavStart)))
	mux.Handle("GET /api/v1/navigation/sessions/{id}", d.RequireAuth(http.HandlerFunc(d.NavGet)))
	mux.Handle("PATCH /api/v1/navigation/sessions/{id}", d.RequireAuth(http.HandlerFunc(d.NavUpdate)))
	mux.Handle("POST /api/v1/navigation/sessions/{id}/end", d.RequireAuth(http.HandlerFunc(d.NavEnd)))
	mux.Handle("POST /api/navigation/start", d.RequireAuth(http.HandlerFunc(d.NavStart)))
	mux.Handle("PUT /api/navigation/progress/{id}", d.RequireAuth(http.HandlerFunc(d.NavUpdate)))
	mux.Handle("POST /api/navigation/end/{id}", d.RequireAuth(http.HandlerFunc(d.NavEnd)))

	var handler http.Handler = mux
	handler = CORS()(handler)
	handler = Logger(d.Logger)(handler)
	handler = Recoverer(d.Logger)(handler)
	return handler
}
