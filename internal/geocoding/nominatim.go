package geocoding

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// NominatimProvider implements GeocodingProvider using the Nominatim API.
type NominatimProvider struct {
	baseURL string
	client  *http.Client
}

// NewNominatimProvider creates a new NominatimProvider.
// baseURL is the Nominatim server URL (e.g. "https://nominatim.openstreetmap.org/").
// client is a shared *http.Client for connection pooling.
func NewNominatimProvider(baseURL string, client *http.Client) *NominatimProvider {
	return &NominatimProvider{
		baseURL: baseURL,
		client:  client,
	}
}

// nominatimResult represents a single entry in the Nominatim JSON response.
type nominatimResult struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	OsmType     string `json:"osm_type"`
	OsmID       int64  `json:"osm_id"`
}

// placeID constructs a compact place identifier from osm_type and osm_id.
// e.g. osm_type="way", osm_id=123456 → "W123456"
func (r *nominatimResult) placeID() string {
	prefix := ""
	if len(r.OsmType) > 0 {
		prefix = string([]rune(r.OsmType)[0:1])
		// Capitalise to match Nominatim convention (node→N, way→W, relation→R)
		if r.OsmType[0] >= 'a' && r.OsmType[0] <= 'z' {
			prefix = string(r.OsmType[0] - 32)
		}
	}
	return fmt.Sprintf("%s%d", prefix, r.OsmID)
}

// Autocomplete returns location suggestions from Nominatim search.
func (p *NominatimProvider) Autocomplete(ctx context.Context, query, lang string) ([]AutocompleteResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "json")
	params.Set("limit", "5")
	params.Set("countrycodes", "it")
	if lang != "" {
		params.Set("accept-language", lang)
	}

	reqURL := p.baseURL + "search?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("nominatim autocomplete: build request: %w", err)
	}
	req.Header.Set("User-Agent", "maas-proxy/1.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nominatim autocomplete: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nominatim autocomplete: unexpected status %d", resp.StatusCode)
	}

	var results []nominatimResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("nominatim autocomplete: decode: %w", err)
	}

	out := make([]AutocompleteResult, 0, len(results))
	for _, r := range results {
		lat, _ := strconv.ParseFloat(r.Lat, 64)
		lon, _ := strconv.ParseFloat(r.Lon, 64)
		out = append(out, AutocompleteResult{
			Label:   r.DisplayName,
			PlaceId: r.placeID(),
			Lat:     lat,
			Lon:     lon,
		})
	}
	return out, nil
}

// nominatimReverseResult represents the Nominatim reverse geocoding response.
type nominatimReverseResult struct {
	DisplayName string `json:"display_name"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	OsmType     string `json:"osm_type"`
	OsmID       int64  `json:"osm_id"`
}

func (r *nominatimReverseResult) placeID() string {
	prefix := ""
	if len(r.OsmType) > 0 {
		if r.OsmType[0] >= 'a' && r.OsmType[0] <= 'z' {
			prefix = string(r.OsmType[0] - 32)
		} else {
			prefix = string(r.OsmType[0])
		}
	}
	return fmt.Sprintf("%s%d", prefix, r.OsmID)
}

// Reverse performs a reverse geocoding lookup using Nominatim.
func (p *NominatimProvider) Reverse(ctx context.Context, lat, lon float64, lang string) (*ReverseResult, error) {
	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
	params.Set("lon", strconv.FormatFloat(lon, 'f', -1, 64))
	params.Set("format", "json")
	if lang != "" {
		params.Set("accept-language", lang)
	}

	reqURL := p.baseURL + "reverse?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("nominatim reverse: build request: %w", err)
	}
	req.Header.Set("User-Agent", "maas-proxy/1.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("nominatim reverse: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("nominatim reverse: unexpected status %d", resp.StatusCode)
	}

	var r nominatimReverseResult
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("nominatim reverse: decode: %w", err)
	}

	parsedLat, _ := strconv.ParseFloat(r.Lat, 64)
	parsedLon, _ := strconv.ParseFloat(r.Lon, 64)
	return &ReverseResult{
		Label:   r.DisplayName,
		PlaceId: r.placeID(),
		Lat:     parsedLat,
		Lon:     parsedLon,
	}, nil
}

// PlaceDetails is not supported by Nominatim; it always returns ErrPlaceDetailsNotSupported.
func (p *NominatimProvider) PlaceDetails(_ context.Context, _ string, _ string) (*PlaceResult, error) {
	return nil, ErrPlaceDetailsNotSupported
}
