package osm

import "context"

type Service struct {
	client *Client
}

func NewService(client *Client) *Service {
	return &Service{client: client}
}

func (s *Service) SearchPlaces(ctx context.Context, query, city string) ([]Place, error) {
	return s.client.SearchPlaces(ctx, query, city)
}

func (s *Service) NearbyStops(ctx context.Context, lat, lng float64, radiusMeters int) ([]TransitStop, error) {
	return s.client.FetchNearbyBusStops(ctx, lat, lng, radiusMeters)
}
