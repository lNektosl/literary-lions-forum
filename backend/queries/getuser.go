package queries

import "forum/data"

// Get a user's data from the database.
// TODO implement.
func GetUser(UID uint64) data.User {
	return data.User{
		UID:    UID,
		Handle: "not-implemented-handle",
		Name:   "not-implemented-name",
	}
}
