package data

import "time"

type Session struct {
	ID        string
	UserID    uint64
	ExpiresAt time.Time
	CreatedAt time.Time
}
