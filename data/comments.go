package data

type Comments struct {
	UID      uint64    // Unique identifier. Post has the same UID.
	Comments []Comment // Slice containing a set of comments.
}

type Comment struct {
	UID      uint64 // Unique identifier, unique only within each Comments object, not globally.
	UserUID  uint64 // Unique identifier of commenter.
	Contents string // Contents of comment, should have a character limit.
}
