package dto

import "forum/data"

type MainPageDTO struct {
	Posts      []PostView
	Categories []data.Category
}
