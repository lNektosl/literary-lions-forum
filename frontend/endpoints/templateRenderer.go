package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"forum/frontend/packageerrors"
	"html/template"
	"net/http"
)

func RenderTemplate(w http.ResponseWriter, r *http.Request, name string, data any) {
	categories, err := queries.GetAllCategories()
	if err != nil {
		packageerrors.Handle500(w, r, err)
		return
	}
	isUserLoggedIn := IsUserLoggedIn(r)
	DTO := dto.PageDTO{
		Data:       data,
		Categories: categories,
		IsLoggedIn: isUserLoggedIn,
	}
	tmpl := template.Must(template.ParseFiles("frontend/templates/" + name))

	tmpl.Execute(w, DTO)
}
