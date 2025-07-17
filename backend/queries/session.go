package queries

import (
	"forum/backend/database"
	"forum/data"
	"log"
	"time"

	"github.com/google/uuid"
)

var sessionLifetime = 30 * time.Minute

func GenerateNewSession(userID uuid.UUID) (session data.Session) {
	session.ID = uuid.New()
	session.UserID = userID
	session.CreatedAt = time.Now()
	session.ExpiresAt = session.CreatedAt.Add(sessionLifetime)

	db := database.GetDB()
	query := `INSERT INTO sessions(id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`
	_, err := db.Exec(query, session.ID, session.UserID, session.ExpiresAt, session.CreatedAt)
	if err != nil {
		log.Printf("Error generating new session: %s.", err.Error())
	}

	return session
}

func GetSessionByID(sessionID uuid.UUID) (*data.Session, error) {
	query := `SELECT user_id, expires_at, created_at FROM sessions WHERE id = ?`
	db := database.GetDB()
	row := db.QueryRow(query, sessionID)

	var newSession data.Session
	newSession.ID = sessionID

	err := row.Scan(&newSession.UserID, &newSession.ExpiresAt, &newSession.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &newSession, nil
}

func GetUserIDBySessionID(sessionID uuid.UUID) (uuid.UUID, error) {
	session, err := GetSessionByID(sessionID)
	if err != nil {
		return uuid.Max, err
	}

	return session.UserID, nil
}
