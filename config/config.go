package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// config model
type Config struct {
	AppEnv  string
	AppPort string

	// psql
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBTimezone string

	// jwt
	JWTSECRET string

	// nats
	NATSURL            string
	NATSClientName     string
	NATSConnectTimeout time.Duration
	NATSReconnectWait  time.Duration
	NATSMaxReconnects  int
}

// load config
func LoadConfig() (*Config, error) {

	for _, envFile := range []string{".env", "config/.env", "../config/.env"} {
		if err := godotenv.Load(envFile); err == nil {
			break
		}
	}

	natsConnectTimeout, err := time.ParseDuration(
		os.Getenv("NATS_CONNECT_TIMEOUT"),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid NATS_CONNECT_TIMEOUT: %w", err)
	}

	natsReconnectWait, err := time.ParseDuration(
		os.Getenv("NATS_RECONNECT_WAIT"),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid NATS_RECONNECT_WAIT: %w", err)
	}

	natsMaxReconnects, err := strconv.Atoi(
		os.Getenv("NATS_MAX_RECONNECTS"),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid NATS_MAX_RECONNECTS: %w", err)
	}

	cfg := &Config{
		AppEnv:  os.Getenv("APP_ENV"),
		AppPort: os.Getenv("APP_PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),
		DBTimezone: os.Getenv("DB_TIMEZONE"),

		JWTSECRET: os.Getenv("JWT_SECRET"),

		NATSURL:            os.Getenv("NATS_URL"),
		NATSClientName:     os.Getenv("NATS_CLIENT_NAME"),
		NATSConnectTimeout: natsConnectTimeout,
		NATSReconnectWait:  natsReconnectWait,
		NATSMaxReconnects:  natsMaxReconnects,
	}

	if cfg.DBUser == "" {
		return nil, fmt.Errorf("DB_USER is required")
	}
	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	if cfg.DBName == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}

	if _, err := strconv.Atoi(cfg.AppPort); err != nil {
		return nil, fmt.Errorf("invalid APP_PORT: %w", err)
	}

	if _, err := strconv.Atoi(cfg.DBPort); err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %w", err)
	}

	if _, err := time.LoadLocation(cfg.DBTimezone); err != nil {
		return nil, fmt.Errorf("invalid DB_TIMEZONE: %w", err)
	}

	return cfg, nil
}
