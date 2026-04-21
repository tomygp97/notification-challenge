package crypto

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager interface {
	Generate(userID string, email string, tokenVersion int) (string, error)
	Validate(token string) (userID string, email string, tokenVersion int, err error)
}

type jwtManager struct {
	secretKey     string
	tokenDuration time.Duration
}

func NewJWTManager(secretKey string, tokenDuration time.Duration) JWTManager {
	return &jwtManager{
		secretKey:     secretKey,
		tokenDuration: tokenDuration,
	}
}

type Claims struct {
	UserID       string `json:"user_id"`
	Email        string `json:"email"`
	TokenVersion int    `json:"token_version"`
	jwt.RegisteredClaims
}

func (m *jwtManager) Generate(userID string, email string, tokenVersion int) (string, error) {
	claims := &Claims{
		UserID:       userID,
		Email:        email,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.tokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.secretKey))
}

func (m *jwtManager) Validate(tokenString string) (string, string, int, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.secretKey), nil
	})
	if err != nil {
		return "", "", 0, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return "", "", 0, errors.New("invalid token")
	}

	return claims.UserID, claims.Email, claims.TokenVersion, nil
}
