package main

import (
	"os"
	"strconv"
	"time"
)

func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}

	return fallback
}

func getIntEnv(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		i, err := strconv.Atoi(value)
		if err != nil {
			fatal("unable to parse env var as an int", "env_var", key, "env_value", value, "error", err)
		}

		return i
	}
	logger.Debug("env var not set, falling back to default value", "env_var", key, "fallback_value", fallback)

	return fallback
}

func getBoolEnv(key string, fallback bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		b, err := strconv.ParseBool(value)
		if err != nil {
			fatal("unable to parse env var as a bool", "env_var", key, "env_value", value, "error", err)
		}

		return b
	}
	logger.Debug("env var not set, falling back to default value", "env_var", key, "fallback_value", fallback)

	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if value, ok := os.LookupEnv(key); ok {
		d, err := time.ParseDuration(value)
		if err != nil {
			fatal("unable to parse env var as a duration", "env_var", key, "env_value", value, "error", err)
		}

		return d
	}
	logger.Debug("env var not set, falling back to default value", "env_var", key, "fallback_value", fallback)

	return fallback
}
