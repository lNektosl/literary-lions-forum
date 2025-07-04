package database

import (
	"database/sql"
	"log"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// InitDB initializes the database connection and creates tables
func InitDB() error {
	var err error
	
	// Open SQLite database (creates the file if it doesn't exist)
	DB, err = sql.Open("sqlite", "./forum.db") // Note: "sqlite" not "sqlite3"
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
	statements := strings.Split(schema, ";")
	
	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" || strings.HasPrefix(statement, "--") {
			continue // Skip empty lines and comments
		}
		
		_, err := DB.Exec(statement)
		if err != nil {
			log.Printf("Error executing SQL: %s\nError: %v", statement, err)
			return err
		}
	}
	
	log.Println("Database tables created successfully")
	return nil
}