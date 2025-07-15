package endpoints

import (
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"forum/frontend/errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetCategoryPage(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	categoryIDStr := vars["id"]

	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 64)
	if err != nil {
		errors.Handle400(w, r, "Invalid category ID")
		return
	}
	posts, err := queries.GetPostsByCategory(categoryID)
	if err != nil {
		errors.Handle500(w, r, err)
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
