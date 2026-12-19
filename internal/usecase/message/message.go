// Package message
package message

import (
	"context"
	"time"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
)

type messageUseCase struct {
	repo repository.Message
}

func NewMessageUseCase(repo repository.Message) usecase.Message {
	return &messageUseCase{repo: repo}
}

func (uc *messageUseCase) Store(ctx context.Context, roomID int64, senderID int64, msg string) (entity.Message, error) {
	message := entity.Message{
		RoomID:    roomID,
		SenderID:  senderID,
		Message:   msg,
		CreatedAt: time.Now(),
		IsUpdated: false,
	}

	if err := uc.repo.Store(ctx, &message); err != nil {
		return entity.Message{}, err
	}

	return message, nil
}

func (uc *messageUseCase) GetByRoomID(ctx context.Context, roomID int64) ([]entity.Message, error) {
	msgs, err := uc.repo.GetByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}

	return msgs, nil
}
