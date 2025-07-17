package database

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// InitDB initializes the database connection and creates tables
func InitDB() error {
	var err error

	// Open SQLite database (creates the file if it doesn't exist)
	DB, err = sql.Open("sqlite", "./database-volume/forum.db") // Note: "sqlite" not "sqlite3"
	if err != nil {
		return err
	}

	// Test the connection
	if err = DB.Ping(); err != nil {
		return err
	}

	log.Println("Database connected successfully")

	// Create tables from schema.sql
	err = createTables()
	if err != nil {
		return err
	}

	return nil
}
func CloseDB() {
	err := DB.Close()
	if err != nil {
		log.Fatalf("Error closing DB: %s", err.Error())
	}
}

// GetDB returns the database connection (for your colleagues to use)
func GetDB() *sql.DB {
	return DB
}

// createTables reads your schema.sql and executes it
func createTables() error {
	// Read the schema file
	schemaBytes, err := os.ReadFile("backend/database/schema.sql")
	if err != nil {
		log.Printf("Error reading schema.sql: %v", err)
		return err
	}

	schema := string(schemaBytes)

	// Split into individual SQL statements

	_, err = DB.Exec(schema)
	if err != nil {
		return err
	}

	log.Println("Database tables created successfully")
	return nil
}
