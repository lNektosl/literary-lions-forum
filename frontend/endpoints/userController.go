package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"net/http"
)

// TODO Error 500 handler
func CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	UserDTO := dto.User{
		Username:             r.FormValue("username"),
		Email:                r.FormValue("email"),
		Password:             r.FormValue("password"),
		PasswordConformation: r.FormValue("confirm-password"),
	}

	if UserDTO.Password != UserDTO.PasswordConformation {
		http.Redirect(w, r, "/registration?error=password_mismatch", http.StatusSeeOther)
		return
	}
	b, _ := queries.UserExistsByEmail(UserDTO.Email)

	if b {
		http.Redirect(w, r, "/registration?error=email_exists", http.StatusSeeOther)
		return
	}
	b, _ = queries.UserExistsByName(UserDTO.Username)
	if b {
		http.Redirect(w, r, "/registration?error=username_exists", http.StatusSeeOther)
		return
	}

	err = queries.CreateUser(UserDTO.Username, UserDTO.Email, UserDTO.Password)

	if err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
