package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/tomygp97/notification-challenge/internal/http/user"
)

type HTTPHandler struct {
	User *user.Handler
}

func NewRouter(h *HTTPHandler, authMiddleware func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()

	user.RegisterUsersRoutes(r, h.User, authMiddleware)

	return r
}
