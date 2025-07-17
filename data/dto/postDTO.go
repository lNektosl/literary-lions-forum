package dto

import (
	"forum/data"

	"github.com/google/uuid"
)

type PostDTO struct {
	User_id      uuid.UUID
	Title        string
	Content      string
	Img_path     *string
	CategoriesID uint64
}

type PostPageDTO struct {
	ID             uint64
	Title          string
	AuthorUsername string
	AuthorAvatar   string
	CreatedAt      string
	Content        string
	ImgPath        string
	Comments       []CommentDTO
	Likes          uint64
	Dislikes       uint64
}

type PostFormPageDTO struct {
	JS         bool
	Categories []data.Category
}

type PostView struct {
	ID        uint64
	Title     string
	Content   string
	CreatedAt string
}

type MinPostDTO struct {
	ID    uint64
	Title string
}
