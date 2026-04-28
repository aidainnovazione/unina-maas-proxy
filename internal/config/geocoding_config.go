package config

type BoundingBox struct {
	LowLat  float64 `toml:"lowLat" yaml:"lowLat" json:"lowLat"`
	LowLon  float64 `toml:"lowLon" yaml:"lowLon" json:"lowLon"`
	HighLat float64 `toml:"highLat" yaml:"highLat" json:"highLat"`
	HighLon float64 `toml:"highLon" yaml:"highLon" json:"highLon"`
}

type GeocodingConfig struct {
	DefaultLanguage string          `toml:"defaultLanguage" yaml:"defaultLanguage" json:"defaultLanguage"`
	Nominatim       NominatimConfig `toml:"nominatim" yaml:"nominatim" json:"nominatim"`
	GoogleMaps      GoogleMapsConfig `toml:"googleMaps" yaml:"googleMaps" json:"googleMaps"`
}

type NominatimConfig struct {
	PlaceUrl   string `toml:"placeUrl" yaml:"placeUrl" json:"placeUrl"`
	SearchUrl  string `toml:"searchUrl" yaml:"searchUrl" json:"searchUrl"`
	ReverseUrl string `toml:"reverseUrl" yaml:"reverseUrl" json:"reverseUrl"`
}

type GoogleMapsConfig struct {
	ApiKey              string       `toml:"apiKey" yaml:"apiKey" json:"apiKey"`
	PlacesUrl           string       `toml:"placesUrl" yaml:"placesUrl" json:"placesUrl"`
	PlaceDetailsBaseUrl string       `toml:"placeDetailsBaseUrl" yaml:"placeDetailsBaseUrl" json:"placeDetailsBaseUrl"`
	GeocodingUrl        string       `toml:"geocodingUrl" yaml:"geocodingUrl" json:"geocodingUrl"`
	BoundingBox         *BoundingBox `toml:"boundingBox" yaml:"boundingBox" json:"boundingBox"`
}
