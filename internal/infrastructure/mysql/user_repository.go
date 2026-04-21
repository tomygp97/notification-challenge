package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	domainUser "github.com/tomygp97/notification-challenge/internal/domain/user"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUsers(ctx context.Context) ([]domainUser.User, error) {
	q := `SELECT id, name, email, created_at, updated_at FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC`

	users := []domainUser.User{}
	err := r.db.SelectContext(ctx, &users, q)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*domainUser.User, error) {
	q := `SELECT id, name, email, created_at, updated_at FROM users WHERE id = ? AND deleted_at IS NULL`

	var user domainUser.User
	err := r.db.GetContext(ctx, &user, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user *domainUser.User) error {
	q := `INSERT INTO users (id, name, email, password) VALUES (?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q, user.ID, user.Name, user.Email, user.Password)
	if err != nil {
		if IsDuplicatedEntry(err) {
			return domainUser.ErrEmailAlreadyExists
		}
		return err
	}
	return nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *domainUser.User) error {
	q := `UPDATE users SET name = ?, email = ? WHERE id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, user.Name, user.Email, user.ID)
	if err != nil {
		if IsDuplicatedEntry(err) {
			return domainUser.ErrEmailAlreadyExists
		}
		return err
	}
	if err := checkRowsAffected(result, domainUser.ErrNotFound); err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id string) (deleted bool, err error) {
	q := `UPDATE users SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`

	result, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return false, err
	}
	if err := checkRowsAffected(result, domainUser.ErrNotFound); err != nil {
		return false, err
	}
	return true, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*domainUser.User, error) {
	q := `SELECT * FROM users WHERE email = ? AND deleted_at IS NULL`

	var user domainUser.User
	err := r.db.GetContext(ctx, &user, q, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetTokenVersionByUserID(ctx context.Context, userID string) (int, error) {
	q := `SELECT token_version FROM users WHERE id = ? AND deleted_at IS NULL`

	var tokenVersion int
	err := r.db.GetContext(ctx, &tokenVersion, q, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domainUser.ErrNotFound
		}
		return 0, err
	}
	return tokenVersion, nil
}

func (r *UserRepository) IncrementTokenVersion(ctx context.Context, userID string) error {
	q := `UPDATE users SET token_version = token_version + 1 WHERE id = ? AND deleted_at IS NULL`

	res, err := r.db.ExecContext(ctx, q, userID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domainUser.ErrNotFound
	}

	return nil
}
