package jwtUtil

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	SigningRefreshKey = "fj2kiuj219-2jgkJG(UJ!gJG209G1G)"
	refreshTokenTTL   = 30 * 24 * time.Hour
)

func GenerateRefreshToken(studentID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   studentID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshTokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(SigningRefreshKey))
}
