package endpoints

import (
	"html/template"
	"net/http"
)

func GetRoot(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("frontend/templates/index.html"))

	tmpl.Execute(w, nil)
}
