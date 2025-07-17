package data

import (
	"time"

	"github.com/google/uuid"
)

type Comments struct {
	PostID   uint64    // Unique identifier. Post has the same UID.
	Comments []Comment // Slice containing a set of comments.
}

type Comment struct {
	ID        uint64    `json:"id"`
	PostID    uint64    `json:"post_id"`
	UserID    uuid.UUID `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
