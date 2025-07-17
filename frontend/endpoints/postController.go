package endpoints

import (
	"fmt"
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"forum/frontend/packageerrors"
	"io"
	"log"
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
		packageerrors.Handle400(w, r, "Invalid post ID")
		return
	}

	post, err := queries.GetPostByID(postID)
	if err != nil {
		packageerrors.HandleDatabaseError(w, r, err)
		return
	}
	user, err := queries.GetUserByID(post.UserID)
	if err != nil {
		packageerrors.HandleDatabaseError(w, r, err)
		return
	}

	var comments []data.Comment
	comments, err = queries.GetCommentsByPost(postID)
	if err != nil {
		comments = []data.Comment{}
	}
	var commentsDTO []dto.CommentDTO
	for _, c := range comments {
		commentAuthor, err := queries.GetUserByID(c.UserID)
		if err != nil {
			packageerrors.HandleDatabaseError(w, r, err)
			return
		}
		commentDTO := dto.CommentDTO{
			Author:  commentAuthor.Username,
			Content: c.Content,
		}
		commentsDTO = append(commentsDTO, commentDTO)
	}

	DTO := dto.PostPageDTO{
		ID:             postID,
		Title:          post.Title,
		Content:        post.Content,
		ImgPath:        *post.Img_path,
		AuthorUsername: user.Username,
		CreatedAt:      post.CreatedAt.Format("02 Jan 2006 15:04"),
		Comments:       commentsDTO,
		Likes:          post.Likes,
		Dislikes:       post.Dislikes,
	}

	RenderTemplate(w, r, "postPage.html", DTO)

}
func GetPostFormPage(w http.ResponseWriter, r *http.Request) {
	categories, err := queries.GetAllCategories()
	if err != nil {
		packageerrors.Handle500(w, r, err)
		return
	}
	d := dto.PostFormPageDTO{
		Categories: categories,
		JS:         data.IsJSFeatureEnabled(),
	}
	RenderTemplate(w, r, "postForm.html", d)
}

func HandlePostForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		packageerrors.Handle400(w, r, "File too large (max 10MB)")
		return
	}

	category := r.FormValue("category")
	title := r.FormValue("title")
	content := r.FormValue("content")

	var savePath string
	file, handler, err := r.FormFile("imageUpload")
	if err == nil {
		defer file.Close()
		uploadDir := "frontend/static/img/uploads"
		if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
			// Create dir
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				log.Printf("Dir creation error %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
		}
		savePath = fmt.Sprintf("static/img/uploads/%s", handler.Filename)
		filePath := fmt.Sprintf("frontend/%s", savePath)
		dst, err := os.Create(filePath)
		if err != nil {
			packageerrors.Handle500(w, r, err)
			return
		}
		defer dst.Close()
		_, err = io.Copy(dst, file)
		if err != nil {
			packageerrors.Handle500(w, r, err)
			return
		}
	} else {
		savePath = ""
	}

	UserID, err := GetUserIDFromCookie(r)

	if err != nil {
		packageerrors.HandleAuthError(w, r, "Please login to create posts")
		return
	}

	ID, err := strconv.ParseUint(category, 10, 64)

	if err != nil {
		packageerrors.Handle400(w, r, "Invalid category selected")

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
		packageerrors.Handle500(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

func MapPostsToMinPostDTO(d data.Post) dto.MinPostDTO {
	return dto.MinPostDTO{
		ID:    d.ID,
		Title: d.Title,
	}
}
