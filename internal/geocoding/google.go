package geocoding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"maas-proxy/internal/config"
)

// GoogleProvider implements GeocodingProvider using the Google Places and Geocoding APIs.
type GoogleProvider struct {
	apiKey              string
	placesURL           string
	placeDetailsBaseURL string
	geocodingURL        string
	boundingBox         *config.BoundingBox
	client              *http.Client
}

// NewGoogleProvider creates a new GoogleProvider.
// apiKey is the Google API key.
// placesURL is the Google Places Autocomplete endpoint (POST).
// placeDetailsBaseURL is the base URL for Place Details (GET /{placeId}).
// geocodingURL is the Google Geocoding API endpoint (GET).
// boundingBox optionally restricts autocomplete results to a geographic region.
// client is a shared *http.Client for connection pooling.
func NewGoogleProvider(
	apiKey, placesURL, placeDetailsBaseURL, geocodingURL string,
	boundingBox *config.BoundingBox,
	client *http.Client,
) *GoogleProvider {
	return &GoogleProvider{
		apiKey:              apiKey,
		placesURL:           placesURL,
		placeDetailsBaseURL: placeDetailsBaseURL,
		geocodingURL:        geocodingURL,
		boundingBox:         boundingBox,
		client:              client,
	}
}

// --- Autocomplete ---

type googleAutocompleteRequest struct {
	Input        string                  `json:"input"`
	LanguageCode string                  `json:"languageCode,omitempty"`
	LocationBias *googleLocationBias     `json:"locationBias,omitempty"`
}

type googleLocationBias struct {
	Rectangle googleRectangle `json:"rectangle"`
}

type googleRectangle struct {
	Low  googleLatLng `json:"low"`
	High googleLatLng `json:"high"`
}

type googleLatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type googleAutocompleteResponse struct {
	Suggestions []googleSuggestion `json:"suggestions"`
}

type googleSuggestion struct {
	PlacePrediction googlePlacePrediction `json:"placePrediction"`
}

type googlePlacePrediction struct {
	PlaceId string          `json:"placeId"`
	Text    googlePlaceText `json:"text"`
}

type googlePlaceText struct {
	Text string `json:"text"`
}

// Autocomplete returns location suggestions from the Google Places New API.
// Google Places Autocomplete (POST) does not return coordinates — Lat/Lon are 0.
// Coordinates are obtained via a subsequent PlaceDetails call.
func (p *GoogleProvider) Autocomplete(ctx context.Context, query, lang string) ([]AutocompleteResult, error) {
	body := googleAutocompleteRequest{
		Input:        query,
		LanguageCode: lang,
	}

	if p.boundingBox != nil {
		body.LocationBias = &googleLocationBias{
			Rectangle: googleRectangle{
				Low:  googleLatLng{Latitude: p.boundingBox.LowLat, Longitude: p.boundingBox.LowLon},
				High: googleLatLng{Latitude: p.boundingBox.HighLat, Longitude: p.boundingBox.HighLon},
			},
		}
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("google autocomplete: marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.placesURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("google autocomplete: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google autocomplete: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google autocomplete: unexpected status %d", resp.StatusCode)
	}

	var response googleAutocompleteResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("google autocomplete: decode: %w", err)
	}

	out := make([]AutocompleteResult, 0, len(response.Suggestions))
	for _, s := range response.Suggestions {
		out = append(out, AutocompleteResult{
			Label:   s.PlacePrediction.Text.Text,
			PlaceId: s.PlacePrediction.PlaceId,
			Lat:     0,
			Lon:     0,
		})
	}
	return out, nil
}

// --- Reverse Geocoding ---

type googleGeocodingResponse struct {
	Results []googleGeocodingResult `json:"results"`
	Status  string                  `json:"status"`
}

type googleGeocodingResult struct {
	FormattedAddress string                 `json:"formatted_address"`
	PlaceId          string                 `json:"place_id"`
	Geometry         googleGeocodingGeometry `json:"geometry"`
}

type googleGeocodingGeometry struct {
	Location googleLatLng `json:"location"`
}

// Reverse performs a reverse geocoding lookup using the Google Geocoding API.
func (p *GoogleProvider) Reverse(ctx context.Context, lat, lon float64, lang string) (*ReverseResult, error) {
	params := url.Values{}
	params.Set("latlng", fmt.Sprintf("%f,%f", lat, lon))
	params.Set("key", p.apiKey)
	if lang != "" {
		params.Set("language", lang)
	}

	reqURL := p.geocodingURL + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("google reverse: build request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google reverse: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google reverse: unexpected status %d", resp.StatusCode)
	}

	var response googleGeocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("google reverse: decode: %w", err)
	}

	if len(response.Results) == 0 {
		return nil, fmt.Errorf("google reverse: no results returned")
	}

	first := response.Results[0]
	return &ReverseResult{
		Label:   first.FormattedAddress,
		PlaceId: first.PlaceId,
		Lat:     first.Geometry.Location.Latitude,
		Lon:     first.Geometry.Location.Longitude,
	}, nil
}

// --- Place Details ---

type googlePlaceDetailsResponse struct {
	ID               string              `json:"id"`
	DisplayName      googleDisplayName   `json:"displayName"`
	Location         googleLatLng        `json:"location"`
	FormattedAddress string              `json:"formattedAddress"`
}

type googleDisplayName struct {
	Text string `json:"text"`
}

// PlaceDetails returns detailed information for a place using the Google Places New API.
func (p *GoogleProvider) PlaceDetails(ctx context.Context, placeId, _ string) (*PlaceResult, error) {
	reqURL := p.placeDetailsBaseURL + "/" + placeId

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("google place details: build request: %w", err)
	}
	req.Header.Set("X-Goog-Api-Key", p.apiKey)
	req.Header.Set("X-Goog-FieldMask", "displayName,location,formattedAddress,id")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google place details: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google place details: unexpected status %d", resp.StatusCode)
	}

	var response googlePlaceDetailsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("google place details: decode: %w", err)
	}

	return &PlaceResult{
		Label:   response.DisplayName.Text,
		PlaceId: response.ID,
		Lat:     response.Location.Latitude,
		Lon:     response.Location.Longitude,
		Address: response.FormattedAddress,
	}, nil
}
