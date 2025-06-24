package data

type Post struct {
	UID      uint64 // Unique identifier. Comments have the same UID.
	UserUID  uint64 // Unique identifier of poster.
	Title    string // Title, should be a single line with a character limit.
	Contents string // Contents, should have a character limit.
	Likes    uint64 // Number of likes, zero if creating a new post.
	Dislikes uint64 // Number of dislikes, zero if creating a new post.
}
