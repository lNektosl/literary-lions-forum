package queries

import (
	"forum/backend/database"
	"forum/data"
	"forum/data/dto"

	"github.com/google/uuid"
)

func CreatePost(DTO dto.PostDTO) (uint64, error) {
	query := `INSERT INTO posts (user_id, title, content, img_path) VALUES (?, ?, ?, ?)`
	db := database.GetDB()

	result, err := db.Exec(query, DTO.User_id, DTO.Title, DTO.Content, DTO.Img_path)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	AddCategoryToPost(uint64(id), DTO.CategoriesID)

	return uint64(id), nil
}

func GetAllPosts() ([]*data.Post, error) {
	query := `SELECT id, user_id, title, content, img_path, created_at FROM posts`
	db := database.GetDB()
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*data.Post

	for rows.Next() {
		var post data.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.Img_path, &post.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func GetPostByID(id uint64) (*data.Post, error) {
	// Get basic post data
	query := `SELECT id, user_id, title, content, img_path, created_at FROM posts WHERE id = ?`

	db := database.GetDB()
	row := db.QueryRow(query, id)

	var post data.Post
	err := row.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.Img_path, &post.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Get like count
	likeQuery := `SELECT COUNT(*) FROM post_likes WHERE post_id =? AND is_like = TRUE`
	row = db.QueryRow(likeQuery, id)
	row.Scan(&post.Likes)

	// GEt dislike count
	dislikeQuery := `SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = FALSE`
	row = db.QueryRow(dislikeQuery, post.ID)
	row.Scan(&post.Dislikes)

	return &post, nil
}

func GetPostsByUser(userID uuid.UUID) ([]data.Post, error) {
	query := `SELECT id, user_id, title, content, created_at FROM posts WHERE user_id = ? ORDER BY created_at DESC`

	db := database.GetDB()
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []data.Post

	for rows.Next() {
		var post data.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get like count for this post
		likeQuery := `SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = TRUE`
		row := db.QueryRow(likeQuery, post.ID)
		row.Scan(&post.Likes)

		// Get dislike count for this post
		dislikeQuery := `SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = FALSE`
		row = db.QueryRow(dislikeQuery, post.ID)
		row.Scan(&post.Dislikes)

		posts = append(posts, post)
	}
	return posts, nil
}

func UpdatePost(id uint64, title, content string) error {
	query := `UPDATE posts SET title = ?, content = ? WHERE id = ?`

	db := database.GetDB()
	_, err := db.Exec(query, title, content, id)
	return err
}

func DeletePost(id uint64) error {
	query := `DELETE FROM posts WHERE id =?`

	db := database.GetDB()
	_, err := db.Exec(query, id)
	return err
}

func GetPost(id uint64) data.Post {
	post, err := GetPostByID(id)
	if err != nil {
		return data.Post{} // return empty post on error
	}
	return *post
}

func GetLikedPostsByUser(userID uuid.UUID) ([]data.Post, error) {
	db := database.GetDB()

	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.img_path, p.created_at
		FROM posts p
		INNER JOIN post_likes l ON p.id = l.post_id
		WHERE l.user_id = ? AND l.is_like = TRUE
		ORDER BY l.created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []data.Post
	for rows.Next() {
		var post data.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.Img_path, &post.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return posts, nil
}
