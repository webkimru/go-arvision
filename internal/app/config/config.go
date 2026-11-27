// Package config loads and validates application configuration from environment
// variables and an optional local .env file.
package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type (
	Config struct {
		App    App    `json:"app"`
		Log    Log    `json:"logger"`
		HTTP   HTTP   `json:"http"`
		SQLite SQLite `json:"sqlite"`
		Views  Views  `json:"views"`
		Static Static `json:"static"`
	}

	App struct {
		BuildName    string `json:"build_name" env:"APP_BUILD_NAME"`
		BuildVersion string `json:"build_version" env:"APP_BUILD_VERSION"`
		BuildCommit  string `json:"build_commit" env:"APP_BUILD_COMMIT"`
		BuildDate    string `json:"build_date" env:"APP_BUILD_DATE"`
	}

	Log struct {
		Level string `json:"log_level" env:"APP_LOG_LEVEL" env-default:"info"`
	}

	HTTP struct {
		Port string `json:"http_port" env:"APP_HTTP_PORT" env-default:"8080"`
	}

	SQLite struct {
		Path string `json:"database_path" env:"APP_DB_PATH" env-default:"./data.db"`
	}

	Views struct {
		Dir string `json:"views_dir" env:"APP_VIEWS_DIR" env-default:"./views"`
	}

	Static struct {
		Dir string `json:"static_dir" env:"APP_STATIC_DIR" env-default:"./static"`
	}
)

// New loads configuration from a local .env file when present (useful for local development),
// falling back to process environment variables (e.g., injected by systemd in production).
func New() (*Config, error) {
	var cfg Config

	_, err := os.Stat(".env")
	if err == nil {
		if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
			return nil, fmt.Errorf("config - New - cleanenv.ReadConfig(.env): %w", err)
		}
		return &cfg, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config - New - os.Stat(.env): %w", err)
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("config - New - cleanenv.ReadEnv(): %w", err)
	}

	return &cfg, nil
}
