package notification

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	domainNotification "github.com/tomygp97/notification-challenge/internal/domain/notification"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/http/respond"
	"github.com/tomygp97/notification-challenge/internal/shared"
)

type NotificationService interface {
	GetNotificationsByUserID(ctx context.Context, userID string) ([]domainNotification.Notification, error)
	CreateNotification(ctx context.Context, title, content string, channel domainNotification.Channel, userID string) (*domainNotification.Notification, error)
	UpdateNotification(ctx context.Context, id string, title, content string, channel domainNotification.Channel, userID string) (*domainNotification.Notification, error)
	DeleteNotification(ctx context.Context, id string, userID string) (deleted bool, err error)
}

type Handler struct {
	svc NotificationService
}

func NewHandler(svc NotificationService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetNotificationsByUserID(w http.ResponseWriter, r *http.Request) {
	userID, ok := shared.GetUserID(r.Context())
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	notifications, err := h.svc.GetNotificationsByUserID(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := make([]NotificationResponse, 0, len(notifications))
	for _, n := range notifications {
		response = append(response, toNotificationResponse(n))
	}
	if err := respond.JSON(w, http.StatusOK, response); err != nil {
		slog.Error("encode get notifications by user id response", "err", err)
	}
}

func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
	userID, ok := shared.GetUserID(r.Context())
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req NotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	notification, err := h.svc.CreateNotification(r.Context(), req.Title, req.Content, req.Channel, userID)
	if err != nil {
		switch {
		case errors.Is(err, domainNotification.ErrInvalidTitle),
			errors.Is(err, domainNotification.ErrInvalidContent),
			errors.Is(err, domainNotification.ErrInvalidChannel),
			errors.Is(err, domainNotification.ErrInvalidChannelValue),
			errors.Is(err, domainNotification.ErrInvalidUserID):
			respond.Error(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("create notification", "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, toNotificationResponse(*notification)); err != nil {
		slog.Error("encode create notification response", "err", err)
	}
}

func (h *Handler) UpdateNotification(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID, ok := shared.GetUserID(r.Context())
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req NotificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	notification, err := h.svc.UpdateNotification(r.Context(), id, req.Title, req.Content, req.Channel, userID)
	if err != nil {
		switch {
		case errors.Is(err, domainNotification.ErrInvalidTitle),
			errors.Is(err, domainNotification.ErrInvalidContent),
			errors.Is(err, domainNotification.ErrInvalidChannel),
			errors.Is(err, domainNotification.ErrInvalidChannelValue),
			errors.Is(err, domainNotification.ErrInvalidUserID):
			respond.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domainNotification.ErrForbidden):
			respond.Error(w, http.StatusForbidden, err.Error())
		default:
			slog.Error("update notification", "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, toNotificationResponse(*notification)); err != nil {
		slog.Error("encode update notification response", "err", err)
	}
}

func (h *Handler) DeleteNotification(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID, ok := shared.GetUserID(r.Context())
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	deleted, err := h.svc.DeleteNotification(r.Context(), id, userID)
	if err != nil {
		switch {
		case errors.Is(err, domainNotification.ErrInvalidID):
			respond.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domainNotification.ErrForbidden):
			respond.Error(w, http.StatusForbidden, err.Error())
		default:
			slog.Error("delete notification", "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, DeleteNotificationResponse{
		ID:      id,
		Deleted: deleted,
	}); err != nil {
		slog.Error("encode delete notification response", "id", id, "err", err)
	}
}
