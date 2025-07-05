package endpoints

import (
	"net/http"
)

func GetRootPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "index.html", nil)
}
