// Package member
package member

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/nujabuz/ochat/internal/entity"
	"github.com/nujabuz/ochat/internal/repository"
)

type memberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) repository.Member {
	return &memberRepository{db: db}
}

func (repo *memberRepository) Store(ctx context.Context, member *entity.Member) error {
	query := "INSERT INTO channel_members (channel_id, user_id, joined_at) VALUES ($1, $2, $3)"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("member repository - Store - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, member.ChannelID, member.UserID, member.JoinedAt); err != nil {
		return fmt.Errorf("member repository - Store - Exec: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("member repository - Store - Commit: %w", err)
	}

	return nil
}

func (repo *memberRepository) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM channel_members WHERE user_id = $1)"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("member repository - Delete - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("member repository - Delete - Exec: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("member repository - Delete - Commit: %w", err)
	}

	return nil
}

func (repo *memberRepository) GetByUserID(ctx context.Context, id int64) (*entity.Member, error) {
	query := "SELECT channel_id, user_id, joined_at FROM channel_members WHERE user_id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("member repository - GetByUserID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	member := entity.Member{}

	if err := tx.QueryRowContext(ctx, query, id).Scan(&member.ChannelID, &member.UserID, &member.JoinedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("member repository - GetByUserID - QueryRow: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("member repository - GetByUserID - Commit: %w", err)
	}

	return &member, nil
}

func (repo *memberRepository) GetByChannelID(ctx context.Context, channelID int64) ([]entity.Member, error) {
	query := "SELECT channel_id, user_id, joined_at FROM channel_members WHERE channel_id = $1"

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("member repository - GetByChannelID - BeginTx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	members := []entity.Member{}

	rows, err := tx.QueryContext(ctx, query, channelID)
	if err != nil {
		return []entity.Member{}, fmt.Errorf("member repository - GetByChannelID - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		member := entity.Member{}

		if err := rows.Scan(&member.ChannelID, &member.UserID, &member.JoinedAt); err != nil {
			return []entity.Member{}, fmt.Errorf("member repository - GetByChannelID - Scan: %w", err)
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return []entity.Member{}, fmt.Errorf("member repository - GetByChannelID - rows.Err: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("member repository - GetByChannelID - Commit: %w", err)
	}

	return members, nil
}
