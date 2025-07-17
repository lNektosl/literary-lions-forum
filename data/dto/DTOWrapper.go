package dto

import "forum/data"

type PageDTO struct {
	Data       any
	Categories []data.Category
	IsLoggedIn bool
}
