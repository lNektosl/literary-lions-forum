package main

import (
	"forum/backend/database"
	"forum/backend/queries"
	"forum/frontend"
	"log"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer database.CloseDB()

	err = queries.SeedDefaultCategories()
	if err != nil {
		log.Printf("Warning: Could not seed default categories: %v", err)
	}

	server := frontend.ForumServer{}
	server.Run()
}
