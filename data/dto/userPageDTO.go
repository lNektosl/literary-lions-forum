package dto

type UserPageDTO struct {
	Username     string
	Email        string
	Date         string
	CreatedPosts []MinPostDTO
	LikedPosts   []MinPostDTO
}
