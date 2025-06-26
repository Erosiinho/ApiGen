package data

const Config = `package config

import "%s"

type Config struct {
	Port     string
	BasePath string
	Version  string
}

func Load() *Config {
	return &Config{
		Port:     getEnv("PORT", "8080"),
		BasePath: "%s",
		Version:  "%s",
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
`
