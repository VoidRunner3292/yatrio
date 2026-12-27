package osm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client queries OpenStreetMap Nominatim and Overpass APIs.
type Client struct {
	nominatimURL string
	overpassURL  string
	userAgent    string
	httpClient   *http.Client
}

// NewClient creates an OSM API client with sensible timeouts.
func NewClient(nominatimURL, overpassURL, userAgent string) *Client {
	return &Client{
		nominatimURL: strings.TrimRight(nominatimURL, "/"),
		overpassURL:  overpassURL,
		userAgent:    userAgent,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

type nominatimItem struct {
	PlaceID     int64  `json:"place_id"`
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	Type        string `json:"type"`
}

// SearchPlaces queries Nominatim for places matching query in an optional city.
func (c *Client) SearchPlaces(ctx context.Context, query, city string) ([]Place, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("query is required")
	}
	if strings.TrimSpace(city) != "" {
		q = q + ", " + strings.TrimSpace(city)
	}

	u, err := url.Parse(c.nominatimURL + "/search")
	if err != nil {
		return nil, fmt.Errorf("parse nominatim url: %w", err)
	}
	params := u.Query()
	params.Set("q", q)
	params.Set("format", "jsonv2")
	params.Set("limit", "10")
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nominatim request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("nominatim status %d: %s", resp.StatusCode, string(body))
	}

	var raw []nominatimItem
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode nominatim response: %w", err)
	}

	places := make([]Place, 0, len(raw))
	for _, item := range raw {
		lat, _ := strconv.ParseFloat(item.Lat, 64)
		lng, _ := strconv.ParseFloat(item.Lon, 64)
		places = append(places, Place{
			PlaceID:     item.PlaceID,
			DisplayName: item.DisplayName,
			Lat:         lat,
			Lng:         lng,
			Type:        item.Type,
		})
	}
	return places, nil
}

type overpassResponse struct {
	Elements []struct {
		ID   int64             `json:"id"`
		Lat  float64           `json:"lat"`
		Lon  float64           `json:"lon"`
		Tags map[string]string `json:"tags"`
	} `json:"elements"`
}

// FetchNearbyBusStops queries Overpass API for bus stops around (lat, lng) within radiusMeters.
func (c *Client) FetchNearbyBusStops(ctx context.Context, lat, lng float64, radiusMeters int) ([]TransitStop, error) {
	if radiusMeters <= 0 || radiusMeters > 10000 {
		radiusMeters = 1500
	}

	query := fmt.Sprintf(`[out:json][timeout:10];(node["highway"="bus_stop"](around:%d,%f,%f);node["public_transport"="platform"](around:%d,%f,%f););out body;`,
		radiusMeters, lat, lng, radiusMeters, lat, lng)

	form := url.Values{}
	form.Set("data", query)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.overpassURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("overpass request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("overpass status %d: %s", resp.StatusCode, string(body))
	}

	var parsed overpassResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode overpass response: %w", err)
	}

	stops := make([]TransitStop, 0, len(parsed.Elements))
	for _, el := range parsed.Elements {
		name := el.Tags["name"]
		if name == "" {
			name = "Bus Stop"
		}
		stops = append(stops, TransitStop{
			ID:   el.ID,
			Name: name,
			Lat:  el.Lat,
			Lng:  el.Lon,
		})
	}
	return stops, nil
}
