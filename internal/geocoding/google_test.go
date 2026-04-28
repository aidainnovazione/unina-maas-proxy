package geocoding

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"maas-proxy/internal/config"
)

const googleAutocompleteResponseJSON = `{
  "suggestions": [
    {
      "placePrediction": {
        "placeId": "ChIJu46S-ZZhLxMROG5lkwZ3D7k",
        "text": {
          "text": "Roma, Metropolitan City of Rome, Italy"
        }
      }
    },
    {
      "placePrediction": {
        "placeId": "ChIJSTKCCzZhLxMRIxXZg-bsjDI",
        "text": {
          "text": "Rome, GA, USA"
        }
      }
    }
  ]
}`

const googleGeocodingResponseJSON = `{
  "results": [
    {
      "formatted_address": "Via del Corso, 00186 Roma RM, Italy",
      "place_id": "ChIJu46S-ZZhLxMROG5lkwZ3D7k",
      "geometry": {
        "location": {
          "latitude": 41.8976400,
          "longitude": 12.4811100
        }
      }
    }
  ],
  "status": "OK"
}`

const googlePlaceDetailsResponseJSON = `{
  "id": "ChIJu46S-ZZhLxMROG5lkwZ3D7k",
  "displayName": {
    "text": "Rome"
  },
  "location": {
    "latitude": 41.9027835,
    "longitude": 12.4963655
  },
  "formattedAddress": "Rome, Metropolitan City of Rome Capital, Italy"
}`

func newTestGoogleProvider(placesURL, placeDetailsBaseURL, geocodingURL string, bb *config.BoundingBox) *GoogleProvider {
	return NewGoogleProvider(
		"test-api-key",
		placesURL,
		placeDetailsBaseURL,
		geocodingURL,
		bb,
		&http.Client{Timeout: 5 * time.Second},
	)
}

// TestGoogleAutocomplete_Success verifies correct mapping of suggestions.
func TestGoogleAutocomplete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "test-api-key", r.Header.Get("X-Goog-Api-Key"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(googleAutocompleteResponseJSON))
	}))
	defer srv.Close()

	p := newTestGoogleProvider(srv.URL, srv.URL+"/places", srv.URL+"/geocode", nil)
	results, err := p.Autocomplete(context.Background(), "Roma", "it")

	assert.NoError(t, err)
	assert.Len(t, results, 2)

	assert.Equal(t, "Roma, Metropolitan City of Rome, Italy", results[0].Label)
	assert.Equal(t, "ChIJu46S-ZZhLxMROG5lkwZ3D7k", results[0].PlaceId)
	// Google Autocomplete does not return coordinates
	assert.Equal(t, float64(0), results[0].Lat)
	assert.Equal(t, float64(0), results[0].Lon)

	assert.Equal(t, "Rome, GA, USA", results[1].Label)
	assert.Equal(t, "ChIJSTKCCzZhLxMRIxXZg-bsjDI", results[1].PlaceId)
}

// TestGoogleAutocomplete_WithBoundingBox verifies that locationBias is included in request body.
func TestGoogleAutocomplete_WithBoundingBox(t *testing.T) {
	var capturedBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(bodyBytes, &capturedBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"suggestions":[]}`))
	}))
	defer srv.Close()

	bb := &config.BoundingBox{LowLat: 40.0, LowLon: 12.0, HighLat: 42.0, HighLon: 16.0}
	p := newTestGoogleProvider(srv.URL, srv.URL+"/places", srv.URL+"/geocode", bb)
	_, err := p.Autocomplete(context.Background(), "Roma", "it")

	assert.NoError(t, err)
	assert.Contains(t, capturedBody, "locationBias")

	locationBias, ok := capturedBody["locationBias"].(map[string]interface{})
	assert.True(t, ok, "locationBias should be an object")

	rectangle, ok := locationBias["rectangle"].(map[string]interface{})
	assert.True(t, ok, "rectangle should be an object")

	low, ok := rectangle["low"].(map[string]interface{})
	assert.True(t, ok)
	assert.InDelta(t, 40.0, low["latitude"], 0.001)
	assert.InDelta(t, 12.0, low["longitude"], 0.001)

	high, ok := rectangle["high"].(map[string]interface{})
	assert.True(t, ok)
	assert.InDelta(t, 42.0, high["latitude"], 0.001)
	assert.InDelta(t, 16.0, high["longitude"], 0.001)
}

// TestGoogleReverse_Success verifies correct mapping of geocoding result.
func TestGoogleReverse_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Contains(t, r.URL.RawQuery, "latlng=")
		assert.Contains(t, r.URL.RawQuery, "key=test-api-key")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(googleGeocodingResponseJSON))
	}))
	defer srv.Close()

	p := newTestGoogleProvider(srv.URL+"/places", srv.URL+"/places", srv.URL, nil)
	result, err := p.Reverse(context.Background(), 41.8976400, 12.4811100, "")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Via del Corso, 00186 Roma RM, Italy", result.Label)
	assert.Equal(t, "ChIJu46S-ZZhLxMROG5lkwZ3D7k", result.PlaceId)
	assert.InDelta(t, 41.897640, result.Lat, 0.0001)
	assert.InDelta(t, 12.481110, result.Lon, 0.0001)
}

// TestGooglePlaceDetails_Success verifies correct mapping of place details.
func TestGooglePlaceDetails_Success(t *testing.T) {
	const placeId = "ChIJu46S-ZZhLxMROG5lkwZ3D7k"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "test-api-key", r.Header.Get("X-Goog-Api-Key"))
		assert.Equal(t, "displayName,location,formattedAddress,id", r.Header.Get("X-Goog-FieldMask"))
		assert.Contains(t, r.URL.Path, placeId)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(googlePlaceDetailsResponseJSON))
	}))
	defer srv.Close()

	p := newTestGoogleProvider(srv.URL+"/places", srv.URL, srv.URL+"/geocode", nil)
	result, err := p.PlaceDetails(context.Background(), placeId, "it")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Rome", result.Label)
	assert.Equal(t, "ChIJu46S-ZZhLxMROG5lkwZ3D7k", result.PlaceId)
	assert.InDelta(t, 41.9027835, result.Lat, 0.0001)
	assert.InDelta(t, 12.4963655, result.Lon, 0.0001)
	assert.Equal(t, "Rome, Metropolitan City of Rome Capital, Italy", result.Address)
}
