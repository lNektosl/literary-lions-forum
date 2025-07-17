package endpoints

import (
	"errors"
	"fmt"
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"forum/frontend/packageerrors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

var errorMap = map[string]error{
	"username_exists":              errors.New("user with this name already exists"),
	"email_exists":                 errors.New("user with this email already exists"),
	"password_mismatch":            errors.New("passwords are different"),
	"login_err":                    errors.New("login or password is incorrect"),
	"must_log_in":                  errors.New("please log in to access that page"),
	"password_too_short_six":       errors.New("password must be at least six characters long"),
	"password_must_contain_number": errors.New("password must contain a number"),
}

func GetProfilePage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	requested_username, ok := vars["username"]
	if !ok {
		requested_username = ""
	}

	var userID uuid.UUID
	var err error

	if requested_username == "" {
		userID, err = GetUserIDFromCookie(r)
		if err != nil {
			http.Redirect(w, r, "/login?error=must_log_in", http.StatusSeeOther)
			return
		}
		requested_username, err = queries.GetUserNameByID(userID)
		if err != nil {
			packageerrors.HandleDatabaseError(w, r, fmt.Errorf("Failed to get username from session cookie's owner, try logging in again."))
		}
		http.Redirect(w, r, fmt.Sprintf("/profile/%s", requested_username), http.StatusFound)
		return
	} else {
		userID, err = queries.GetUserIDByUsername(requested_username)
		if err != nil {
			packageerrors.Handle404(w, r)
		}
	}

	user, err := queries.GetUserByID(userID)
	if err != nil {
		packageerrors.HandleDatabaseError(w, r, err)
		return
	}

	createdPosts, err := queries.GetPostsByUser(userID)
	if err != nil {
		createdPosts = []data.Post{}
	}
	var createdPostsDTO []dto.MinPostDTO
	for _, d := range createdPosts {
		minPostDTO := MapPostsToMinPostDTO(d)
		createdPostsDTO = append(createdPostsDTO, minPostDTO)
	}

	likedPosts, err := queries.GetLikedPostsByUser(userID)
	if err != nil {
		likedPosts = []data.Post{}
	}
	var likedPostsDTO []dto.MinPostDTO
	for _, d := range likedPosts {
		minPostDTO := MapPostsToMinPostDTO(d)
		likedPostsDTO = append(likedPostsDTO, minPostDTO)
	}

	DTO := dto.UserPageDTO{
		Username:     user.Username,
		CreatedPosts: createdPostsDTO,
		LikedPosts:   likedPostsDTO,
	}
	RenderTemplate(w, r, "profile.html", DTO)
}

func GetLoginPage(w http.ResponseWriter, r *http.Request) {
	errorData := dto.ErrorDTO{
		Error: errorMap[r.URL.Query().Get("error")],
	}
	RenderTemplate(w, r, "login.html", errorData)
}

func GetRegistrationPage(w http.ResponseWriter, r *http.Request) {
	errorData := dto.ErrorDTO{
		Error: errorMap[r.URL.Query().Get("error")],
	}
	RenderTemplate(w, r, "registration.html", errorData)
}
