package interceptor

import (
	"be-terramesh-user-service/internal/shared"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type AccessTokenClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func VerifyAccessToken(tokenStr, accessSecret string) (*AccessTokenClaims, error) {
	claims := &AccessTokenClaims{}
	parsed, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode tanda tangan JWT tidak sesuai: %v", token.Header["alg"])
			}
			return []byte(accessSecret), nil
		},
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, shared.ErrExpiredAccessToken
		}
		return nil, shared.ErrInvalidAccessToken
	}

	if !parsed.Valid || claims.Subject == "" || claims.Role == "" || claims.ID == "" || claims.ExpiresAt == nil {
		return nil, shared.ErrInvalidAccessToken
	}

	return claims, nil
}
