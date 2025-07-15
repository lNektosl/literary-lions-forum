package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"forum/frontend/errors"
	"html/template"
	"net/http"
)

func RenderTemplate(w http.ResponseWriter, r *http.Request, name string, data any) {
	categories, err := queries.GetAllCategories()
	if err != nil {
		errors.Handle500(w, r, err)
		return
	}
	DTO := dto.PageDTO{
		Data:       data,
		Categories: categories,
	}
	tmpl := template.Must(template.ParseFiles("frontend/templates/" + name))

	tmpl.Execute(w, DTO)
}
