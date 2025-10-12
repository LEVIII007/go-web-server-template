package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL            string
	LogLevel               string
	Debug                  bool
	ServiceName             string
	Hostname                string
	Environment             string
}

func LoadConfig() (*Config, error) {
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	debug := os.Getenv("DEBUG")
	if debug == "" {
		debug = "false"
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "lightning-orders"
	}

	hostname := os.Getenv("HOSTNAME")
	if hostname == "" {
		hostname = "lightning-orders"
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	return &Config{
		DatabaseURL: databaseUrl,
		LogLevel:    logLevel,
		Debug:       debug == "true",
		ServiceName: serviceName,
		Hostname:    hostname,
		Environment: environment,
	}, nil
}
