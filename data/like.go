package data

type Like struct {
	ID        uint64
	UserID    uint64
	PostID    *uint64
	IsLike    bool
	CreatedAt string
}
