// Package config provides configuration structures for the application.
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const defaultConfigPath = "/usr/local/etc/nelvana/config.json"

// HTTP represents the HTTP server configuration for the application.
type HTTP struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

// Database represents the database configuration for the application.
type Database struct {
	Type string `json:"type"`
	Path string `json:"path"`
	Host string `json:"host"`
	Name string `json:"name"`
	User string `json:"user"`
	Pass string `json:"pass"`
	Port string `json:"port"`
}

// Config represents the configuration for the application.
type Config struct {
	LogLevel string    `json:"log_level"`
	HTTP     *HTTP     `json:"http"`
	Database *Database `json:"database"`
}

// Load loads the configuration from a JSON file and/or environment variables.
func Load() (*Config, error) {
	c := Config{
		Database: &Database{},
		HTTP:     &HTTP{},
	}

	f, err := os.Open(defaultConfigPath)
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

	return &c, nil
}
