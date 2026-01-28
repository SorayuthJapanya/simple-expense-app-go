package config

import "os"

type Config struct {
	DATABASE_DSN string
}

func LoadConfig() *Config {
	return &Config{
		DATABASE_DSN: os.Getenv("DATABASE_DSN"),
	}
}

func GetEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
