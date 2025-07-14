package dto

import "forum/data"

type PostDTO struct {
	User_id      uint64
	Title        string
	Content      string
	Img_path     *string
	CategoriesID uint64
}

type PostPageDTO struct {
	Title          string
	AuthorUsername string
	AuthorAvatar   string
	CreatedAt      string
	Content        string
	ImgPath        string
	Comments       []data.Comment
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
