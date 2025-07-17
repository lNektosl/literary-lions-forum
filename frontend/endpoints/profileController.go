package endpoints

import (
	err "errors"
	"forum/backend/queries"
	"forum/data"
	"forum/data/dto"
	"forum/frontend/errors"
	"net/http"
)

var errorMap = map[string]error{
	"username_exists":   err.New("user with this name already exists"),
	"email_exists":      err.New("user with this email already exists"),
	"password_mismatch": err.New("passwords are different"),
	"login_err":         err.New("login or password is incorrect"),
}

func GetProfilePage(w http.ResponseWriter, r *http.Request) {
	userID, err := GetUserIDFromCookie(r)
	if err != nil {
		errors.HandleAuthError(w, r, "Please login to view your profile")
		return
	}
	user, err := queries.GetUserByID(userID)
	if err != nil {
		errors.HandleDatabaseError(w, r, err)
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
		Email:        user.Email,
		Date:         user.CreatedAt.Format("02 Jan 2006 15:04"),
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

func GetOtherUserPtofilePage(w http.ResponseWriter, r *http.Request) {

}
