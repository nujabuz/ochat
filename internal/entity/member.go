package entity

import "time"

type Member struct {
	UserID   int64
	Username string
	JoinedAt time.Time
}
