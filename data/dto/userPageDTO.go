package dto

type UserPageDTO struct {
	Username     string
	CreatedPosts []MinPostDTO
	LikedPosts   []MinPostDTO
}
