package dto

import "forum/data"

type PostFormPageDTO struct {
	JS         bool
	Categories []data.Category
}
