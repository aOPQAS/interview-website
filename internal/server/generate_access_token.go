package server

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	signingKeyAcces = "f1njJfj12fjJMGKJOofj!(fFJ11)"
	accesstokenTTL  = 1 * time.Hour
)

func generateAccessToken(studentID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   studentID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(accesstokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(signingKeyAcces))
}
