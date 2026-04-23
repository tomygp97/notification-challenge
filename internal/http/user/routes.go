package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterUsersRoutes(r chi.Router, h *Handler, authMiddleware func(http.Handler) http.Handler) {
	// public routes
	r.Route("/login", func(r chi.Router) {
		r.Post("/", h.Login)
	})
	r.Route("/register", func(r chi.Router) {
		r.Post("/", h.CreateUser)
	})

	// protected routes
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Route("/users", func(r chi.Router) {
			r.Get("/", h.GetUsers)
			r.Get("/{id}", h.GetUserByID)
			r.Put("/{id}", h.UpdateUser)
			r.Delete("/{id}", h.DeleteUser)
		})
		r.Route("/logout", func(r chi.Router) {
			r.Post("/", h.Logout)
		})
	})
}
