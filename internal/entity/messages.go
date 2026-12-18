// Package entity
package entity

import "time"

type Message struct {
	ID       int64
	RoomID   int64
	SenderID int64
	Message  string

	CreatedAt time.Time
	IsUpdated bool
}
