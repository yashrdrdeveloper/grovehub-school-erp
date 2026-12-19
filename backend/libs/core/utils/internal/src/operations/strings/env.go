package strings

import "os"

// GetEnvString returns the value of name or an empty string when it is unset.
func GetEnvString(name string) string {
	return GetEnvStringOrDefault(name, "")
}

// GetEnvStringOrDefault returns the environment value or fallback when it is empty.
func GetEnvStringOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
