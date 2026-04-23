package notification

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterNotificationsRoutes(r chi.Router, h *Handler, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Route("/notifications", func(r chi.Router) {
			r.Get("/", h.GetNotificationsByUserID)
			r.Post("/", h.CreateNotification)
			r.Put("/{id}", h.UpdateNotification)
			r.Delete("/{id}", h.DeleteNotification)
		})
	})
}
