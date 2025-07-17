package endpoints

import (
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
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
		http.Redirect(w, r, "/login?error=login_err", http.StatusSeeOther)
		return
	}

	log.Printf("successful login with email %s", loginDTO.Email)

	sessionCookie := http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Expires:  session.ExpiresAt,
		Path:     "/",
		HttpOnly: true,
	}

	http.SetCookie(w, &sessionCookie)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LogOut(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = queries.DeleteSessionByID(cookie.Value)

		expiredCookie := http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			MaxAge:   -1,
			HttpOnly: true,
		}
		http.SetCookie(w, &expiredCookie)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func GetUserIDFromCookie(r *http.Request) (uuid.UUID, error) {
	session, err := GetSessionFromCookie(r)
	if err != nil {
		return uuid.Max, err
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

func IsUserLoggedIn(r *http.Request) bool {
	session, err := GetSessionFromCookie(r)
	if err != nil || session.ExpiresAt.Before(time.Now()) {
		return false
	}
	return true
}
