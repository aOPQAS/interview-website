package auth

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

var SigningRefreshKey string

const refreshTokenTTL = 30 * 24 * time.Hour

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	SigningRefreshKey = os.Getenv("REFRESH_SIGNING_KEY")
	if SigningRefreshKey == "" {
		panic("REFRESH_SIGNING_KEY is not set in .env file")
	}
}

func GenerateRefreshToken(studentID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   studentID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshTokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(SigningRefreshKey))
}
