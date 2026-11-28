package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret      string
	GinMode        string
	TrustedProxies []string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, err
		}
	}

	cfg := Config{
		JWTSecret:      os.Getenv("JWT_SECRET"),
		GinMode:        os.Getenv("GIN_MODE"),
		TrustedProxies: strings.Split(os.Getenv("TRUSTED_PROXIES"), ","),
	}

	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	if cfg.GinMode == "" {
		cfg.GinMode = "debug"
	}

	if cfg.GinMode != "debug" && cfg.GinMode != "release" && cfg.GinMode != "test" {
		return Config{}, errors.New("GIN_MODE must be debug, release, or test")
	}

	for i, proxy := range cfg.TrustedProxies {
		cfg.TrustedProxies[i] = strings.TrimSpace(proxy)
	}

	if len(cfg.TrustedProxies) == 1 && cfg.TrustedProxies[0] == "" {
		cfg.TrustedProxies = nil
	}

	return cfg, nil
}
