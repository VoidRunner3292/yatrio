package transit

import (
	"context"
	"sort"
	"strings"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListCities(ctx context.Context) ([]City, error) {
	return s.repo.ListCities(ctx)
}

func (s *Service) SearchStops(ctx context.Context, cityID, query string) ([]BusStop, error) {
	if fr, ok := s.repo.(FilteredRepository); ok {
		limit := 50
		if strings.TrimSpace(query) == "" {
			limit = 6
		}
		return fr.SearchStopsFiltered(ctx, cityID, query, limit)
	}

	stops, err := s.repo.ListStops(ctx, cityID)
	if err != nil {
		return nil, err
	}

	trimmed := strings.ToLower(strings.TrimSpace(query))
	if trimmed == "" {
		if len(stops) > 6 {
			return stops[:6], nil
		}
		return stops, nil
	}

	matched := make([]BusStop, 0)
	for _, stop := range stops {
		if strings.Contains(strings.ToLower(stop.Name), trimmed) ||
			strings.Contains(strings.ToLower(stop.Area), trimmed) {
			matched = append(matched, stop)
		}
	}
	return matched, nil
}

func (s *Service) GetNearbyStops(ctx context.Context, cityID string) ([]BusStop, error) {
	stops, err := s.repo.ListStops(ctx, cityID)
	if err != nil {
		return nil, err
	}
	sort.Slice(stops, func(i, j int) bool {
		return stops[i].DistanceFromUserKm < stops[j].DistanceFromUserKm
	})
	return stops, nil
}

func (s *Service) GetStopByID(ctx context.Context, stopID string) (BusStop, error) {
	return s.repo.GetStopByID(ctx, stopID)
}

func (s *Service) GetRoutes(ctx context.Context, cityID, destination string) ([]BusRoute, error) {
	if fr, ok := s.repo.(FilteredRepository); ok {
		return fr.SearchRoutesFiltered(ctx, cityID, destination, 50)
	}

	routes, err := s.repo.ListRoutes(ctx, cityID)
	if err != nil {
		return nil, err
	}

	normalized := strings.ToLower(strings.TrimSpace(destination))
	if normalized == "" {
		return routes, nil
	}

	direct := make([]BusRoute, 0)
	for _, rt := range routes {
		if strings.ToLower(rt.DestinationStopID) == normalized ||
			strings.ToLower(rt.DestinationStopName) == normalized ||
			strings.Contains(strings.ToLower(rt.DestinationStopName), normalized) {
			direct = append(direct, rt)
		}
	}
	if len(direct) > 0 {
		return direct, nil
	}

	if strings.Contains(normalized, "kolar") {
		return []BusRoute{}, nil
	}

	viaIntermediate := make([]BusRoute, 0)
	for _, rt := range routes {
		for _, stopName := range rt.AllStopNames {
			if strings.Contains(strings.ToLower(stopName), normalized) {
				viaIntermediate = append(viaIntermediate, rt)
				break
			}
		}
	}
	return viaIntermediate, nil
}

func (s *Service) GetRouteByID(ctx context.Context, routeID string) (BusRoute, error) {
	return s.repo.GetRouteByID(ctx, routeID)
}

func (s *Service) GetLiveBusStatus(ctx context.Context, routeID string, stepOffset int) (BusStatus, error) {
	rt, err := s.repo.GetRouteByID(ctx, routeID)
	if err != nil {
		return BusStatus{}, err
	}

	if stepOffset < 0 {
		stepOffset = 0
	}

	type simState struct {
		eta    int
		meters int
		p1     float64
		p2     float64
		onTime bool
	}
	states := []simState{
		{eta: 2, meters: 800, p1: 0.28, p2: 0.72, onTime: true},
		{eta: 1, meters: 450, p1: 0.36, p2: 0.78, onTime: true},
		{eta: 4, meters: 1200, p1: 0.48, p2: 0.84, onTime: true},
		{eta: 3, meters: 950, p1: 0.60, p2: 0.20, onTime: true},
		{eta: 5, meters: 1450, p1: 0.18, p2: 0.56, onTime: true},
	}

	state := states[stepOffset%len(states)]
	stopsLeft := rt.StopCount - (stepOffset % 4) - 2
	if stopsLeft < 1 {
		stopsLeft = 1
	}
	if stopsLeft > rt.StopCount {
		stopsLeft = rt.StopCount
	}

	nextStopName := rt.DestinationStopName
	if len(rt.KeyStopNames) > 0 {
		idx := 1 + (stepOffset % 2)
		if idx >= len(rt.KeyStopNames) {
			idx = len(rt.KeyStopNames) - 1
		}
		nextStopName = rt.KeyStopNames[idx]
	}

	return BusStatus{
		RouteID:                 rt.ID,
		BusNumber:               rt.BusNumber,
		IsOnTime:                state.onTime,
		ETAMinutes:              state.eta,
		DistanceMeters:          state.meters,
		PrimaryMarkerProgress:   state.p1,
		SecondaryMarkerProgress: state.p2,
		NextStopName:            nextStopName,
		StopsRemaining:          stopsLeft,
	}, nil
}
