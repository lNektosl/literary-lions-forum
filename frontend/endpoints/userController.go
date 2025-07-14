package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"log"
	"net/http"
)

// TODO Error 500 handler
func CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid registration details", http.StatusBadRequest)
		return
	}

	registrationDTO := dto.RegistrationDTO{
		Username:             r.FormValue("username"),
		Email:                r.FormValue("email"),
		Password:             r.FormValue("password"),
		PasswordConformation: r.FormValue("confirm-password"),
	}

	if registrationDTO.Password != registrationDTO.PasswordConformation {
		http.Redirect(w, r, "/registration?error=password_mismatch", http.StatusSeeOther)
		return
	}
	userExists, _ := queries.UserExistsByEmail(registrationDTO.Email)

	if userExists {
		http.Redirect(w, r, "/registration?error=email_exists", http.StatusSeeOther)
		return
	}
	userExists, _ = queries.UserExistsByName(registrationDTO.Username)
	if userExists {
		http.Redirect(w, r, "/registration?error=username_exists", http.StatusSeeOther)
		return
	}

	err = queries.CreateUser(registrationDTO)

	if err != nil {
		http.Error(w, "Invalid registration data", http.StatusBadRequest)
		return
	}

	log.Print("Created user with following details:")
	log.Printf("Username: %s", registrationDTO.Username)
	log.Printf("Email: %s", registrationDTO.Email)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
