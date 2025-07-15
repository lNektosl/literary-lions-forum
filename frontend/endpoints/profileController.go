package endpoints

import (
	"errors"
	"forum/data/dto"
	"net/http"
)

var errorMap = map[string]error{
	"username_exists":   errors.New("user with this name already exists"),
	"email_exists":      errors.New("user with this email already exists"),
	"password_mismatch": errors.New("passwords are different"),
}

func GetProfilePage(w http.ResponseWriter, r *http.Request) {
	
	RenderTemplate(w, "profile.html", nil)
}

func GetLoginPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "login.html", nil)
}

func GetRegistrationPage(w http.ResponseWriter, r *http.Request) {
	errorData := dto.ErrorDTO{
		Error: errorMap[r.URL.Query().Get("error")],
	}
	RenderTemplate(w, "registration.html", errorData)
}
