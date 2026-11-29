package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTSecret      string
	GinMode        string
	TrustedProxies []string
	AllowedOrigins []string
	RedisURL       string
	RedisPassword  string
	RedisDB        int
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, err
		}
	}

	redisDB := 0

	if value := os.Getenv("REDIS_DB"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return Config{}, errors.New("REDIS_DB must be a non-negative integer")
		}

		redisDB = parsed
	}

	cfg := Config{
		JWTSecret:      os.Getenv("JWT_SECRET"),
		GinMode:        os.Getenv("GIN_MODE"),
		TrustedProxies: strings.Split(os.Getenv("TRUSTED_PROXIES"), ","),
		AllowedOrigins: strings.Split(os.Getenv("ALLOWED_ORIGINS"), ","),
		RedisURL:       os.Getenv("REDIS_URL"),
		RedisPassword:  os.Getenv("REDIS_PASSWORD"),
		RedisDB:        redisDB,
	}

	if cfg.RedisURL == "" {
		return Config{}, errors.New("REDIS_URL is required")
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

	for i, origin := range cfg.AllowedOrigins {
		cfg.AllowedOrigins[i] = strings.TrimSpace(origin)
	}

	if len(cfg.AllowedOrigins) == 1 && cfg.AllowedOrigins[0] == "" {
		cfg.AllowedOrigins = nil
	}

	return cfg, nil
}
