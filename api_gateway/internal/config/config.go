package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() {
	godotenv.Load()
}

func GetPort() string {
	p := os.Getenv("PORT")
	if p == "" {
		return "8080"
	}
	return p
}

func GetSecretKey() string {
	return os.Getenv("SECRET_KEY")
}

func GetUploadURL() string {
	return os.Getenv("UPSTREAM_UPLOAD")
}

func GetReadURL() string {
	return os.Getenv("UPSTREAM_READ")
}

func GetAuthURL() string {
	return os.Getenv("UPSTREAM_AUTH")
}

func GetRateLimit() int {
	v := os.Getenv("RATE_LIMIT")
	if v == "" {
		return 100
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 100
	}
	return n
}
