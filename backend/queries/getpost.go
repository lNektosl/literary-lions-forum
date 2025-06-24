package queries

import "forum/data"

// Get a post's data from the database.
// TODO implement.
func GetPost(UID uint64) data.Post {
	return data.Post{
		UID:      UID,
		UserUID:  69,
		Title:    "not-implemented-title",
		Contents: "not-implemented-contents",
		Likes:    69,
		Dislikes: 69,
	}
}
