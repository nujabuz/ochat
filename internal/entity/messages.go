// Package entity
package entity

import "time"

type Message struct {
	ID       int64  `json:"id"`
	RoomID   int64  `json:"room_id"`
	SenderID int64  `json:"sender_id"`
	Message  string `json:"message"`

	CreatedAt time.Time `json:"created_at"`
	IsUpdated bool      `json:"is_updated"`
}
