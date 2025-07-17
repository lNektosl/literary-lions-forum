package data

import "github.com/google/uuid"

type Like struct {
	ID        uint64
	UserID    uuid.UUID
	PostID    *uint64
	IsLike    bool
	CreatedAt string
}
