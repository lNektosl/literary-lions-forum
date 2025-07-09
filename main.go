package main

import (
	"forum/backend/database"
	"forum/frontend"
	"forum/backend/queries"
	"log"
)

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	
	err = queries.SeedDefaultCategories()
	if err != nil {
		log.Printf("Warning: Could not seed default categories: %v", err)
	}
	
	server := frontend.ForumServer{}
	server.Run()
}
