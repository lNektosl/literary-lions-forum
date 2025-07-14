package endpoints

import (
	"fmt"
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"
)

func GetPostPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postIDStr := vars["id"]
	postID, err := strconv.ParseUint(postIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := queries.GetPostByID(postID)
	if err != nil {
		http.Error(w, "post wasn't fount", http.StatusNotFound)
		return
	}
	user, err := queries.GetUserByID(post.UserID)
	if err != nil {
		http.Error(w, "user wasn't fount", http.StatusNotFound)
		return
	}

	DTO := dto.PostPageDTO{
		Title:          post.Title,
		Content:        post.Content,
		ImgPath:        *post.Img_path,
		AuthorUsername: user.Username,
		CreatedAt:      post.CreatedAt.String(),
	}

	RenderTemplate(w, "postPage.html", DTO)

}
func GetPostFormPage(w http.ResponseWriter, r *http.Request) {
	categories, err := queries.GetAllCategories()
	if err != nil {
		panic(1)
	}
	d := dto.PostFormPageDTO{
		Categories: categories,
		JS:         data.IsJSFeatureEnabled(),
	}
	RenderTemplate(w, "postForm.html", d)
}

func HandlePostForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "File too big", http.StatusBadRequest)
		return
	}

	category := r.FormValue("category")
	title := r.FormValue("title")
	content := r.FormValue("content")

	var savePath string
	file, handler, err := r.FormFile("imageUpload")
	if err == nil {
		defer file.Close()
		savePath = fmt.Sprintf("frontend/static/img/uploads/%s", handler.Filename)
		dst, err := os.Create(savePath)
		if err != nil {
			http.Error(w, "Can't save file", http.StatusInternalServerError)
			return
		}
		defer dst.Close()
		_, err = io.Copy(dst, file)
		if err != nil {
			http.Error(w, "Error writing file", http.StatusInternalServerError)
			return
		}
	} else {
		savePath = ""
	}

	UserID, err := GetUserIDFromCookie(r)

	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	ID, err := strconv.ParseUint(category, 10, 64)

	if err != nil {
		http.Error(w, "Catergory wasn't found", http.StatusInternalServerError)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	DTO := dto.PostDTO{
		User_id:      UserID,
		Title:        title,
		Content:      content,
		Img_path:     &savePath,
		CategoriesID: ID,
	}

	postID, err := queries.CreatePost(DTO)

	if err != nil {
		http.Error(w, "Post creation Error", http.StatusInternalServerError)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	fmt.Println(postID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
