package entity

import "time"

type Message struct {
	ID        int64
	ChatID    int64
	SenderID  int64
	Body      string
	IsUpdated bool
	IsReaded  bool
	CreatedAt time.Time
}
