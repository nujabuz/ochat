// Package channel
package channel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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
	queryChannels := "INSERT INTO channels (owner_id, name, created_at) VALUES ($1, $2, $3) RETURNING id, owner_id, created_at"
	queryChannelMembers := "INSERT INTO channel_members (channel_id, user_id, joined_at) VALUES ($1, $2, $3)"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("channel repository - Store - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var (
		channelID int64
		ownerID   int64
		createdAt time.Time
	)

	if err := tx.QueryRowContext(ctx, queryChannels, channel.OwnerID, channel.Name, channel.CreatedAt).Scan(&channelID, &ownerID, &createdAt); err != nil {
		return fmt.Errorf("channel repository - Store - QueryRow.queryChannels: %w", err)
	}

	if _, err := tx.ExecContext(ctx, queryChannelMembers, channelID, ownerID, createdAt); err != nil {
		return fmt.Errorf("channel repository - Store - Exec.queryChannelMembers: %w", err)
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

func (repo *channelRepository) GetMembers(ctx context.Context, id int64) ([]entity.ChannelMember, error) {
	query := "SELECT m.user_id, u.username, m.joined_at FROM channel_members AS m JOIN users as u ON u.id = m.user_id WHERE channel_id = $1"

	tx, err := repo.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetMembers - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("channels repository - GetMembers - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	members := []entity.ChannelMember{}

	for rows.Next() {
		channel := entity.ChannelMember{}

		if err := rows.Scan(&channel.UserID, &channel.Username, &channel.JoinedAt); err != nil {
			return nil, fmt.Errorf("channels repository - GetMembers - rows.Scan: %w", err)
		}

		members = append(members, channel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("channels repository - GetMembers - rows.Err: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("channels repository - GetMembers - Commit: %w", err)
	}

	return members, nil
}
