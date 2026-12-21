// Package channel
package channel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
)

type channelRepository struct {
	db *sql.DB
}

func NewChannelRepository(db *sql.DB) repository.Channel {
	return &channelRepository{db: db}
}

func (repo *channelRepository) Store(ctx context.Context, channel *entity.Channel) error {
	query := "INSERT INTO channels (owner_id, name, created_at) VALUES ($1, $2, $3) RETURNING id, owner_id, created_at"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("channel repository - Store - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, channel.OwnerID, channel.Name, channel.CreatedAt); err != nil {
		return fmt.Errorf("channel repository - Store - Exec: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channel repository - Store - commit: %w", err)
	}

	return nil
}

func (repo *channelRepository) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM channels WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("channels repository - Delete - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("channels repository - Delete - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("channels repository - Delete - Commit: %w", err)
	}

	return nil
}

func (repo *channelRepository) GetByName(ctx context.Context, name string) (*entity.Channel, error) {
	query := "SELECT id, owner_id, name, created_at FROM channels WHERE name = $1"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetByName - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	channel := entity.Channel{}

	if err := tx.QueryRowContext(ctx, query, name).Scan(&channel.ID, &channel.OwnerID, &channel.Name, &channel.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("channels repository - GetByName - QueryRowContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("channels repository - GetByName - Commit: %w", err)
	}

	return &channel, nil
}

func (repo *channelRepository) GetByID(ctx context.Context, id int64) (*entity.Channel, error) {
	query := "SELECT id, owner_id, name, created_at FROM channels WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetByID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	channel := entity.Channel{}

	if err := tx.QueryRowContext(ctx, query, id).Scan(&channel.ID, &channel.OwnerID, &channel.Name, &channel.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("channels repository - GetByID - QueryRowContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("channels repository - GetByID - Commit: %w", err)
	}

	return &channel, nil
}

func (repo *channelRepository) GetByOwnerID(ctx context.Context, ownerID int64) ([]entity.Channel, error) {
	query := "SELECT id, owner_id, name, created_at FROM channels WHERE owner_id = $1"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetByOwnerID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetByOwnerID - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	channels := []entity.Channel{}
	for rows.Next() {
		channel := entity.Channel{}

		if err := rows.Scan(&channel.ID, &channel.OwnerID, &channel.Name, &channel.CreatedAt); err != nil {
			return nil, fmt.Errorf("channels repository - GetByOwnerID - rows.Scan: %w", err)
		}

		channels = append(channels, channel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channels repository - GetByOwnerID - rows.Err: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("channels repository - GetByOwnerID - Commit: %w", err)
	}

	return channels, nil
}
