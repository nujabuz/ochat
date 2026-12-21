package entity

import "time"

type Message struct {
	ID        int64
	ChannelID int64
	SenderID  int64
	Content   string
	CreatedAt time.Time
}
