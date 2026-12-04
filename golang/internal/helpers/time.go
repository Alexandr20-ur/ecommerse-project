package helpers

import (
	"fmt"
	"os"
	"time"
)

func ParseDuration(key string, defaultValue time.Duration) time.Duration {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultValue
	}

	// time.ParseDuration понимает "1h", "45m", "30s", "1h30m" и т.д.
	duration, err := time.ParseDuration(valStr)
	if err != nil {
		panic(fmt.Sprintf("invalid duration for %s: %v", key, err))
	}

	return duration
}
