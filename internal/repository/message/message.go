// Package message
package message

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
)

type messageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) repository.Message {
	return &messageRepository{db: db}
}

func (repo *messageRepository) Store(ctx context.Context, msg *entity.Message) error {
	query := "INSERT INTO messages (room_id, sender_id, message, created_at, is_updated) VALUES ($1, $2, $3, $4, $5)"

	_, err := repo.db.ExecContext(ctx, query, msg.RoomID, msg.SenderID, msg.Message, msg.CreatedAt, msg.IsUpdated)
	if err != nil {
		return fmt.Errorf("message repository - Store - ExecContext: %w", err)
	}

	return nil
}

func (repo *messageRepository) GetByRoomID(ctx context.Context, roomID int64) ([]entity.Message, error) {
	query := "SELECT id, room_id, sender_id, message, created_at, is_updated FROM messages WHERE room_id = $1 ORDER BY created_at DESC"

	rows, err := repo.db.QueryContext(ctx, query, roomID)
	if err != nil {
		return nil, fmt.Errorf("message repository - GetByRoomID - QueryContext: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var messages []entity.Message
	for rows.Next() {
		var message entity.Message
		if err := rows.Scan(&message.ID, &message.RoomID, &message.SenderID, &message.Message, &message.CreatedAt, &message.IsUpdated); err != nil {
			return nil, fmt.Errorf("message repository - GetByRoomID - Scan: %w", err)
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("message repository - GetByRoomID - rows.Err: %w", err)
	}

	return messages, nil
}
