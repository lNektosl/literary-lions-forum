package endpoints

import (
	"net/http"
)

func GetPostPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "postPage.html", nil)
}

func GetPostFormPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "postForm.html", nil)
}
