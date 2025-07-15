package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"forum/frontend/errors"
	"log"
	"net/http"
)


func CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		errors.Handle400(w,r, "Invalid registration details")
		return
	}

	registrationDTO := dto.RegistrationDTO{
		Username:             r.FormValue("username"),
		Email:                r.FormValue("email"),
		Password:             r.FormValue("password"),
		PasswordConformation: r.FormValue("confirm-password"),
	}

	if registrationDTO.Password != registrationDTO.PasswordConformation {
		errors.Handle400(w,r, "Passwords do not match")
		return
	}
	userExists, _ := queries.UserExistsByEmail(registrationDTO.Email)

	if userExists {
		errors.Handle400(w,r, "An account with this email already exists")
		return
	}
	userExists, _ = queries.UserExistsByName(registrationDTO.Username)
	if userExists {
		errors.Handle400(w,r, "This username is already taken")
		return
	}

	err = queries.CreateUser(registrationDTO)

	if err != nil {
		errors.Handle500(w,r, err)
		return
	}

	log.Print("Created user with following details:")
	log.Printf("Username: %s", registrationDTO.Username)
	log.Printf("Email: %s", registrationDTO.Email)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
