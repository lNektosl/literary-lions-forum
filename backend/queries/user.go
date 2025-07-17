package queries

import (
	"database/sql"
	"errors"
	"forum/backend/database"
	"forum/data"
	"forum/data/dto"
	"net/mail"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

func CreateUser(registrationDTO dto.RegistrationDTO) error {
	// 1. Validate email format
	if !isValidEmail(registrationDTO.Email) {
		return errors.New("invalid email format")
	}
	// 2. Hash the password
	passwordHash, err := hashPassword(registrationDTO.Password)
	if err != nil {
		return err
	}

	// 3. Insert into database
	query := `INSERT INTO users(id, username, email, password_hash) VALUES (?, ?, ?, ?)`
	db := database.GetDB()
	_, err = db.Exec(query, uuid.New(), registrationDTO.Username, registrationDTO.Email, passwordHash)

	return err
}

func GetUserByID(id uuid.UUID) (*data.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE id = ?`

	db := database.GetDB()
	row := db.QueryRow(query, id)

	var user data.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserNameByID(id uuid.UUID) (username string, err error) {
	user, err := GetUserByID(id)
	return user.Username, err
}

func GetUserIDByUsername(username string) (uuid.UUID, error) {
	query := `SELECT id FROM users WHERE username = ?`

	db := database.GetDB()
	row := db.QueryRow(query, username)

	var userID uuid.UUID
	err := row.Scan(&userID)
	if err != nil {
		return uuid.Max, nil
	}
	return userID, nil
}

func checkUserPassword(username, password string) (*data.User, error) {
	user, err := GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid password")
	}

	return user, nil
}
func GetUserByUsername(username string) (*data.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE username = ?`

	db := database.GetDB()
	row := db.QueryRow(query, username)

	var user data.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func UserExistsByName(username string) (bool, error) {
	query := `SELECT 1 FROM users WHERE username = ? LIMIT 1`

	db := database.GetDB()
	row := db.QueryRow(query, username)

	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetUserByEmail(email string) (*data.User, error) {
	query := `SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?`

	db := database.GetDB()
	row := db.QueryRow(query, email)

	var user data.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func UserExistsByEmail(email string) (bool, error) {
	query := `SELECT 1 FROM users WHERE email = ? LIMIT 1`

	db := database.GetDB()
	row := db.QueryRow(query, email)

	var exists int
	err := row.Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func DeleteUser(id uint64) error {
	query := `DELETE FROM users WHERE id = ?`

	db := database.GetDB()
	_, err := db.Exec(query, id)
	return err
}
