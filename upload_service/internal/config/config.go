package config

import (
	"github.com/joho/godotenv"
)

var keys map[string]string

func Load() {
	err := godotenv.Load()
	if err != nil {
		panic("Error cargando el archivo .env")
	}
	keys, err = godotenv.Read()
	if err != nil {
		panic("No pudo leerse el archivo .env")
	}
}

func Get(key string) string {
	if keys == nil {
		return ""
	}
	return keys[key]
}

func GetSecretKey() string {
	return Get("SECRET_KEY")
}

func GetEncryptionKey() string {
	return Get("ENCRYPTION_KEY")
}

func GetDatabaseURL() string {
	return Get("DATABASE_URL")
}

func GetStorageURL() string {
	return Get("STORAGE_SERVICE_URL")
}

func GetStorageAPIKey() string {
	return Get("STORAGE_API_KEY")
}

func GetStorageBucket() string {
	b := Get("STORAGE_BUCKET")
	if b == "" {
		return "nocloud"
	}
	return b
}
