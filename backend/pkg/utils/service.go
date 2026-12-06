package utils

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func SignJWT(id uuid.UUID, role string, tokenType string, ttl time.Duration, secret string) (string, error) {
	now := time.Now()
	claims := models.JWTClaims{
		UserID:    id,
		Role:      role,
		TokenType: tokenType,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseJWT(tokenStr, secret, tokenType string) (*models.JWTClaims, error) {
	claims := &models.JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid || claims.TokenType != tokenType {
		return nil, models.ErrInvalidToken
	}
	return claims, nil
}
