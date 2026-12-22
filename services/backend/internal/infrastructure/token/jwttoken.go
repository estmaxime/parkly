package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

type UserClaims struct {
	UserID uuid.UUID
	Role   string
}

func GenerateAccessToken(userID uuid.UUID, role string, signingKey []byte, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"role":    role,
		"exp":     time.Now().Add(duration).Unix(),
		"iat":     time.Now().Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString(signingKey)
	if err != nil {
		return "", fmt.Errorf("token.GenerateAccessToken: sign: %w", err)
	}
	return signed, nil
}

func ValidateAccessToken(tokenStr string, signingKey []byte) (*UserClaims, error) {
	parsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return signingKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("token.ValidateAccessToken: parse: %w", err)
	}

	if !parsed.Valid {
		return nil, fmt.Errorf("token.ValidateAccessToken: invalid token")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("token.ValidateAccessToken: invalid claims type")
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return nil, fmt.Errorf("token.ValidateAccessToken: missing user_id claim")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("token.ValidateAccessToken: invalid user_id: %w", err)
	}

	role, _ := claims["role"].(string)

	return &UserClaims{
		UserID: userID,
		Role:   role,
	}, nil
}

// GenerateRefreshToken returns a new refresh token. It is a secret, so it stays a
// UUIDv4: a UUIDv7, which stored rows use as their id, starts with the time it was made.
func GenerateRefreshToken() string {
	return uuid.New().String()
}
