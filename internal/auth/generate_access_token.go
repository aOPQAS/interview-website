package auth

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

const accesstokenTTL = 2 * time.Hour

var SigningKeyAccess string

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	SigningKeyAccess = os.Getenv("ACCESS_SIGNING_KEY")
	if SigningKeyAccess == "" {
		panic("ACCESS_SIGNING_KEY is not set in .env file")
	}
}

func GenerateAccessToken(studentID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   studentID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(accesstokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(SigningKeyAccess))
}
