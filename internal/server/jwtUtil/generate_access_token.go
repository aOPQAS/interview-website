package jwtUtil

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const accesstokenTTL = 2 * time.Hour
const SigningKeyAccess = "finjfj12fjJMGKJOofj!(fFJ11)"

func GenerateAccessToken(studentID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   studentID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(accesstokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(SigningKeyAccess))
}
