package data

import (
	"time"

	"github.com/google/uuid"
)

type Post struct {
	ID        uint64    `json:"id"`      // Unique identifier. Comments have the same UID.
	UserID    uuid.UUID `json:"user_id"` // Unique identifier of poster.
	Title     string    `json:"title"`   // Title, should be a single line with a character limit.
	Content   string    `json:"content"` // Contents, should have a character limit.
	Img_path  *string   `json:"img_path"`
	CreatedAt time.Time `json:"created_at"` // Database: posts.created_at
	Likes     uint64    `json:"likes"`      // Number of likes, zero if creating a new post.
	Dislikes  uint64    `json:"dislikes"`   // Number of dislikes, zero if creating a new post.
}
