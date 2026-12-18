// Package user
package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) repository.User {
	return &userRepository{db: db}
}

func (repo *userRepository) Store(ctx context.Context, user *entity.User) error {
	query := "INSERT INTO users (username, password, created_at) VALUES ($1, $2, $3)"

	_, err := repo.db.ExecContext(ctx, query, user.Username, user.Password, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("UserRepository - Store - repo.db.Exec: %w", err)
	}

	return nil
}

func (repo *userRepository) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM users WHERE id = $1"

	_, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("UserRepository - Delete - repo.db.Exec: %w", err)
	}

	return nil
}

func (repo *userRepository) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	query := "SELECT id, username, password, created_at FROM users WHERE id = $1"

	var user entity.User

	row := repo.db.QueryRowContext(ctx, query, id)
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (repo *userRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := "SELECT id, username, password, created_at FROM users WHERE username = $1"

	var user entity.User

	row := repo.db.QueryRowContext(ctx, query, username)
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
