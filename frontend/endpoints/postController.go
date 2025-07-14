package endpoints

import (
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"net/http"
)

func GetPostPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "postPage.html", nil)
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

// in need of used uuid
// func HandlePostForm(w http.ResponseWriter, r *http.Request) {
// 	err := r.ParseMultipartForm(10 << 20) // 10 MB
// 	if err != nil {
// 		http.Error(w, "File too big", http.StatusBadRequest)
// 		return
// 	}

// 	category := r.FormValue("category")
// 	title := r.FormValue("title")
// 	content := r.FormValue("content")

// 	file, handler, err := r.FormFile("imageUpload")
// 	if err != nil {
// 		http.Error(w, "Failed to get file", http.StatusBadRequest)
// 		return
// 	}
// 	defer file.Close()

// 	// Create file in static/uploads
// 	savePath := fmt.Sprintf("static/uploads/%s", handler.Filename)
// 	dst, err := os.Create(savePath)
// 	if err != nil {
// 		http.Error(w, "Failed to save file", http.StatusInternalServerError)
// 		return
// 	}
// 	defer dst.Close()

// 	_, err = io.Copy(dst, file)
// 	if err != nil {
// 		http.Error(w, "Failed to write file", http.StatusInternalServerError)
// 		return
// 	}

// 	http.Redirect(w, r, "/", http.StatusSeeOther)
// }
