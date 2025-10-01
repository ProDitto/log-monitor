package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config holds the application configuration.
type Config struct {
	ServerPort         string `envconfig:"SERVER_PORT" default:"8080"`
	DatabaseURL        string `envconfig:"DATABASE_URL" required:"true"`
	RedisURL           string `envconfig:"REDIS_URL" required:"true"`
	KafkaBrokers       string `envconfig:"KAFKA_BROKERS" required:"true"`
	JWTSecret          string `envconfig:"JWT_SECRET" required:"true"`
	KafkaLogsTopic     string `envconfig:"KAFKA_LOGS_TOPIC" default:"logs.ingest"`
	KafkaConsumerGroup string `envconfig:"KAFKA_CONSUMER_GROUP" default:"log-processor-group"`
}

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	// Attempt to load .env file, but don't fail if it's not present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	var cfg Config
	err := envconfig.Process("", &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
