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

type userRepo struct {
	db *sql.DB
}

func New(db *sql.DB) repository.User {
	return &userRepo{db: db}
}

func (repo *userRepo) Store(ctx context.Context, user *entity.User) error {
	query := "INSERT INTO users (username, password, created_at, updated_at) VALUES ($1, $2, $3, $4)"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("user repo - Store - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, user.Username, user.Password, user.CreatedAt, user.UpdatedAt); err != nil {
		return fmt.Errorf("user repo - Store - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("user repo - Store - Commit: %w", err)
	}

	return nil
}

func (repo *userRepo) UpdateUsername(ctx context.Context, id int64, username string) error {
	query := "UPDATE users SET username = $2 WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("user repo - UpdateUsername - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, id, username); err != nil {
		return fmt.Errorf("user repo - UpdateUsername - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("user repo - UpdateUsername - Commit: %w", err)
	}

	return nil
}

func (repo *userRepo) UpdatePassword(ctx context.Context, id int64, password string) error {
	query := "UPDATE users SET password = $2 WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("user repo - UpdatePassword - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, id, password); err != nil {
		return fmt.Errorf("user repo - UpdatePassword - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("user repo - UpdatePassword - Commit: %w", err)
	}

	return nil
}

func (repo *userRepo) GetByUsername(ctx context.Context, username string) (entity.User, error) {
	query := "SELECT id, username, password, created_at, updated_at FROM users WHERE username = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.User{}, fmt.Errorf("user repo - GetByUsername - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	user := entity.User{}
	if err := tx.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, nil
		}

		return entity.User{}, fmt.Errorf("user repo - GetByUsername - QueryRowContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return entity.User{}, fmt.Errorf("user repo - GetByUsername - Commit: %w", err)
	}

	return user, nil
}

func (repo *userRepo) GetByID(ctx context.Context, id int64) (entity.User, error) {
	query := "SELECT id, username, password, created_at, updated_at FROM users WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.User{}, fmt.Errorf("user repo - GetByID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	user := entity.User{}
	if err := tx.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, nil
		}

		return entity.User{}, fmt.Errorf("user repo - GetByID - QueryRowContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return entity.User{}, fmt.Errorf("user repo - GetByID - Commit: %w", err)
	}

	return user, nil
}
