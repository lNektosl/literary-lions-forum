package dto

type UserPageDTO struct {
	Username     string
	Email        string
	Data         string
	CreatedPosts []MinPostDTO
	LikedPosts   []MinPostDTO
}
