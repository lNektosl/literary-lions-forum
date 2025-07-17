package queries

import (
	"crypto/rand"
	"forum/backend/database"
	"forum/data"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var sessionLifetime = 30 * time.Minute

func GenerateNewSession(userID uuid.UUID) (session data.Session) {
	foundNewSession := false

	var newSessionID []byte

	db := database.GetDB()

	for !foundNewSession {
		unhash := time.Now().String() + rand.Text()
		if len(unhash) > 72 {
			unhash = unhash[:72]
		}
		newSessionID, _ = bcrypt.GenerateFromPassword([]byte(unhash), 10)

		query := `SELECT 1 FROM sessions WHERE id = ? LIMIT 1`
		row := db.QueryRow(query, string(newSessionID))

		exists := true
		var ub int
		err := row.Scan(&ub)
		if err != nil {
			exists = false
		}

		if !exists {
			foundNewSession = true
		}
	}

	session.ID = string(newSessionID)
	session.UserID = userID
	session.CreatedAt = time.Now()
	session.ExpiresAt = session.CreatedAt.Add(sessionLifetime)

	query := `INSERT INTO sessions(id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`
	_, err := db.Exec(query, session.ID, session.UserID, session.ExpiresAt, session.CreatedAt)
	if err != nil {
		log.Printf("Error generating new session: %s.", err.Error())
	}

	return session
}

func GetSessionByID(sessionID string) (*data.Session, error) {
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

func GetUserIDBySessionID(sessionID string) (uuid.UUID, error) {
	session, err := GetSessionByID(sessionID)
	if err != nil {
		return uuid.Max, err
	}

	return session.UserID, nil
}

func DeleteSessionByID(sessionID string) error {
	db := database.GetDB()

	query := `DELETE FROM sessions WHERE id = ?`
	_, err := db.Exec(query, sessionID)
	if err != nil {
		log.Printf("Error deleting session with ID %s: %s", sessionID, err.Error())
		return err
	}

	return nil
}
