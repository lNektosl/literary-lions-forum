package endpoints

import (
	"forum/backend/queries"
	"forum/data"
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
		Email:    r.FormValue("email"),
		Password: r.FormValue("password"),
	}

	log.Printf("login attempt with email %s", loginDTO.Email)

	session, err := queries.LogIn(loginDTO)
	if err != nil {
		http.Error(w, "Error logging in, please contact an administrator", http.StatusInternalServerError)
		log.Printf("Error logging in: %s.", err.Error())
		return
	}

	log.Printf("successful login with email %s", loginDTO.Email)

	sessionCookie := http.Cookie{
		Name:    "session_id",
		Value:   session.ID,
		Expires: session.ExpiresAt,
	}

	http.SetCookie(w, &sessionCookie)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func GetUserIDFromCookie(r *http.Request) (uint64, error) {
	session, err := GetSessionFromCookie(r)
	if err != nil {
		return 0, err
	}

	return session.UserID, nil
}

func GetSessionFromCookie(r *http.Request) (*data.Session, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil, err
	}

	return queries.GetSessionByID(cookie.Value)
}
