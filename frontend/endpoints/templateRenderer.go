package endpoints

import (
	"html/template"
	"net/http"
)

func RenderTemplate(w http.ResponseWriter, name string, data any) {
	tmpl := template.Must(template.ParseFiles("frontend/templates/" + name))

	tmpl.Execute(w, data)
}
