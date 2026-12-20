package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	APIPort string

	DatabaseURL string

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	WorkerID          string
	WorkerConcurrency int

	JobDefaultMaxAttempts int
	JobLeaseDuration      time.Duration
	JobHeartbeatInterval  time.Duration
}

func Load() (*Config, error) {
	// .env is optional. Production uses environment variables.
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:        getEnv("APP_ENV", "development"),
		APIPort:       getEnv("API_PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		WorkerID:      getEnv("WORKER_ID", "worker-local-1"),
	}

	var err error

	cfg.RedisDB, err = getInt("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	cfg.WorkerConcurrency, err = getInt("WORKER_CONCURRENCY", 10)
	if err != nil {
		return nil, err
	}

	cfg.JobDefaultMaxAttempts, err = getInt("JOB_DEFAULT_MAX_ATTEMPTS", 5)
	if err != nil {
		return nil, err
	}

	leaseSeconds, err := getInt("JOB_LEASE_SECONDS", 60)
	if err != nil {
		return nil, err
	}

	heartbeatSeconds, err := getInt("JOB_HEARTBEAT_SECONDS", 15)
	if err != nil {
		return nil, err
	}

	cfg.JobLeaseDuration = time.Duration(leaseSeconds) * time.Second
	cfg.JobHeartbeatInterval = time.Duration(heartbeatSeconds) * time.Second

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if cfg.RedisAddr == "" {
		return nil, fmt.Errorf("REDIS_ADDR cannot be empty")
	}

	if cfg.WorkerConcurrency < 1 {
		return nil, fmt.Errorf("WORKER_CONCURRENCY must be at least 1")
	}

	if cfg.JobDefaultMaxAttempts < 1 {
		return nil, fmt.Errorf("JOB_DEFAULT_MAX_ATTEMPTS must be at least 1")
	}

	if cfg.JobLeaseDuration <= 0 || cfg.JobHeartbeatInterval <= 0 {
		return nil, fmt.Errorf("job lease and heartbeat durations must be positive")
	}

	if cfg.JobHeartbeatInterval >= cfg.JobLeaseDuration {
		return nil, fmt.Errorf("JOB_HEARTBEAT_SECONDS must be less than JOB_LEASE_SECONDS")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}

	return parsed, nil
}
