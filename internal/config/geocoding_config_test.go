package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const geocodingConfigFull = `
geocodingProvider: "google"
geocoding:
  defaultLanguage: "en"
  nominatim:
    placeUrl: "https://nominatim.openstreetmap.org/"
    searchUrl: "https://nominatim.openstreetmap.org/search"
    reverseUrl: "https://nominatim.openstreetmap.org/reverse"
  googleMaps:
    apiKey: "test-api-key"
    placesUrl: "https://places.googleapis.com/v1/places:autocomplete"
    placeDetailsBaseUrl: "https://places.googleapis.com/v1/places"
    geocodingUrl: "https://maps.googleapis.com/maps/api/geocode/json"
    boundingBox:
      lowLat: 40.0
      lowLon: 12.0
      highLat: 42.0
      highLon: 16.0
`

const geocodingConfigNoBoundingBox = `
geocodingProvider: "google"
geocoding:
  defaultLanguage: "it"
  nominatim:
    placeUrl: "https://nominatim.openstreetmap.org/"
    searchUrl: "https://nominatim.openstreetmap.org/search"
    reverseUrl: "https://nominatim.openstreetmap.org/reverse"
  googleMaps:
    apiKey: "test-api-key"
    placesUrl: "https://places.googleapis.com/v1/places:autocomplete"
    placeDetailsBaseUrl: "https://places.googleapis.com/v1/places"
    geocodingUrl: "https://maps.googleapis.com/maps/api/geocode/json"
`

const geocodingConfigNoDefaultLanguage = `
geocodingProvider: "nominatim"
geocoding:
  nominatim:
    placeUrl: "https://nominatim.openstreetmap.org/"
    searchUrl: "https://nominatim.openstreetmap.org/search"
    reverseUrl: "https://nominatim.openstreetmap.org/reverse"
  googleMaps:
    apiKey: "test-api-key"
    placesUrl: "https://places.googleapis.com/v1/places:autocomplete"
    placeDetailsBaseUrl: "https://places.googleapis.com/v1/places"
    geocodingUrl: "https://maps.googleapis.com/maps/api/geocode/json"
`

func writeTempYAML(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "geocoding_test_*.yaml")
	require.NoError(t, err)
	t.Cleanup(func() { os.Remove(f.Name()) })
	_, err = f.WriteString(content)
	require.NoError(t, err)
	require.NoError(t, f.Close())
	return f.Name()
}

// TestGeocodingConfigBoundingBox verifies BoundingBox is populated when present in YAML.
func TestGeocodingConfigBoundingBox(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigFull)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	bb := cfg.Geocoding.GoogleMaps.BoundingBox
	require.NotNil(t, bb, "BoundingBox should not be nil when present in YAML")
	assert.InDelta(t, 40.0, bb.LowLat, 0.001)
	assert.InDelta(t, 12.0, bb.LowLon, 0.001)
	assert.InDelta(t, 42.0, bb.HighLat, 0.001)
	assert.InDelta(t, 16.0, bb.HighLon, 0.001)
}

// TestGeocodingConfigBoundingBoxAbsent verifies BoundingBox is nil when absent from YAML.
func TestGeocodingConfigBoundingBoxAbsent(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigNoBoundingBox)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	assert.Nil(t, cfg.Geocoding.GoogleMaps.BoundingBox, "BoundingBox should be nil when absent from YAML")
}

// TestGeocodingConfigNominatimUrls verifies SearchUrl and ReverseUrl are populated.
func TestGeocodingConfigNominatimUrls(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigFull)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	assert.Equal(t, "https://nominatim.openstreetmap.org/search", cfg.Geocoding.Nominatim.SearchUrl)
	assert.Equal(t, "https://nominatim.openstreetmap.org/reverse", cfg.Geocoding.Nominatim.ReverseUrl)
}

// TestGeocodingConfigDefaultLanguage verifies DefaultLanguage is populated when present.
func TestGeocodingConfigDefaultLanguage(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigFull)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	assert.Equal(t, "en", cfg.Geocoding.DefaultLanguage)
}

// TestGeocodingConfigDefaultLanguageAbsent verifies DefaultLanguage is empty string when absent.
func TestGeocodingConfigDefaultLanguageAbsent(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigNoDefaultLanguage)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	assert.Equal(t, "", cfg.Geocoding.DefaultLanguage, "DefaultLanguage should be empty string when absent from YAML")
}

// TestGeocodingConfigExistingFieldsUnchanged verifies existing fields still work.
func TestGeocodingConfigExistingFieldsUnchanged(t *testing.T) {
	path := writeTempYAML(t, geocodingConfigFull)
	os.Args = []string{"cmd", "--conf", path}

	err := LoadConfig()
	require.NoError(t, err)

	cfg := GetConfig()
	assert.Equal(t, "test-api-key", cfg.Geocoding.GoogleMaps.ApiKey)
	assert.Equal(t, "https://places.googleapis.com/v1/places:autocomplete", cfg.Geocoding.GoogleMaps.PlacesUrl)
	assert.Equal(t, "https://places.googleapis.com/v1/places", cfg.Geocoding.GoogleMaps.PlaceDetailsBaseUrl)
	assert.Equal(t, "https://maps.googleapis.com/maps/api/geocode/json", cfg.Geocoding.GoogleMaps.GeocodingUrl)
	assert.Equal(t, "https://nominatim.openstreetmap.org/", cfg.Geocoding.Nominatim.PlaceUrl)
}
