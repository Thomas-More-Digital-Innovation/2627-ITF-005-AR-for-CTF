// Package config loads and validates the API's environment configuration.
package config

import (
	"errors"
	"strings"
)

const defaultAddr = ":8000"

// Config contains the validated runtime settings.
type Config struct {
	DatabaseURL       string
	Addr              string
	AdminSecret       string
	StaffOverrideCode string
}

// Load reads and validates configuration using getenv.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		DatabaseURL:       getenv("DATABASE_URL"),
		Addr:              getenv("ADDR"),
		AdminSecret:       getenv("ADMIN_SECRET"),
		StaffOverrideCode: getenv("STAFF_OVERRIDE_CODE"),
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	var problems []error
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		problems = append(problems, errors.New("DATABASE_URL is required"))
	}
	if cfg.AdminSecret != "" && len(cfg.AdminSecret) < 32 {
		problems = append(problems, errors.New("ADMIN_SECRET must be at least 32 bytes"))
	}
	return cfg, errors.Join(problems...)
}
