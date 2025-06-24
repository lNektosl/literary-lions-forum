package data

// Global stats of the forum.
type GlobalStats struct {
	TotalUsers    uint64
	TotalPosts    uint64
	TotalComments uint64
}

// A user's stats.
type UserStats struct {
	TotalPosts    uint64
	TotalComments uint64
	TotalLikes    uint64
	TotalDislikes uint64
}
