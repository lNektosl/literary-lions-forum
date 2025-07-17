package endpoints

import (
	"fmt"
	"forum/backend/queries"
	"forum/data"
	"forum/frontend/packageerrors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func AddComment(w http.ResponseWriter, r *http.Request) {
	content := r.FormValue("comment")
	vars := mux.Vars(r)
	postIDStr := vars["id"]

	postID, err := strconv.ParseUint(postIDStr, 10, 64)
	if err != nil {
		packageerrors.Handle400(w, r, "Invalid post ID")
		return
	}

	userID, err := GetUserIDFromCookie(r)

	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	comment := data.Comment{
		UserID:  userID,
		PostID:  postID,
		Content: content,
	}

	err = queries.CreateComment(comment)

	if err != nil {
		packageerrors.Handle400(w, r, "Unable to create comment")
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)

}
