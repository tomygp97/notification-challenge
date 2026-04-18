package user

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
	"github.com/tomygp97/notification-challenge/internal/infrastructure/http/respond"
)

type UserService interface {
	GetUsers(ctx context.Context) ([]domainUser.User, error)
	GetUserByID(ctx context.Context, id string) (*domainUser.User, error)
	CreateUser(ctx context.Context, name, email, password string) (*domainUser.User, error)
	UpdateUser(ctx context.Context, user *domainUser.User) error
	DeleteUser(ctx context.Context, id string) (deleted bool, err error)
}

type Handler struct {
	svc UserService
}

func NewHandler(svc UserService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.GetUsers(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := make([]UserResponse, 0, len(users))
	for _, u := range users {
		response = append(response, toUserResponse(u))
	}
	if err := respond.JSON(w, http.StatusOK, response); err != nil {
		slog.Error("encode get users response", "err", err)
	}
}

func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	user, err := h.svc.GetUserByID(r.Context(), id)
	if errors.Is(err, domainUser.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, domainUser.ErrNotFound.Error())
		return
	}
	if err != nil {
		slog.Error("get user by id", "id", id, "err", err)
		respond.Error(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	if err := respond.JSON(w, http.StatusOK, toUserResponse(*user)); err != nil {
		slog.Error("encode get user by id response", "id", id, "err", err)
	}
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.svc.CreateUser(r.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domainUser.ErrInvalidName),
			errors.Is(err, domainUser.ErrInvalidEmail),
			errors.Is(err, domainUser.ErrInvalidPassword),
			errors.Is(err, domainUser.ErrEmailAlreadyExists):
			respond.Error(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("create user", "err", err)
			respond.Error(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	if err := respond.JSON(w, http.StatusOK, toUserResponse(*user)); err != nil {
		slog.Error("encode create user response", "err", err)
	}
}
