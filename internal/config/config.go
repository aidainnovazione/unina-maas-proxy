package config

import (
	"fmt"
	"log"
	"maas-proxy/pkg/logger"
	"os"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

var config Configuration

const (
	defaultConfigFilePath      = "res/configuration.yaml"
	defaultStaticResourcesPath = "web"
	defaultPort                = 8080
)

type Configuration struct {
	Service ServiceConfig `toml:"service" yaml:"service"`

	Log               logger.LoggerConfig               `toml:"log" yaml:"log"`
	Authentication    Authentication                    `toml:"authentication" yaml:"authentication"`
	Clients           map[string]ClientConfig           `toml:"clients" yaml:"clients"`
	CalendarProviders map[string]CalendarProviderConfig `toml:"calendarProviders" yaml:"calendarProviders"`
	Map               MapConfig                         `toml:"map" yaml:"map"`
	UiSettings        UiSettingsConfig                  `toml:"uiSettings" yaml:"uiSettings"`
	Features          map[string]bool                   `toml:"features" yaml:"features"`
	GeocodingProvider string                            `toml:"geocodingProvider" yaml:"geocodingProvider"`
	Geocoding         GeocodingConfig                   `toml:"geocoding" yaml:"geocoding"`
	DeepLinks         map[string]DeepLinkEntry          `toml:"deepLinks" yaml:"deepLinks"`
}

func LoadConfig() error {
	// Reset global config to prevent stale values leaking between calls (e.g. in tests).
	config = Configuration{}

	// Use a per-call FlagSet so LoadConfig can be called multiple times in tests
	// without pflag panicking on "flag redefined".
	fs := pflag.NewFlagSet(os.Args[0], pflag.ContinueOnError)

	var filePath string
	fs.StringVarP(&filePath, "conf", "c", defaultConfigFilePath, fmt.Sprintf("Specify local configuration file path. default: %s", defaultConfigFilePath))
	fs.StringVarP(&config.Service.StaticResourcesPath, "static", "s", defaultStaticResourcesPath, fmt.Sprintf("Specify static web configuration folder path. default: %s", defaultStaticResourcesPath))
	fs.Int64VarP(&config.Service.Port, "port", "p", defaultPort, fmt.Sprintf("Specify the port to listen on. default: %d", defaultPort))

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fs.PrintDefaults()
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		return fmt.Errorf("failed to parse flags: %w", err)
	}

	// Initialize Viper
	v := viper.New()

	// Set default values for config keys (optional but recommended)
	v.SetDefault("Service.StaticResourcesPath", defaultStaticResourcesPath)
	v.SetDefault("Service.Port", defaultPort)
	v.SetDefault("Service.SkipUrls", []string{"/api/health", "/api/config"})

	// Bind flags to Viper keys
	if err := v.BindPFlag("Service.StaticResourcesPath", fs.Lookup("static")); err != nil {
		return fmt.Errorf("failed to bind static flag: %w", err)
	}
	if err := v.BindPFlag("Service.Port", fs.Lookup("port")); err != nil {
		return fmt.Errorf("failed to bind port flag: %w", err)
	}

	// Load the configuration file
	v.SetConfigFile(filePath)
	log.Printf("Loading configuration from: %s\n", filePath)
	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read configuration file: %w", err)
	}
	log.Printf("Config file used: %s\n", v.ConfigFileUsed())

	// Override configuration with flags (Viper automatically handles this)
	// Unmarshal the configuration into the Configuration struct
	if err := v.Unmarshal(&config); err != nil {
		return fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	return nil
}

// GetConfig returns the loaded configuration.
func GetConfig() *Configuration {
	return &config
}
