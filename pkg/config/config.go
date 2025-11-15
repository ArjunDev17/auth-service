package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// Config holds application configuration values.
type Config struct {
	JWTSecret          string        // secret for HS256 signing
	AccessTokenTTL     time.Duration // access token time to live
	RefreshTokenTTL    time.Duration // refresh token time to live
	RedisAddr          string        // address for Redis
	RedisPassword      string        // password for Redis
	RedisDB            int           // DB index for Redis
	ServerPort         string        // HTTP server port
}

// LoadConfig loads config from environment variables with sane defaults.
func LoadConfig() *Config {
	// Get secret from env or fallback to a local dev secret.
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me" // default dev secret - change in production
	}

	// Parse access TTL in minutes, default 15m.
	accessMin := 15
	if v := os.Getenv("ACCESS_TOKEN_MINUTES"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			accessMin = parsed
		}
	}

	// Parse refresh TTL in days, default 7 days.
	refreshDays := 7
	if v := os.Getenv("REFRESH_TOKEN_DAYS"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			refreshDays = parsed
		}
	}

	// Redis config defaults
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisPass := os.Getenv("REDIS_PASSWORD")
	redisDB := 0
	if v := os.Getenv("REDIS_DB"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			redisDB = parsed
		}
	}

	// Server port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	cfg := &Config{
		JWTSecret:       secret,
		AccessTokenTTL:  time.Duration(accessMin) * time.Minute,
		RefreshTokenTTL: time.Duration(refreshDays) * 24 * time.Hour,
		RedisAddr:       redisAddr,
		RedisPassword:   redisPass,
		RedisDB:         redisDB,
		ServerPort:      port,
	}

	// Basic sanity check for secret length for dev warning
	if len(cfg.JWTSecret) < 10 {
		log.Println("WARNING: JWT secret is weak/short; change for production.")
	}

	return cfg
}
