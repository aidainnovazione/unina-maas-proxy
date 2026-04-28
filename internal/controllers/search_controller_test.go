package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"maas-proxy/internal/geocoding"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// mockProvider is a configurable mock implementation of geocoding.GeocodingProvider.
type mockProvider struct {
	autocompleteResults []geocoding.AutocompleteResult
	autocompleteErr     error
	reverseResult       *geocoding.ReverseResult
	reverseErr          error
	placeResult         *geocoding.PlaceResult
	placeErr            error
}

func (m *mockProvider) Autocomplete(_ context.Context, _, _ string) ([]geocoding.AutocompleteResult, error) {
	return m.autocompleteResults, m.autocompleteErr
}

func (m *mockProvider) Reverse(_ context.Context, _, _ float64, _ string) (*geocoding.ReverseResult, error) {
	return m.reverseResult, m.reverseErr
}

func (m *mockProvider) PlaceDetails(_ context.Context, _, _ string) (*geocoding.PlaceResult, error) {
	return m.placeResult, m.placeErr
}

// echoCtx creates an Echo context with a GET request bearing the given query string.
func echoCtx(e *echo.Echo, queryString string) (echo.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(http.MethodGet, "/"+queryString, nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec), rec
}

// echoCtxWithParam creates an Echo context with a named path parameter.
func echoCtxWithParam(e *echo.Echo, paramName, paramValue, queryString string) (echo.Context, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(http.MethodGet, "/"+queryString, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames(paramName)
	c.SetParamValues(paramValue)
	return c, rec
}

func TestSearchAutocomplete_Success(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{
		autocompleteResults: []geocoding.AutocompleteResult{
			{Label: "Roma, Italia", PlaceId: "N123", Lat: 41.9, Lon: 12.5},
		},
	}
	handler := SearchAutocompleteController(primary, nil, nop)

	c, rec := echoCtx(e, "?q=roma")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var results []geocoding.AutocompleteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(results) != 1 || results[0].Label != "Roma, Italia" {
		t.Errorf("unexpected results: %+v", results)
	}
}

func TestSearchAutocomplete_QueryTooShort(t *testing.T) {
	e := echo.New()
	handler := SearchAutocompleteController(&mockProvider{}, nil, zap.NewNop())

	c, rec := echoCtx(e, "?q=a")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestSearchAutocomplete_MissingQuery(t *testing.T) {
	e := echo.New()
	handler := SearchAutocompleteController(&mockProvider{}, nil, zap.NewNop())

	c, rec := echoCtx(e, "")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestSearchAutocomplete_PrimaryFailsFallbackSucceeds(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{autocompleteErr: errors.New("primary down")}
	fallback := &mockProvider{
		autocompleteResults: []geocoding.AutocompleteResult{
			{Label: "Milan, IT", PlaceId: "W456", Lat: 45.5, Lon: 9.2},
		},
	}
	handler := SearchAutocompleteController(primary, fallback, nop)

	c, rec := echoCtx(e, "?q=milan")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200 from fallback, got %d", rec.Code)
	}

	var results []geocoding.AutocompleteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &results); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(results) != 1 || results[0].Label != "Milan, IT" {
		t.Errorf("unexpected results: %+v", results)
	}
}

func TestSearchAutocomplete_AllProvidersFail(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{autocompleteErr: errors.New("primary down")}
	fallback := &mockProvider{autocompleteErr: errors.New("fallback down")}
	handler := SearchAutocompleteController(primary, fallback, nop)

	c, rec := echoCtx(e, "?q=roma")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadGateway {
		t.Errorf("expected 502, got %d", rec.Code)
	}
}

func TestSearchReverse_Success(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{
		reverseResult: &geocoding.ReverseResult{Label: "Piazza Venezia, Roma", PlaceId: "N789", Lat: 41.9, Lon: 12.5},
	}
	handler := SearchReverseController(primary, nil, nop)

	c, rec := echoCtx(e, "?lat=41.9&lon=12.5")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var result geocoding.ReverseResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Label != "Piazza Venezia, Roma" {
		t.Errorf("unexpected label: %s", result.Label)
	}
}

func TestSearchReverse_InvalidLat(t *testing.T) {
	e := echo.New()
	handler := SearchReverseController(&mockProvider{}, nil, zap.NewNop())

	c, rec := echoCtx(e, "?lat=abc&lon=12.5")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestSearchReverse_MissingParams(t *testing.T) {
	e := echo.New()
	handler := SearchReverseController(&mockProvider{}, nil, zap.NewNop())

	c, rec := echoCtx(e, "")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestSearchPlace_Success(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{
		placeResult: &geocoding.PlaceResult{Label: "Colosseo", PlaceId: "ChIJrRMgU7ZhLxMRIAKX_aUZCAQ", Lat: 41.89, Lon: 12.49, Address: "Piazza del Colosseo"},
	}
	handler := SearchPlaceController(primary, nop)

	c, rec := echoCtxWithParam(e, "placeId", "ChIJrRMgU7ZhLxMRIAKX_aUZCAQ", "")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var result geocoding.PlaceResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if result.Label != "Colosseo" {
		t.Errorf("unexpected label: %s", result.Label)
	}
}

func TestSearchPlace_NotSupported(t *testing.T) {
	e := echo.New()
	nop := zap.NewNop()

	primary := &mockProvider{placeErr: geocoding.ErrPlaceDetailsNotSupported}
	handler := SearchPlaceController(primary, nop)

	c, rec := echoCtxWithParam(e, "placeId", "N123", "")
	if err := handler(c); err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
