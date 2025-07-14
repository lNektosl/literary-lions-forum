package endpoints

import (
	"forum/backend/queries"
	"forum/data/dto"
	"log"
	"net/http"
)

func LogIn(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid login details", http.StatusBadRequest)
		return
	}

	loginDTO := dto.LoginDTO{
		Username: r.FormValue("username"),
		Password: r.FormValue("password"),
	}

	log.Printf("user %s attempted to log in.", loginDTO.Username)

	session, err := queries.LogIn(loginDTO)
	if err != nil {
		http.Error(w, "Error logging in, please contact an administrator", http.StatusInternalServerError)
		log.Printf("Error logging in: %s.", err.Error())
		return
	}

	log.Printf("user %s successfully logged in.", loginDTO.Username)

	sessionCookie := http.Cookie{
		Name:    "session_id",
		Value:   session.ID,
		Expires: session.ExpiresAt,
	}

	http.SetCookie(w, &sessionCookie)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
