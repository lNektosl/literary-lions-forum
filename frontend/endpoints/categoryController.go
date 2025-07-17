package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"forum/frontend/packageerrors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetCategoryPage(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	categoryIDStr := vars["id"]

	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 64)
	if err != nil {
		packageerrors.Handle400(w, r, "Invalid category ID")
		return
	}
	posts, err := queries.GetPostsByCategory(categoryID)
	if err != nil {
		packageerrors.Handle500(w, r, err)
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
