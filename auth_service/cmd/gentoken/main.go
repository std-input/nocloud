package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

func main() {
	userID := flag.String("user", "test123", "user id for the JWT")
	flag.Parse()

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: no .env found, using env vars")
	}

	secretKey := os.Getenv("SECRET_KEY")
	if secretKey == "" {
		fmt.Println("Error: SECRET_KEY not set")
		os.Exit(1)
	}

	claims := jwt.MapClaims{
		"sub":  *userID,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
		"role": "user",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		fmt.Println("Error signing token:", err)
		os.Exit(1)
	}

	fmt.Println(tokenString)
}
