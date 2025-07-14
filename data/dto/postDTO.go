package dto

type PostDTO struct {
	User_id      uint64
	Title        string
	Content      string
	Img_path     *string
	CategoriesID uint64
}
