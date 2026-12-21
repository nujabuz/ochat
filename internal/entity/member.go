package entity

import "time"

type Member struct {
	ChannelID int64
	UserID    int64
	JoinedAt  time.Time
}
