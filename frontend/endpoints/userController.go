package endpoints

import (
	"fmt"
	"forum/backend/queries"
	"forum/data/dto"
	"forum/frontend/packageerrors"
	"log"
	"net/http"
	"strings"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		packageerrors.Handle400(w, r, "Invalid registration details")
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

	code := isSecurePassword(registrationDTO.Password)
	if code != "" {
		http.Redirect(w, r, fmt.Sprintf("/registration?error=%s", code), http.StatusSeeOther)
		return
	}

	err = queries.CreateUser(registrationDTO)
	if err != nil {
		packageerrors.Handle500(w, r, err)
		return
	}

	log.Print("Created user with following details:")
	log.Printf("Username: %s", registrationDTO.Username)
	log.Printf("Email: %s", registrationDTO.Email)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func isSecurePassword(passwordCandidate string) string {
	if len(passwordCandidate) < 6 {
		return "password_too_short_six"
	}

	if !strings.ContainsFunc(passwordCandidate, func(r rune) bool { return r >= '0' && r <= '9' }) {
		return "pasword_must_contain_number"
	}

	return ""
}
