// Package message
package message

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
)

type messageRepository struct {
	db *sql.DB
}

func New(db *sql.DB) repository.Message {
	return &messageRepository{db: db}
}

func (repo *messageRepository) Store(ctx context.Context, message *entity.Message) error {
	query := "INSERT INTO messages (channel_id, sender_id, content, created_at) VALUES ($1, $2, $3, $4)"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("message repository - Store - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, message.ChannelID, message.SenderID, message.Content, message.CreatedAt); err != nil {
		return fmt.Errorf("message repository - Store - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("message repository - Store - Commit: %w", err)
	}

	return nil
}

func (repo *messageRepository) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM messages WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("message repository - DELETE - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("message repository - DELETE - ExecContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("message repository - DELETE - Commit: %w", err)
	}

	return nil
}

func (repo *messageRepository) GetByID(ctx context.Context, id int64) (*entity.Message, error) {
	query := "SELECT id, channel_id, sender_id, content, created_at FROM messages WHERE id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("message repository - GetByID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	message := entity.Message{}

	if err := tx.QueryRowContext(ctx, query, id).Scan(&message.ID, &message.ChannelID, &message.SenderID, &message.Content, &message.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("message repository - GetByID - QueryContext: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("message repository - DELETE - Commit: %w", err)
	}

	return &message, nil
}

func (repo *messageRepository) GetByChannelID(ctx context.Context, channelID int64) ([]entity.Message, error) {
	query := "SELECT id, channel_id, sender_id, content, created_at FROM messages WHERE channel_id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("message repository - GetByChannelID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, query, channelID)
	if err != nil {
		return nil, fmt.Errorf("message repository - GetByChannelID - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	messages := []entity.Message{}

	for rows.Next() {
		message := entity.Message{}

		if err := rows.Scan(&message.ID, &message.ChannelID, &message.SenderID, &message.Content, &message.CreatedAt); err != nil {
			return nil, fmt.Errorf("message repository - GetByChannelID - Scan: %w", err)
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return []entity.Message{}, fmt.Errorf("message repository - GetByChannelID - rows.Err: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("message repository - DELETE - Commit: %w", err)
	}

	return messages, nil
}
