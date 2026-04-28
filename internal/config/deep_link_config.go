package config

type DeepLinkEntry struct {
	URL           string            `toml:"url" yaml:"url"`
	RequestBody   map[string]string `toml:"requestBody" yaml:"requestBody"`
	NotifyEnabled bool              `toml:"notifyEnabled" yaml:"notifyEnabled" json:"notifyEnabled"`
}
