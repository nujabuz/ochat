package entity

import "time"

type Channel struct {
	ID        int64
	OwnerID   int64
	Name      string
	CreatedAt time.Time
}

type ChannelMember struct {
	UserID   int64
	Username string
	JoinedAt time.Time
}

type ChannelMessage struct {
	ID        int64
	ChannelID int64
	SenderID  int64
	Content   string
	CreatedAt time.Time
}
