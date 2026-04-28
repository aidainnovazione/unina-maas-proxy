package geocoding

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const nominatimAutocompleteResponse = `[
  {
    "display_name": "Via Roma, Roma, Lazio, Italia",
    "lat": "41.8919300",
    "lon": "12.5113300",
    "osm_type": "way",
    "osm_id": 123456
  },
  {
    "display_name": "Via Roma, Napoli, Campania, Italia",
    "lat": "40.8518200",
    "lon": "14.2681200",
    "osm_type": "node",
    "osm_id": 654321
  }
]`

const nominatimReverseResponse = `{
  "display_name": "Piazza Venezia, Roma, Lazio, Italia",
  "lat": "41.8960100",
  "lon": "12.4822100",
  "osm_type": "relation",
  "osm_id": 112233
}`

func newTestNominatimProvider(serverURL string) *NominatimProvider {
	return NewNominatimProvider(serverURL+"/", &http.Client{Timeout: 5 * time.Second})
}

// TestNominatimAutocomplete_Success verifies correct mapping of two results.
func TestNominatimAutocomplete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search", r.URL.Path)
		assert.Equal(t, "maas-proxy/1.0", r.Header.Get("User-Agent"))
		assert.Equal(t, "it", r.URL.Query().Get("countrycodes"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(nominatimAutocompleteResponse))
	}))
	defer srv.Close()

	p := newTestNominatimProvider(srv.URL)
	results, err := p.Autocomplete(context.Background(), "Via Roma", "")

	assert.NoError(t, err)
	assert.Len(t, results, 2)

	assert.Equal(t, "Via Roma, Roma, Lazio, Italia", results[0].Label)
	assert.Equal(t, "W123456", results[0].PlaceId)
	assert.InDelta(t, 41.891930, results[0].Lat, 0.0001)
	assert.InDelta(t, 12.511330, results[0].Lon, 0.0001)

	assert.Equal(t, "Via Roma, Napoli, Campania, Italia", results[1].Label)
	assert.Equal(t, "N654321", results[1].PlaceId)
	assert.InDelta(t, 40.851820, results[1].Lat, 0.0001)
	assert.InDelta(t, 14.268120, results[1].Lon, 0.0001)
}

// TestNominatimAutocomplete_WithLang verifies that accept-language param is forwarded.
func TestNominatimAutocomplete_WithLang(t *testing.T) {
	var capturedLang string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedLang = r.URL.Query().Get("accept-language")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	p := newTestNominatimProvider(srv.URL)
	_, err := p.Autocomplete(context.Background(), "Roma", "en")

	assert.NoError(t, err)
	assert.Equal(t, "en", capturedLang)
}

// TestNominatimReverse_Success verifies correct mapping of reverse geocoding result.
func TestNominatimReverse_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/reverse", r.URL.Path)
		assert.Equal(t, "maas-proxy/1.0", r.Header.Get("User-Agent"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(nominatimReverseResponse))
	}))
	defer srv.Close()

	p := newTestNominatimProvider(srv.URL)
	result, err := p.Reverse(context.Background(), 41.896010, 12.482210, "")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Piazza Venezia, Roma, Lazio, Italia", result.Label)
	assert.Equal(t, "R112233", result.PlaceId)
	assert.InDelta(t, 41.896010, result.Lat, 0.0001)
	assert.InDelta(t, 12.482210, result.Lon, 0.0001)
}

// TestNominatimPlaceDetails_ReturnsError verifies that PlaceDetails returns ErrPlaceDetailsNotSupported.
func TestNominatimPlaceDetails_ReturnsError(t *testing.T) {
	p := NewNominatimProvider("https://nominatim.openstreetmap.org/", &http.Client{})
	result, err := p.PlaceDetails(context.Background(), "W123456", "it")

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, errors.Is(err, ErrPlaceDetailsNotSupported))
}
