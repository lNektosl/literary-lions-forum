package endpoints

import (
	"fmt"
	"forum/backend/queries"
	"forum/data"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func UpdatePostLike(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postID, err := strconv.ParseUint(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	isLike := r.FormValue("is_like") == "true"
	userID, err := GetUserIDFromCookie(r)

	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Delete old entrie
	if err := queries.DeleteLikeIfExists(userID, postID); err != nil {
		http.Error(w, "Failed to clear existing like", http.StatusInternalServerError)
		return
	}

	like := &data.Like{
		UserID: userID,
		PostID: &postID,
		IsLike: isLike,
	}

	if err := queries.CreateLike(like); err != nil {
		http.Error(w, "Failed to save like", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}
