package config

import (
	"os"

	"github.com/joho/godotenv"
)

func Load() {
	godotenv.Load()
}

func GetAPIKey() string {
	return os.Getenv("API_KEY")
}

func GetStoragePath() string {
	path := os.Getenv("STORAGE_PATH")
	if path == "" {
		path = "/data/storage"
	}
	return path
}
