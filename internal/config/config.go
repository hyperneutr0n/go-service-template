package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	Environment string
	DSN         string
	TokenSecret string
	Port        int
}

func LoadConfig() Config {
	env := getEnvOptional("APP_ENV", "development")
	if env != "development" && env != "production" {
		slog.Warn(
			"Invalid APP_ENV variable value, using development as default",
			slog.String("provided_value", env),
		)
		env = "development"
	}

	port, err := strconv.Atoi(getEnvOptional("APP_PORT", "9000"))
	if err != nil {
		slog.Error("Failed when parsing port", slog.String("error_message", err.Error()))
	}

	config := Config{
		Environment: env,
		DSN:         getDSN(),
		TokenSecret: getEnvRequired("TOKEN_SECRET"),
		Port:        port,
	}

	return config
}

func getEnvOptional(key string, fallback string) string {
	val, exists := os.LookupEnv(key)
	if !exists {
		slog.Warn("Optional environment variable missing, using default",
			slog.String("env_var", key),
			slog.String("default_applied", fallback),
		)
		return fallback
	}
	return val
}

func getEnvRequired(key string) string {
	val, exists := os.LookupEnv(key)
	if !exists {
		slog.Error("Required environment variable missing! Cannot start application.",
			slog.String("env_var", key),
		)
		os.Exit(1)
	}
	return val
}

func getDSN() string {
	host := getEnvRequired("DB_HOST")
	port := getEnvRequired("DB_PORT")
	database := getEnvRequired("DB_DATABASE")
	username := getEnvRequired("DB_USERNAME")
	password := getEnvRequired("DB_PASSWORD")
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", username, password, host, port, database)
	return dsn
}
