package config

type CalendarProviderConfig struct {
	RedirectUri string   `toml:"redirectUri" yaml:"redirectUri"`
	ClientID    string   `toml:"clientId" yaml:"clientId"`
	AuthURL     string   `toml:"authUrl" yaml:"authUrl"`
	TokenURL    string   `toml:"tokenUrl" yaml:"tokenUrl"`
	Scopes      []string `toml:"scopes" yaml:"scopes"`
}
