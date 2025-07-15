package queries

import (
	"database/sql"
	"fmt"
	"forum/backend/database"
	"forum/data"
)

func CreateLike(like *data.Like) error {
	query := `
		INSERT INTO likes (user_id, post_id, is_like)
		VALUES (?, ?, ?)
	`

	db := database.GetDB()
	_, err := db.Exec(query, like.UserID, like.PostID, like.IsLike)
	fmt.Print(err)
	return err
}

func GetLikesByPostID(postID uint64) ([]*data.Like, error) {
	query := `
		SELECT id, user_id, post_id, is_like, created_at
		FROM likes
		WHERE post_id = ?
	`

	db := database.GetDB()
	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var likes []*data.Like
	for rows.Next() {
		var like data.Like
		var postIDNull sql.NullInt64
		var commentIDNull sql.NullInt64

		err := rows.Scan(&like.ID, &like.UserID, &postIDNull, &commentIDNull, &like.IsLike, &like.CreatedAt)
		if err != nil {
			return nil, err
		}

		if postIDNull.Valid {
			id := uint64(postIDNull.Int64)
			like.PostID = &id
		}

		likes = append(likes, &like)
	}

	return likes, nil
}

func DeleteLikeIfExists(userID uint64, postID uint64) error {
	db := database.GetDB()

	// check if like exists
	var id uint64
	queryCheck := `SELECT id FROM likes WHERE user_id = ? AND post_id = ? LIMIT 1`
	err := db.QueryRow(queryCheck, userID, postID).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}

	// if exists delete
	queryDelete := `DELETE FROM likes WHERE id = ?`
	_, err = db.Exec(queryDelete, id)
	return err
}

func GetLikeDislikeCount(postID uint64) (likesCount int, dislikesCount int, err error) {
	db := database.GetDB()

	likeQuery := `SELECT COUNT(*) FROM likes WHERE post_id = ? AND is_like = TRUE`
	err = db.QueryRow(likeQuery, postID).Scan(&likesCount)
	if err != nil {
		return
	}

	dislikeQuery := `SELECT COUNT(*) FROM likes WHERE post_id = ? AND is_like = FALSE`
	err = db.QueryRow(dislikeQuery, postID).Scan(&dislikesCount)
	if err != nil {
		return
	}

	return
}
