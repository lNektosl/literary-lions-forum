package queries

import "forum/data"

// Get global stats of the forum from the database.
// TODO implement.
func GetGlobalStats() data.GlobalStats {
	return data.GlobalStats{
		TotalUsers:    69,
		TotalPosts:    69,
		TotalComments: 69,
	}
}

// Get a user's stats from the database.
// TODO implement.
func GetUserStats(UID uint64) data.UserStats {
	return data.UserStats{
		TotalPosts:    69,
		TotalComments: 69,
		TotalLikes:    69,
		TotalDislikes: 69,
	}
}
