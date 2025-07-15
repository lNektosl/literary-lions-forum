package queries

import (
	"forum/backend/database"
	"forum/data"
)

func GetComments(UID uint64) data.Comments {
	comments, err := GetCommentsByPost(UID)
	if err != nil {
		return data.Comments{
			PostID:   UID,
			Comments: make([]data.Comment, 0),
		}
	}
	return data.Comments{
		PostID:   UID,
		Comments: comments,
	}

}

func CreateComment(comment data.Comment) error {
	query := `INSERT INTO comments (user_id, post_id, content) VALUES (?, ?, ?)`
	db := database.GetDB()
	_, err := db.Exec(query, comment.UserID, comment.PostID, comment.Content)
	return err
}

func GetCommentsByPost(postID uint64) ([]data.Comment, error) {
	query := `SELECT id, post_id, user_id, content, created_at 
        FROM comments 
        WHERE post_id = ? 
        ORDER BY created_at ASC`
	db := database.GetDB()
	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []data.Comment

	for rows.Next() {
		var comment data.Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Content, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil

}

func DeleteComment(id uint64) error {
	query := `DELETE FROM comments WHERE id=?`

	db := database.GetDB()
	_, err := db.Exec(query, id)
	return err
}
