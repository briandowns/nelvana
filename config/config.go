// Package config provides configuration structures for the application.
package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
)

// HTTP represents the HTTP server configuration for the application.
type HTTP struct {
	Host string `json:"host" env:"NELVANA_HOST"`
	Port string `json:"port" env:"NELVANA_PORT" envDefault:"8080"`
}

// Database represents the database configuration for the application.
type Database struct {
	Type string `json:"type" env:"NEVALAN_DB_TYPE" envDefault:"sqlite"`
	Path string `json:"path" env:"NELVANA_DB_PATH" envDefault:"/usr/local/var/db/nelvana.db"`
	Host string `json:"host"`
	Name string `json:"name"`
	User string `json:"user"`
	Pass string `json:"pass"`
	Port string `json:"port"`
}

// Config represents the configuration for the application.
type Config struct {
	LogLevel string    `json:"log_level" env:"LOG_LEVEL" envDefault:"info"`
	HTTP     *HTTP     `json:"http"`
	Database *Database `json:"database"`
}

// Load loads the configuration from a JSON file and/or environment variables.
func Load() (*Config, error) {
	c := Config{
		Database: &Database{},
		HTTP:     &HTTP{},
	}

	// Check if config file is specified via environment variable
	configFile := os.Getenv("NELVANA_CONFIG_FILE")
	if configFile != "" {
		f, err := os.Open(configFile)
		if err != nil {
			return nil, err
		}
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Fprintln(os.Stderr, "error: failed to close config file:", err)
			}
		}()

		if err := json.NewDecoder(f).Decode(&c); err != nil {
			return nil, err
		}
	}

	// Parse environment variables (will override config file values)
	if err := env.Parse(&c); err != nil {
		return nil, err
	}

	return &c, nil
}
