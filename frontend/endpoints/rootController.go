package endpoints

import (
	"forum/backend/queries"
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
	DTO := dto.MainPageDTO{
		Posts: DTOPosts,
	}
	RenderTemplate(w, r, "index.html", DTO)
}
