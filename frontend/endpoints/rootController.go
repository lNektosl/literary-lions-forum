package endpoints

import (
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"net/http"
)

func GetRootPage(w http.ResponseWriter, r *http.Request) {
	posts, err := queries.GetAllPosts()
	if err != nil {
		http.Error(w, "can't get posts", http.StatusBadRequest)
		return
	}
	var DTOPosts []dto.PostView
	for _, p := range posts {
		postView := dto.PostView{
			ID:        p.ID,
			Title:     p.Title,
			Content:   p.Content,
			CreatedAt: p.CreatedAt.Format("02 Jan 2006 15:04"),
		}
		DTOPosts = append(DTOPosts, postView)
	}
	categories, err := queries.GetAllCategories()
	if err != nil {
		categories = []data.Category{}
	}
	DTO := dto.MainPageDTO{
		Posts:      DTOPosts,
		Categories: categories,
	}
	RenderTemplate(w, "index.html", DTO)
}
