package config

import "os"

const (
	defaultPort   = "18006"
	defaultDBPath = "blog.db"
)

type Config struct {
	Port   string
	DBPath string
}

func Load() Config {
	return Config{
		Port:   envOrDefault("PORT", defaultPort),
		DBPath: envOrDefault("DB_PATH", defaultDBPath),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
