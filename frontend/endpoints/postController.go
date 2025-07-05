package endpoints

import (
	"forum/data"
	"forum/data/dto"
	"net/http"
)

func GetPostPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "postPage.html", nil)
}

func GetPostFormPage(w http.ResponseWriter, r *http.Request) {
	d := dto.PostFormDTO{
		JS: data.IsJSFeatureEnabled(),
	}
	RenderTemplate(w, "postForm.html", d)
}
