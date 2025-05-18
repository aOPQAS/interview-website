package jwtUtil

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestGenerateAccessToken(t *testing.T) {
	studentID := "12345"

	tokenStr, err := GenerateAccessToken(studentID)
	require.NoError(t, err)
	require.NotEmpty(t, tokenStr)

	token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(SigningKeyAccess), nil
	})
	require.NoError(t, err)
	require.True(t, token.Valid)

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	require.True(t, ok)
	require.Equal(t, studentID, claims.Subject)
	require.WithinDuration(t, time.Now().Add(accesstokenTTL), claims.ExpiresAt.Time, time.Minute)
	require.WithinDuration(t, time.Now(), claims.IssuedAt.Time, time.Minute)
}
