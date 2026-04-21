package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/tomygp97/notification-challenge/internal/infrastructure/crypto"
	"github.com/tomygp97/notification-challenge/internal/shared"
)

type UserTokenReader interface {
	GetTokenVersionByUserID(ctx context.Context, userID string) (int, error)
}

func AuthMiddleware(jwtManager crypto.JWTManager, userReader UserTokenReader) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing token", http.StatusUnauthorized)
				return
			}

			// parseo seguro del bearer token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			// Validar JWT
			userID, _, tokenVersion, err := jwtManager.Validate(token)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// validar contra la DB
			dbTokenVersion, err := userReader.GetTokenVersionByUserID(r.Context(), userID)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			if dbTokenVersion != tokenVersion {
				http.Error(w, "Token Expired", http.StatusUnauthorized)
				return
			}

			// Guardar userID en el context
			ctx := context.WithValue(r.Context(), shared.UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
