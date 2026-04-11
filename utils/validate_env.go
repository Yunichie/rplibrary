package utils

import (
	"log"
	"os"
)

func ValidateEnv() {
	required := map[string]int{
		"JWT_SECRET":  32,
		"DB_HOST":     1,
		"DB_PORT":     1,
		"DB_USER":     1,
		"DB_PASSWORD": 1,
		"DB_NAME":     1,
	}

	for key, minLen := range required {
		val := os.Getenv(key)
		if len(val) < minLen {
			log.Fatalf("Environment variable %s is missing or too short (minimum %d chars)", key, minLen)
		}
	}
}
