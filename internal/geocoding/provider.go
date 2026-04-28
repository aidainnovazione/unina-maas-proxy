package geocoding

import (
	"context"
	"errors"
)

// AutocompleteResult represents a geocoding autocomplete suggestion.
type AutocompleteResult struct {
	Label   string  `json:"label"`
	PlaceId string  `json:"placeId"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

// ReverseResult represents the result of a reverse geocoding lookup.
type ReverseResult struct {
	Label   string  `json:"label"`
	PlaceId string  `json:"placeId"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

// PlaceResult represents the detailed result for a specific place.
type PlaceResult struct {
	Label   string  `json:"label"`
	PlaceId string  `json:"placeId"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Address string  `json:"address"`
}

// ErrPlaceDetailsNotSupported is returned by providers that do not support PlaceDetails.
var ErrPlaceDetailsNotSupported = errors.New("place details not available with current provider")

// GeocodingProvider defines the interface for geocoding operations.
type GeocodingProvider interface {
	// Autocomplete returns location suggestions for the given query string.
	Autocomplete(ctx context.Context, query, lang string) ([]AutocompleteResult, error)
	// Reverse performs a reverse geocoding lookup for the given coordinates.
	Reverse(ctx context.Context, lat, lon float64, lang string) (*ReverseResult, error)
	// PlaceDetails returns detailed information for a place identified by placeId.
	PlaceDetails(ctx context.Context, placeId, lang string) (*PlaceResult, error)
}
