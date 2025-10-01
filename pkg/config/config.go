package config

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the application.
type Config struct {
	ServerPort    string `envconfig:"SERVER_PORT" default:"8080"`
	DatabaseURL   string `envconfig:"DATABASE_URL" required:"true"`
	RedisURL      string `envconfig:"REDIS_URL" required:"true"`
	KafkaBrokers  string `envconfig:"KAFKA_BROKERS" required:"true"`
}

// Load reads configuration from environment variables.
// It also loads a .env file if present.
func Load() (*Config, error) {
	// Load .env file if it exists, but don't error if it doesn't.
	_ = godotenv.Load()

	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
```
