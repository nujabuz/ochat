// Package channel
package channel

import (
	"context"
	"time"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
	"github.com/nujabuz/ochat/internal/usecase"
)

type channelUseCase struct {
	repo repository.Channel
}

func NewChannelUseCase(repo repository.Channel) usecase.Channel {
	return &channelUseCase{
		repo: repo,
	}
}

func (uc *channelUseCase) Store(ctx context.Context, ownerID int64, name string) error {
	existing, err := uc.repo.GetByName(ctx, name)
	if err != nil {
		return err
	}

	if existing != nil {
		return entity.ErrChannelAlreadyExists
	}

	c := entity.Channel{
		OwnerID:   ownerID,
		Name:      name,
		CreatedAt: time.Now(),
	}

	if err := uc.repo.Store(ctx, &c); err != nil {
		return err
	}

	return nil
}

func (uc *channelUseCase) Delete(ctx context.Context, id int64, ownerID int64) error {
	existing, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing == nil {
		return entity.ErrChannelNotFound
	}

	if existing.OwnerID != ownerID {
		return entity.ErrChannelNotFound
	}

	if err := uc.repo.Delete(ctx, existing.ID); err != nil {
		return err
	}

	return nil
}

func (uc *channelUseCase) GetByName(ctx context.Context, name string) (*entity.Channel, error) {
	c, err := uc.repo.GetByName(ctx, name)
	if err != nil {
		return nil, err
	}

	if c == nil {
		return nil, entity.ErrChannelNotFound
	}

	return c, nil
}

func (uc *channelUseCase) GetByOwnerID(ctx context.Context, ownerID int64) ([]entity.Channel, error) {
	channels, err := uc.repo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	return channels, nil
}

func (uc *channelUseCase) GetMembers(ctx context.Context, id int64) ([]entity.Member, error) {
	return nil, nil
}

func (uc *channelUseCase) GetMessages(ctx context.Context, id int64) ([]entity.Message, error)
