package queries

import "forum/data"

// Get a post's comments from the database.
// TODO implement.
func GetComments(UID uint64) data.Comments {
	return data.Comments{
		UID:      UID,
		Comments: make([]data.Comment, 0),
	}
}
