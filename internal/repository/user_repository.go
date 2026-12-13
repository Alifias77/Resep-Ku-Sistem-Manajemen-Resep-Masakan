package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"resepku/internal/model"
)

// UserRepository defines database operations for user accounts.
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
}

type mysqlUserRepository struct {
	db *sql.DB
}

// NewUserRepository returns a MySQL-backed UserRepository.
func NewUserRepository(db *sql.DB) UserRepository {
	return &mysqlUserRepository{db: db}
}

// Create inserts a new user record and populates its generated ID and CreatedAt fields.
func (r *mysqlUserRepository) Create(ctx context.Context, user *model.User) error {
	const insertQuery = `INSERT INTO users (name, email, password) VALUES (?, ?, ?)`

	res, err := r.db.ExecContext(ctx, insertQuery, user.Name, user.Email, user.Password)
	if err != nil {
		if isMySQLErrorCode(err, mysqlErrDuplicateEntry) {
			return fmt.Errorf("%w: %v", ErrDuplicate, err)
		}
		return fmt.Errorf("insert user: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("get inserted user id: %w", err)
	}
	user.ID = id

	const selectCreatedAt = `SELECT created_at FROM users WHERE id = ?`
	if err := r.db.QueryRowContext(ctx, selectCreatedAt, id).Scan(&user.CreatedAt); err != nil {
		return fmt.Errorf("fetch created user timestamp: %w", err)
	}

	return nil
}

// FindByEmail retrieves a user by email address or returns ErrNotFound.
func (r *mysqlUserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	const query = `
		SELECT id, name, email, password, created_at
		FROM users
		WHERE email = ?
		LIMIT 1
	`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &user, nil
}
