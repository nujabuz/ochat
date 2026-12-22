// Package entity
package entity

import "time"

type Chat struct {
	ID         int64
	UserID     int64
	Username   string
	Messages   []Message
	CreatedAt  time.Time
	LastChatAt time.Time
}
