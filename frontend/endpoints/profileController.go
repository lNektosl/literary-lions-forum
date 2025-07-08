package endpoints

import (
	"net/http"
)

func GetProfilePage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "profile.html", nil)
}

func GetLoginPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "login.html", nil)
}

func GetRegistrationPage(w http.ResponseWriter, r *http.Request) {
	RenderTemplate(w, "registration.html", nil)
}
