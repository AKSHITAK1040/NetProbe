package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr      string
	GRPCAddr      string
	PostgresDSN   string
	RedisAddr     string
	ServiceName   string
	ServicePort   int
	PollInterval  time.Duration
	RequestTimeout time.Duration
	TargetURL     string
	RegistryURL   string
	CollectorURL  string
}

func Load() Config {
	return Config{
		HTTPAddr:      getenv("HTTP_ADDR", ":8080"),
		GRPCAddr:      getenv("GRPC_ADDR", ":9090"),
		PostgresDSN:   os.Getenv("POSTGRES_DSN"),
		RedisAddr:     os.Getenv("REDIS_ADDR"),
		ServiceName:   getenv("SERVICE_NAME", "netprobe"),
		ServicePort:   getenvInt("SERVICE_PORT", 8080),
		PollInterval:  getenvDuration("POLL_INTERVAL", 5*time.Second),
		RequestTimeout: getenvDuration("REQUEST_TIMEOUT", 2*time.Second),
		TargetURL:     os.Getenv("TARGET_URL"),
		RegistryURL:   getenv("REGISTRY_URL", "http://localhost:8080"),
		CollectorURL:  getenv("COLLECTOR_URL", "http://localhost:8082"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if parsed, err := time.ParseDuration(v); err == nil {
			return parsed
		}
	}
	return fallback
}
